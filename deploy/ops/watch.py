#!/usr/bin/python3
import collections,datetime,ipaddress,json,os,pathlib,subprocess,sys,tempfile,time,hashlib
base=pathlib.Path('/opt/sub2api-ops');now=time.time();rules=pathlib.Path('/run/sub2api-behavior');os.umask(0o077)
replay='--replay' in sys.argv
query="""
BEGIN READ ONLY;
SET LOCAL statement_timeout='4s';
SET LOCAL lock_timeout='300ms';
WITH fresh AS MATERIALIZED (
 SELECT id,created_at,status FROM users WHERE deleted_at IS NULL AND role='user' AND created_at>=now()-interval '72 hours' AND signup_source='email'
 AND NOT EXISTS(SELECT FROM payment_orders p WHERE p.user_id=users.id)
), bursts AS MATERIALIZED (
 SELECT u.id,u.created_at,u.status,min(k.created_at) AS first_key FROM fresh u JOIN api_keys k ON k.user_id=u.id WHERE k.deleted_at IS NULL AND k.created_at<u.created_at+interval '2h'
 GROUP BY 1,2,3 HAVING count(*)>=4 AND count(distinct k.group_id)>=4 AND max(k.created_at)-min(k.created_at)<=interval '15 seconds'
), candidates AS MATERIALIZED (
 SELECT DISTINCT l.ip_address FROM bursts b JOIN usage_logs l ON l.user_id=b.id WHERE l.created_at>=now()-interval '24 hours' AND nullif(l.ip_address::text,'') IS NOT NULL
), hits AS (
 SELECT ip_address,user_id,count(*) AS n,max(created_at) lastuse FROM usage_logs WHERE created_at>=now()-interval '7 days' AND ip_address IN (SELECT ip_address FROM candidates) GROUP BY 1,2
)
SELECT json_build_object('ip',h.ip_address,'uid',h.user_id,'created',extract(epoch FROM b.created_at),'keys',extract(epoch FROM b.first_key),'active',b.status='active','n',h.n,'last',extract(epoch FROM h.lastuse),'recent',f.id IS NOT NULL) FROM hits h LEFT JOIN bursts b ON b.id=h.user_id LEFT JOIN fresh f ON f.id=h.user_id;
COMMIT;
"""
def pg(text):
 p=subprocess.run(['docker','exec','-i','sub2api-postgres','psql','-XqAt','-U','sub2api','-d','sub2api','-v','ON_ERROR_STOP=1'],input=text,text=True,capture_output=True,timeout=12)
 if p.returncode:raise RuntimeError('behavior database check failed')
 return [json.loads(x) for x in p.stdout.splitlines() if x.startswith('{')]
def classify(items,at,history=False):
 matches=[r for r in items if r['keys'] and (r['active'] or history)]
 if len(matches)<3:return 'clear'
 if any(not r['recent'] for r in items):return 'review'
 if not history and len(matches)!=len(items):return 'review'
 # Require four qualifying accounts inside the same rolling ten-minute signup
 # window, with keys created in one minute and independent repeated usage.
 eligible=[r for r in matches if r['n']>=2 and (history or r['last']>=at-900)]
 for anchor in sorted(eligible,key=lambda r:r['created']):
  batch=sorted(r['keys'] for r in eligible if 0<=r['created']-anchor['created']<=600)
  if any(y-x<=60 for x,y in zip(batch,batch[3:])):return 'high'
 return 'review'
if '--test' in sys.argv:
 rows=[dict(keys=now-2*i,created=now-240-i,active=True,recent=True,n=3,last=now-10) for i in range(4)]
 assert classify(rows+[dict(rows[0],created=now-7200,keys=now-3600)],now)=='high'
 assert classify(rows,now)=='high' and classify(rows[:2],now)=='clear' and classify(rows[:3],now)=='review'
 assert classify(rows+[dict(rows[0],recent=False,keys=None)],now)=='review'
 assert classify(rows,now+1000)=='review' and classify([dict(x,active=False) for x in rows],now)=='clear'
 print('risk controls: clustered, low volume, shared network, stale, disabled passed');sys.exit()
if not replay:
 rules.mkdir(mode=0o711,exist_ok=True);rules.chmod(0o711)
 for f in rules.iterdir():
  if f.is_file() and f.stat().st_mtime<now-900:f.unlink()
groups=collections.defaultdict(list)
for r in pg(query):groups[r['ip']].append(r)
alerts=[];blocks=set()
for ip,items in groups.items():
 try:addr=ipaddress.ip_address(ip)
 except ValueError:continue
 if not addr.is_global:continue
 verdict=classify(items,now,replay)
 if verdict=='clear':continue
 ids=sorted(r['uid'] for r in items if r['keys'] and (r['active'] or replay))
 alerts.append(dict(level=verdict,users=ids,shared_accounts=len(items),source=hashlib.sha256(ip.encode()).hexdigest()[:12]))
 if verdict=='high':blocks.add(str(addr))
if replay:
 print('replay',alerts);sys.exit()
for f in rules.iterdir():
 if f.name not in blocks:f.unlink()
for addr in blocks:
 newest=min(now,max(r['last'] for r in groups[addr]));p=rules/addr;p.touch(mode=0o600);os.utime(p,(newest,newest))
result={'time':int(now),'alerts':alerts,'temporary_restrictions':len(blocks)}
tmp=base/'behavior.tmp';tmp.write_text(json.dumps(result));tmp.replace(base/'behavior.json')
if alerts:print('post-registration review:',json.dumps(alerts))
