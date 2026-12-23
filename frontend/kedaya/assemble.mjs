/** @file @brief Build Sub2API from the synchronized Kedaya review base. */
import fs from 'node:fs';
import path from 'node:path';
import { createHash } from 'node:crypto';
import { fileURLToPath } from 'node:url';
import { adaptAccounts } from './account-v029.mjs';

const root = path.dirname(fileURLToPath(import.meta.url));
const frontendRoot = path.resolve(root, '..');
const baseDir = path.join(root, 'base');
const publicDir = path.join(frontendRoot, 'public');
const sourceManifestPath = path.join(root, 'base-manifest.json');

function hash(file) {
  return createHash('sha256').update(fs.readFileSync(file)).digest('hex');
}

function readEntry(directory) {
  const html = fs.readFileSync(path.join(directory, 'index.html'), 'utf8');
  const script = html.match(/<script[^>]+type="module"[^>]+src="([^"]+)"/)?.[1];
  const styles = [...html.matchAll(/<link[^>]+rel="stylesheet"[^>]+href="([^"]+)"/g)].map(match => match[1]);
  if (!script || !styles.length) throw new Error(`Expected a compiled review base in ${directory}`);
  return { script, styles };
}

function copyTree(source, destination, copied = new Map()) {
  if (!fs.existsSync(source)) return copied;
  fs.mkdirSync(destination, { recursive: true });
  for (const entry of fs.readdirSync(source, { withFileTypes: true })) {
    const from = path.join(source, entry.name);
    const to = path.join(destination, entry.name);
    if (entry.isDirectory()) {
      copyTree(from, to, copied);
      continue;
    }
    const digest = hash(from);
    if (copied.has(to) && copied.get(to) !== digest) throw new Error(`Asset collision: ${to}`);
    fs.mkdirSync(path.dirname(to), { recursive: true });
    fs.copyFileSync(from, to);
    copied.set(to, digest);
  }
  return copied;
}

function patch(outputDir, changes, file, before, after, reason) {
  const target = path.join(outputDir, file);
  const source = fs.readFileSync(target, 'utf8');
  if (source.split(before).length !== 2) throw new Error(`Expected one patch anchor in ${file}`);
  const originalHash = hash(target);
  fs.writeFileSync(target, source.replace(before, after), 'utf8');
  changes.push({ file, reason, originalHash, adaptedHash: hash(target) });
}

function replaceAll(outputDir, changes, file, before, after, reason) {
  const target = path.join(outputDir, file);
  const source = fs.readFileSync(target, 'utf8');
  const count = source.split(before).length - 1;
  if (!count) throw new Error(`Expected captured-site text in ${file}: ${before}`);
  const originalHash = hash(target);
  fs.writeFileSync(target, source.split(before).join(after), 'utf8');
  changes.push({ file, reason: `${reason} (${count} replacements)`, originalHash, adaptedHash: hash(target) });
}

export function assemble({ outputDir = path.resolve(root, '../../backend/internal/web/dist') } = {}) {
  outputDir = path.resolve(outputDir);
  const sourceManifest = JSON.parse(fs.readFileSync(sourceManifestPath, 'utf8'));
  const baseEntry = readEntry(baseDir);
  const nativeDir = path.join(frontendRoot, 'public-pages/dist');
  if (!fs.existsSync(path.join(nativeDir, 'index.html'))) throw new Error('Build the public pages first: node frontend/build.mjs');
  const nativeEntry = readEntry(nativeDir);
  const nativeFiles = fs.readdirSync(nativeDir, { recursive: true }).filter(file => fs.statSync(path.join(nativeDir, file)).isFile()).sort();
  const nativeAssets = nativeFiles.map(file => ({ file: file.split(path.sep).join('/'), sha256: hash(path.join(nativeDir, file)) }));
  const compiledAssets = sourceManifest.assets.filter(item => item.path.startsWith('/assets/'));
  const copied = new Map();
  const changes = [];

  for (const asset of compiledAssets) {
    const file = path.join(baseDir, asset.path.slice(1));
    if (!fs.existsSync(file) || hash(file) !== asset.sha256) throw new Error(`Base checksum mismatch: ${asset.path}`);
  }

  fs.rmSync(outputDir, { recursive: true, force: true });
  fs.mkdirSync(outputDir, { recursive: true });
  copyTree(publicDir, outputDir, copied);
  copyTree(path.join(baseDir, 'assets'), path.join(outputDir, 'assets'), copied);
  // Owned source supplements missing pages without changing the pinned base.
  const canvasDir = path.join(root, 'canvas');
  const canvasFiles = fs.existsSync(canvasDir)
    ? fs.readdirSync(canvasDir, { recursive: true })
        .map(file => String(file).split(path.sep).join('/'))
        .filter(file => fs.statSync(path.join(canvasDir, file)).isFile())
        .sort()
    : [];
  copyTree(canvasDir, path.join(outputDir, 'canvas'), copied);
  fs.writeFileSync(path.join(outputDir, 'index.html'), fs.readFileSync(path.join(baseDir, 'index.html')));

  adaptAccounts((...args) => patch(outputDir, changes, ...args));

  // The pinned console predates the optional 8K tier. Reuse its price converters,
  // but never inherit the 4K default or share a cached Vue input handler.
  const groups = 'assets/GroupsView-DXssHy-n.js';
  const groupPatch = (before, after) => patch(outputDir, changes, groups, before, after, 'Optional 8K group pricing');
  replaceAll(outputDir, changes, groups, 'image_price_4k:null,video_rate_independent', 'image_price_4k:null,image_price_8k:null,video_rate_independent', 'Initialize optional 8K price');
  for (const binding of ['r.image_price_4k=null', 'm.image_price_4k=x(m.image_price_4k)', 'i.image_price_4k=o.image_price_4k', 'l.image_price_4k=m(l.image_price_4k)']) {
    groupPatch(binding, `${binding},${binding.replaceAll('_4k', '_8k')}`);
  }
  groupPatch('gt=(_,g)=>(Jo[_]??Jo.default)[g]', 'gt=(_,g)=>g==="image_price_8k"?"":(Jo[_]??Jo.default)[g]');
  groupPatch('{key:"image_price_4k",label:"4K"}', '{key:"image_price_4k",label:"4K"},{key:"image_price_8k",label:"8K",optional:!0}');
  groupPatch('$i.map(m=>{const x=ea(o[m.key])', '$i.filter(m=>!m.optional||ea(o[m.key])!==null).map(m=>{const x=ea(o[m.key])');
  for (const [form, slot] of [['r', 43], ['i', 126]]) {
    const handler = `l[${slot}]||(l[${slot}]=a=>${form}.image_price_4k=a)`;
    const field = `s(v,{label:"4K ($)"},{default:u(()=>[s(m,{modelValue:${form}.image_price_4k,"onUpdate:modelValue":${handler},modelModifiers:{number:!0},type:"number",step:"0.001",min:"0",placeholder:t(gt)(${form}.platform,"image_price_4k"),class:"w-full"},null,8,["modelValue","placeholder"])]),_:1})`;
    const optional = field.replace(handler, `a=>${form}.image_price_8k=a`).replaceAll('_4k', '_8k').replace('4K', '8K');
    groupPatch(field, `${field},${optional}`);
  }

  // Use the existing dashboard request when it is mounted, including manual refreshes.
  // The sidebar also mounts independently on other user pages.
  function billingSummary({ watch, node, routerLink, icon, auth, route, payment, close, translate, locale, stats, sync, flashMs }) {
    const dollars = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' });
    const money = amount => Number.isFinite(amount) ? dollars.format(amount) : '—';
    const enabled = () => auth.user && !auth.isAdminObserver && !auth.isSimpleMode && !route.path.startsWith('/admin');
    watch(() => enabled() && auth.user?.id, (id, previous, cleanup) => {
      if (!id || route.path === '/dashboard') return;
      let current = true;
      cleanup(() => { current = false; });
      import('./usage-D4z2IyXd.js').then(({ u }) => {
        if (current) return u.getDashboardStats();
      }).catch(() => {});
    }, { immediate: true });
    return () => {
      if (!enabled()) return null;
      const zh = locale.value.startsWith('zh');
      const spent = stats.value?.id === auth.user.id ? stats.value.cost : null;
      const row = (label, amount) => node('div', null, [node('span', null, label), node('strong', null, money(amount))]);
      const action = (to, name, label) => node(routerLink, { to, onClick: close }, {
        default: () => [node(icon, { name, 'aria-hidden': 'true' }), label],
      });
      return node('section', { class: 'sidebar-billing', 'aria-label': translate('nav.sectionBilling') }, [
        node('div', {
          class: 'sidebar-billing-totals',
          'data-sync': sync.value,
          'aria-busy': sync.value === 'loading',
          style: { '--billing-period': `${flashMs}ms` },
        }, [
          row(translate('dashboard.balance'), auth.user.balance),
          row(zh ? '今日已用' : 'Spent today', spent),
        ]),
        node('div', { class: 'sidebar-billing-actions' }, [
          payment() && action('/purchase', 'i-lucide-circle-plus', zh ? '充值' : 'Top up'),
          action('/usage', 'i-lucide-chart-column', zh ? '用量' : 'Usage'),
        ]),
      ]);
    };
  }
  const sidebarPatch = (before, after, reason) => patch(outputDir, changes, 'assets/index-gnmxfJ34.js', before, after, reason);
  sidebarPatch('const XS={class:"sidebar-logo"}',
    `const sidebarSpend=v(null);export{sidebarSpend};const XS={class:"sidebar-logo"}`,
    'Expose the current user spend to the user sidebar.');
  patch(outputDir, changes, 'assets/usage-D4z2IyXd.js',
    'async function _(){const{data:t}=await n.get("/usage/dashboard/stats");return t}',
    'import{sidebarSpend,c as getAuth}from"./index-gnmxfJ34.js";async function _(){const auth=getAuth(),id=auth.user?.id;try{const{data:t}=await n.get("/usage/dashboard/stats");if(id&&auth.user?.id===id)sidebarSpend.value={id,cost:t.today_actual_cost};return t}catch(error){if(sidebarSpend.value?.id===id)sidebarSpend.value=null;throw error}}',
    'Share actual daily cost from the existing authenticated dashboard response.');
  sidebarPatch('function qe(){a.setMobileOpen(!1)}function Ke(j)',
    `function qe(){a.setMobileOpen(!1)}const renderBilling=(${billingSummary})({watch:Ae,node:D,routerLink:vr("router-link"),icon:We,auth:i,route:n,payment:M,close:qe,translate:t,locale:Me().locale,stats:sidebarSpend,sync:cE(()=>i.userSyncState),flashMs:Ha});function Ke(j)`,
    'Bind the billing summary to the sidebar permissions and navigation.');
  sidebarPatch('x("nav",{ref_key:"sidebarNavRef"', 'Ne?null:D(renderBilling),x("nav",{ref_key:"sidebarNavRef"',
    'Place the balance and quick actions below search in the expanded sidebar.');

  // Limit these changes to the user view. The admin dashboard shares the card components.
  const dashboardFile = 'assets/DashboardView-UebZhrj8.js';
  const dashboardPatch = (before, after, reason) => patch(outputDir, changes, dashboardFile, before, after, reason);
  dashboardPatch('A(E,{key:0,class:L(a(Xt))}', 'A(E,{key:0,class:L(["usage-summary",a(Xt)])}',
    'Give the user summary a dedicated responsive layout.');
  dashboardPatch('mt(4,R=>t("div",{key:R,class:"h-28', 'mt(a(s).isSimpleMode?7:8,R=>t("div",{key:R,class:"h-28',
    'Reserve the same number of slots while loading the summary.');
  dashboardPatch('pa={class:"flex flex-wrap gap-x-3"}', 'pa={class:"usage-cost-breakdown"}',
    'Align actual and standard costs with their labels.');
  dashboardPatch('xa={class:"flex flex-wrap gap-x-3"}', 'xa={class:"usage-token-breakdown"}',
    'Keep the daily and cumulative token breakdowns aligned.');
  dashboardPatch('t("span",null,e(a(s)("dashboard.standard"))+" $"+e(Q(((b=l.stats)==null?void 0:b.total_cost)||0)),1)',
    't("span",null,[T(e(a(s)("dashboard.standard"))+" ",1),t("span",ba,"$"+e(Q(((b=l.stats)==null?void 0:b.total_cost)||0)),1)])',
    'Align standard cost with actual cost while keeping four decimal places.');
  for (const [metric, longValue] of [
    ['balance', 'at(l.balance).length>9'],
    ['cost', 'Q(l.stats?.today_actual_cost||0).length>9'],
    ['requests', 'l.stats?.today_requests>=1e9'],
  ]) {
    dashboardPatch(`u("${metric}")])`, `u("${metric}"),{"usage-long-value":${longValue}}])`,
      `Scale long ${metric} figures only when needed.`);
  }
  const daily = [
    ['input', '((o=l.stats)==null?void 0:o.today_input_tokens)||0'],
    ['output', '((b=l.stats)==null?void 0:b.today_output_tokens)||0'],
    ['cache', '(((y=l.stats)==null?void 0:y.today_cache_creation_tokens)||0)+(((P=l.stats)==null?void 0:P.today_cache_read_tokens)||0)'],
  ];
  for (const [label, value] of daily) {
    const name = `e(a(s)("dashboard.${label}"))`;
    const formatted = `e(M(${value}))`;
    dashboardPatch(`t("span",null,${name}+" "+${formatted},1)`,
      `t("span",null,[T(${name}+" ",1),t("span",ba,${formatted},1)])`,
      `Keep today's ${label} token value legible on narrow cards.`);
  }
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    'function ue(I){const O=(I==null?void 0:I.trim())||"";return!O||He(O)||$t(O)?"":/^data:image\\//i.test(O)?kt(O,{allowDataUrl:!0,forbidSvg:!0})?"/site-logo":"":kt(O,{allowRelative:!0,allowDataUrl:!1,forbidSvg:!0})}',
    'function ue(I){const O=(I==null?void 0:I.trim())||"";return!O?"/logo.png?v=20260715":He(O)||$t(O)?"":(/^data:image\\//i.test(O)?kt(O,{allowDataUrl:!0,forbidSvg:!0}):kt(O,{allowRelative:!0,allowDataUrl:!1,forbidSvg:!0}))||"/logo.png?v=20260715"}',
    'Use the formal Sub2API logo fallback while preserving XSS/SVG sanitization.');
  patch(outputDir, changes, 'assets/vendor-misc-CD2Bx3Yc.js',
    'AA=function(e){return"/"+e}',
    'AA=function(e){return"/integration/__RELEASE_PREFIX__/"+e}',
    'Resolve lazy review chunks inside the immutable production release directory.');
  patch(outputDir, changes, 'assets/KeysView-BYQWTynE.js',
    'async function Xi(){const{data:A}=await yi.get("/user/custom-endpoints");return A}',
    'async function Xi(){const{data:A}=await yi.get("/settings/public");return A.custom_endpoints||[]}',
    'Use the existing public-settings contract for custom endpoints.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    '{path:"/admin/subscriptions",label:t("nav.subscriptions"),icon:"i-lucide-credit-card",hideInSimpleMode:!0}',
    '{path:"/admin/subscriptions",label:t("nav.subscriptions"),icon:"i-lucide-credit-card",hideInSimpleMode:!0,featureFlag:()=>{var I;return((I=a.cachedPublicSettings)==null?void 0:I.subscription_enabled)!==!1}}',
    'Keep administrator subscription navigation aligned with public feature settings.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    '...i.isSimpleMode?[]:[{path:"/admin/subscriptions",label:t("nav.subscriptions"),icon:"i-lucide-credit-card",group:"admin",keywords:["subscriptions","订阅管理"]}]',
    '...!i.isSimpleMode&&o.cachedPublicSettings?.subscription_enabled!==!1?[{path:"/admin/subscriptions",label:t("nav.subscriptions"),icon:"i-lucide-credit-card",group:"admin",keywords:["subscriptions","订阅管理"]}]:[]',
    'Keep command palette administrator subscription search aligned with public feature settings.');
  replaceAll(outputDir, changes, 'assets/catalog-D1qxTQrs.js', 'kedaya.ai', 'Sub2API', 'Replace captured-site domain in legal fallback content.');
  replaceAll(outputDir, changes, 'assets/index-gnmxfJ34.js', 'ghcr.io/kiss-kedaya/sub2api', 'ghcr.io/wei-shaw/sub2api', 'Use the formal Sub2API container repository in the version panel.');
  replaceAll(outputDir, changes, 'assets/index-gnmxfJ34.js', 'kiss-kedaya/sub2api', 'Wei-Shaw/sub2api', 'Use the formal Sub2API source repository in the version panel.');
  replaceAll(outputDir, changes, 'assets/ChannelsView-CimbhZDr.js',
    'fast_multiplier:null,flex_multiplier:null,',
    'fast_multiplier:null,flex_multiplier:null,ultrafast_multiplier:null,',
    'Initialize optional Ultra Fast pricing without enabling an override.');
  patch(outputDir, changes, 'assets/ChannelsView-CimbhZDr.js',
    'fast_multiplier:l.fast_multiplier,flex_multiplier:l.flex_multiplier,',
    'fast_multiplier:l.fast_multiplier,flex_multiplier:l.flex_multiplier,ultrafast_multiplier:l.ultrafast_multiplier??null,',
    'Retain API-configured Ultra Fast pricing in the pinned channel editor.');
  patch(outputDir, changes, 'assets/ChannelsView-CimbhZDr.js',
    'fast_multiplier:p.fast_multiplier!=null&&p.fast_multiplier!==""?Number(p.fast_multiplier):null,',
    'ultrafast_multiplier:p.ultrafast_multiplier!=null&&p.ultrafast_multiplier!==""?Number(p.ultrafast_multiplier):null,fast_multiplier:p.fast_multiplier!=null&&p.fast_multiplier!==""?Number(p.fast_multiplier):null,',
    'Round-trip Ultra Fast pricing when the pinned editor replaces channel prices.');
  patch(outputDir, changes, 'assets/ChannelStatusView-C8glIXlV.js',
    'V=f(()=>{var M;return((M=h.value)==null?void 0:M.metrics)??c.row.metrics})',
    'V=f(()=>c.row.metrics)',
    'Use selected-window aggregate metrics for the primary channel status card; retain latest buckets for timeline details.');
  patch(outputDir, changes, 'assets/ChannelStatusView-C8glIXlV.js',
    'const V={healthy:{colorClass:"bg-emerald-500",heightPct:100},warning:{colorClass:"bg-amber-500",heightPct:65},critical:{colorClass:"bg-red-500",heightPct:35},unknown:{colorClass:"bg-accented",heightPct:15}};',
    'const V={healthy:{colorClass:"is-healthy",heightPct:100},warning:{colorClass:"is-warning",heightPct:65},critical:{colorClass:"is-critical",heightPct:35},unknown:{colorClass:"is-unknown",heightPct:15}};',
    'Use stable semantic classes for the channel card timeline status colors.');
  patch(outputDir, changes, 'assets/ChannelStatusView-C8glIXlV.js',
    'F=K==="unknown"?{...V.unknown}:{...V[K],colorClass:sa(R.metrics.cache_rate,N)}',
    'F=K==="unknown"?{...V.unknown}:{...V[K]}',
    'Keep timeline colors tied to channel health instead of overriding them with availability thresholds.');
  patch(outputDir, changes, 'assets/ChannelStatusView-BBV3hUvG.css',
    '.v3-timeline-bars[data-v-8d8eb044]{display:flex',
    '.v3-soft-glass-bar.is-healthy[data-v-8d8eb044]{background:#22c55e}.v3-soft-glass-bar.is-warning[data-v-8d8eb044]{background:#eab308}.v3-soft-glass-bar.is-critical[data-v-8d8eb044]{background:#ef4444}.v3-soft-glass-bar.is-unknown[data-v-8d8eb044]{background:#6b7280}.v3-timeline-bars[data-v-8d8eb044]{display:flex',
    'Color card timeline bars by semantic health status: green, yellow, red, and neutral gray.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    '{path:"/batch-image",name:"BatchImageGuide",',
    '{path:"/usage-guide",alias:["/guide","/guides","/help","/usage-instructions","/custom/cc-switch-guide","/custom/cc-switch-codex"],redirect:"/docs?page=quick-start"},{path:"/batch-image",name:"BatchImageGuide",',
    'Redirect legacy usage guide paths to the built-in docs quick-start page.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    'O.visibility==="user"&&O.id!==oE',
    'O.visibility==="user"&&O.id!==oE&&O.id!=="cc-switch-guide"&&O.id!=="cc-switch-codex"',
    'Replace the obsolete md:cc-switch-codex custom-menu entry with the built-in guide.');
  patch(outputDir, changes, 'assets/StripePaymentView-CCgvYgop.js',
    'const a=Number(p.query.order_id),t=String(p.query.client_secret||""),r=String(p.query.method||""),l=typeof p.query.resume_token=="string"?p.query.resume_token:void 0;',
    'const a=Number(p.query.order_id),r=String(p.query.method||""),l=typeof p.query.resume_token=="string"?p.query.resume_token:void 0,restored=typeof window<"u"?he(window.localStorage.getItem(ve),{resumeToken:l}):null,t=a&&restored?.orderId===a?restored.clientSecret:"";',
    'Port v0.2.17 Stripe secret/order binding from the local recovery snapshot.');
  for (const variable of ['P', 'f']) {
    patch(outputDir, changes, 'assets/PaymentView-CxuozNU2.js',
      `client_secret:${variable}.client_secret,`, '',
      'Keep Stripe client secrets out of payment navigation URLs.');
  }
  replaceAll(outputDir, changes, 'assets/DocsView-DKRC5BqW.js',
    '"kedaya.ai"', '(typeof window<"u"?window.location.hostname:"Sub2API")',
    'Use the active site hostname as the documentation fallback instead of the captured domain.');
  patch(outputDir, changes, 'assets/SubsiteAdminView-D4W5rA8G.js',
    '_kedaya-verify', '_sub2api-verify',
    'Replace the captured-site DNS verification record prefix.');
  patch(outputDir, changes, 'assets/ProfileView-XliTYqcf.js',
    '"oidc-provider-name","wechat-enabled","wechat-open-enabled","wechat-mp-enabled"]),d(Yi),H.value?',
    '"oidc-provider-name","wechat-enabled","wechat-open-enabled","wechat-mp-enabled"]),H.value?',
    'Hide the unimplemented personal API key card in ProfileView.');
  patch(outputDir, changes, 'assets/ProfileView-XliTYqcf.js',
    '["enabled","threshold","extra-emails","system-default-threshold","user-email"])):R("",!0),d(St)],512),[[Se,g.value==="notifications"]]',
    '["enabled","threshold","extra-emails","system-default-threshold","user-email"])):R("",!0)],512),[[Se,g.value==="notifications"]]',
    'Hide the unimplemented Bark notification card in ProfileView.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    ',{path:"/admin/subsites",label:t("nav.subsiteManagement"),icon:"i-lucide-network",hideInSimpleMode:!0}',
    '',
    'Remove subsite management from the admin sidebar.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    ',...i.isSimpleMode?[]:[{path:"/admin/subsites",label:t("nav.subsiteManagement"),icon:"i-lucide-network",group:"admin",keywords:["subsite","分站","分销","域名"]}]',
    '',
    'Remove subsite management from the admin command palette.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    ',{path:"/subsite-admin",label:t("nav.subsiteAdmin"),icon:"i-lucide-store",hideInSimpleMode:!0,featureFlag:Y}',
    '',
    'Remove subsite console from the user sidebar.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    'return se.value&&j.push({label:ue.value?t("nav.subsiteAdmin"):t("nav.openSubsite"),icon:"i-lucide-store",to:ue.value?"/subsite-admin":"/subsite-apply",active:ue.value?G("/subsite-admin"):G("/subsite-apply"),..._.value&&!ue.value?{badge:{label:t("nav.subsitePendingBadge"),color:"warning",variant:"subtle",size:"sm"}}:{},onSelect:qe,"aria-label":ue.value?t("nav.subsiteAdmin"):t("nav.openSubsite")}),j',
    'return j',
    'Remove subsite footer CTA from the user sidebar.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    ',...u.value&&!c.isSimpleMode?[{label:n("nav.subsiteAdmin"),icon:"i-lucide-store",to:"/subsite-admin"}]:[]',
    '',
    'Remove subsite console from the user dropdown menu.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    ',...!i.isSimpleMode&&!i.isAdminObserver&&g?[{path:"/subsite-admin",label:t("nav.subsiteAdmin"),icon:"i-lucide-store",group:"personal",keywords:["subsite","分站","分站后台"]}]:[],...k?[{path:"/subsite-apply",label:t("nav.openSubsite"),icon:"i-lucide-store",group:"personal",keywords:["subsite","apply","开通分站"]}]:[]',
    '',
    'Remove subsite entries from the user command palette.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    'async function Cm(){const{data:e}=await s.get("/user/subsite-application");return e}async function nT(e){const{data:t}=await s.post("/user/subsite-application",e);return t}',
    'function Cm(){return Promise.resolve(null)}function nT(){return Promise.resolve(null)}',
    'Disable subsite application HTTP calls.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    'async function NS(e=!1){const t=Oe(),n=Ce(),a=t.user,i=t.isAuthenticated?(a==null?void 0:a.id)??null:null;if(qn.value!==i&&(qn.value=i,zt.value=!1,Rn.value=!1,it.value=null,gt=null,Vt+=1),i===null||t.isAdminObserver||n.subsiteId>0||t.isSubsiteUser||t.ownsSubsite)return zt.value=!0,it.value=null,null;if(zt.value&&!e)return it.value;if(gt&&!e)return gt;const o=++Vt,r=()=>{var c;return o===Vt&&t.isAuthenticated&&((c=t.user)==null?void 0:c.id)===i};return Rn.value=!0,gt=Cm().then(c=>r()?(it.value=c,zt.value=!0,c):null).catch(()=>(r(),null)).finally(()=>{o===Vt&&(Rn.value=!1,gt=null)}),gt}',
    'function NS(){return zt.value=!0,it.value=null,Promise.resolve(null)}',
    'Disable background subsite application probe.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    'async function Nd(e){const{data:t}=await s.get("/subsite-admin/overview",{silentStepUp:e==null?void 0:e.silentStepUp});return t}',
    'function Nd(){return Promise.resolve(null)}',
    'Disable background subsite admin overview probe.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    '{path:"/auth/subsite-callback",name:"SubsiteOAuthCallback",component:()=>L(()=>import("./SubsiteCallbackView-aE6D8-Ol.js"),__vite__mapDeps([168,24,25,26,27,135,130,131,46,132,136,137,121,55,140,148,29])),meta:{requiresAuth:!1,title:"Subsite Sign-In Callback",titleKey:"auth.subsiteCallback.pageTitle"}}',
    '{path:"/auth/subsite-callback",redirect:"/login"}',
    'Redirect legacy subsite OAuth callback route to login.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    '{path:"/subsite-admin",name:"SubsiteAdmin",component:()=>L(()=>import("./SubsiteAdminView-D4W5rA8G.js"),__vite__mapDeps([213,34,24,25,26,27,36,28,29,86,87,214,74,215,41,42,32,43,44,45,46,47,55,64,37,65,66,67,216,127,82,83,120,121,189,217,218])),meta:{requiresAuth:!0,requiresAdmin:!1,title:"Subsite Console",titleKey:"subsiteAdmin.title",descriptionKey:"subsiteAdmin.description"}}',
    '{path:"/subsite-admin",redirect:"/dashboard"}',
    'Redirect subsite console route to dashboard.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    '{path:"/subsite-apply",name:"SubsiteApply",component:()=>L(()=>import("./SubsiteApplyView-NZgINOb0.js"),__vite__mapDeps([219,34,24,25,26,27,86,87,217,218,46])),meta:{requiresAuth:!0,requiresAdmin:!1,title:"Open Subsite",titleKey:"subsiteApply.title",descriptionKey:"subsiteApply.description"}}',
    '{path:"/subsite-apply",redirect:"/dashboard"}',
    'Redirect open subsite route to dashboard.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    '{path:"/admin/subsites",name:"AdminSubsites",component:()=>L(()=>import("./SubsitesView-D4N88Rje.js"),__vite__mapDeps([313,34,24,25,26,27,36,28,29,30,31,214,74,215,41,42,32,43,44,45,46,47,55,64,37,65,66,67,216,127,82,83,189,218])),meta:{requiresAuth:!0,requiresAdmin:!0,title:"Subsite Management",titleKey:"admin.subsites.title",descriptionKey:"admin.subsites.description"}}',
    '{path:"/admin/subsites",redirect:"/admin/dashboard"}',
    'Redirect admin subsite management route to admin dashboard.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    '{path:"/deposit",label:t("nav.cryptoDeposit"),icon:"i-lucide-wallet",featureFlag:U},',
    '',
    'Remove on-chain crypto deposit from the user sidebar.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    ',...Ue(ke.crypto)?[{path:"/deposit",label:t("nav.cryptoDeposit"),icon:"i-lucide-wallet",group:"personal",keywords:["usdt","crypto","deposit","链上充值"]}]:[]',
    '',
    'Remove on-chain crypto deposit from the user command palette.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    ',{path:"/admin/crypto",label:t("nav.cryptoDeposits"),icon:"i-lucide-wallet",hideInSimpleMode:!0}',
    '',
    'Remove on-chain crypto deposits from the admin sidebar.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    ',{path:"/admin/crypto",label:t("nav.cryptoDeposits"),icon:"i-lucide-wallet",group:"admin",keywords:["crypto","usdt","链上直充"]}',
    '',
    'Remove on-chain crypto deposits from the admin command palette.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    '{path:"/deposit",name:"CryptoDeposit",component:()=>L(()=>import("./DepositView-CLYtqfl8.js"),__vite__mapDeps([244,24,25,26,27,52,86,87,74,209,46,63,245,246,59,247])),meta:{requiresAuth:!0,requiresAdmin:!1,title:"Crypto Deposit",titleKey:"nav.cryptoDeposit",descriptionKey:"deposit.description",requiresCrypto:!0}}',
    '{path:"/deposit",redirect:"/dashboard"}',
    'Redirect on-chain crypto deposit route to dashboard.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    '{path:"/admin/crypto",name:"AdminCrypto",component:xt,beforeEnter:An({addresses:"AdminCryptoAddresses",sweep:"AdminCryptoSweeps",sweeps:"AdminCryptoSweeps",deposits:"AdminCryptoDeposits",config:"AdminCryptoSettings",settings:"AdminCryptoSettings"}),meta:{requiresAuth:!0,requiresAdmin:!0,title:"Crypto Deposits",titleKey:"admin.crypto.title",descriptionKey:"admin.crypto.description",section:"overview"}},{path:"/admin/crypto/addresses",name:"AdminCryptoAddresses",component:xt,meta:{requiresAuth:!0,requiresAdmin:!0,title:"Crypto Deposits",titleKey:"admin.crypto.title",descriptionKey:"admin.crypto.description",section:"addresses"}},{path:"/admin/crypto/sweeps",name:"AdminCryptoSweeps",component:xt,meta:{requiresAuth:!0,requiresAdmin:!0,title:"Crypto Deposits",titleKey:"admin.crypto.title",descriptionKey:"admin.crypto.description",section:"sweep"}},{path:"/admin/crypto/deposits",name:"AdminCryptoDeposits",component:xt,meta:{requiresAuth:!0,requiresAdmin:!0,title:"Crypto Deposits",titleKey:"admin.crypto.title",descriptionKey:"admin.crypto.description",section:"deposits"}},{path:"/admin/crypto/chains",name:"AdminCryptoChains",component:xt,meta:{requiresAuth:!0,requiresAdmin:!0,title:"Crypto Deposits",titleKey:"admin.crypto.title",descriptionKey:"admin.crypto.description",section:"chains"}},{path:"/admin/crypto/settings",name:"AdminCryptoSettings",component:xt,meta:{requiresAuth:!0,requiresAdmin:!0,title:"Crypto Deposits",titleKey:"admin.crypto.title",descriptionKey:"admin.crypto.description",section:"config"}}',
    '{path:"/admin/crypto",redirect:"/admin/dashboard"},{path:"/admin/crypto/:section(.*)",redirect:"/admin/dashboard"}',
    'Redirect admin on-chain crypto routes to admin dashboard.');
  patch(outputDir, changes, 'assets/CustomPageView-Cwy9O-Gm.js',
    '(o=I.value)!=null&&o.hide_open_button?Ce("",!0):(u(),c("a",{key:0,ref_key:"openButton",ref:f,href:z.value,target:"_blank",rel:"noopener noreferrer",class:"custom-open-fab rounded-md",style:Ie(p.value?{left:`${p.value.x}px`,top:`${p.value.y}px`,right:"auto"}:void 0),onPointerdown:Q,onPointermove:Z,onPointerup:R,onPointercancel:R,onLostpointercapture:R,onDragstart:t[2]||(t[2]=q(()=>{},["prevent"])),onClick:ee},[U(n,{name:"i-lucide-external-link",class:"size-4"}),Pe(" "+d(h(i)("customPage.openInNewTab")),1)],44,ot))',
    'Ce("",!0)',
    'Remove the floating open-in-new-tab button from embedded custom pages.');
  patch(outputDir, changes, 'assets/index-gnmxfJ34.js',
    'c.isAdmin&&!$.value&&F.push({label:n("nav.github"),icon:"i-lucide-github",to:qS,target:"_blank"}),',
    '',
    'Remove GitHub external link from the user dropdown menu.');
  patch(outputDir, changes, 'assets/HomeView-CFR1Cxis.js',
    're.value?g("",!0):(r(),m("a",{key:3,href:o(pe),target:"_blank",rel:"noopener noreferrer",class:"inline-flex min-h-11 items-center rounded-sm px-1 text-xs text-muted transition-colors hover:text-highlighted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary sm:min-h-0"}," GitHub ",8,Io))',
    'g("",!0)',
    'Remove GitHub link from the home page footer.');

  const releaseDigest = createHash('sha256')
    .update(hash(fileURLToPath(import.meta.url)))
    .update(JSON.stringify(sourceManifest))
    .update(JSON.stringify(changes))
    .update(fs.readdirSync(path.join(root, 'runtime')).sort().map(file => hash(path.join(root, 'runtime', file))).join(''))
    .update(canvasFiles.map(file => hash(path.join(root, 'canvas', file))).join(''))
    .update(JSON.stringify(nativeAssets))
    .digest('hex').slice(0, 12);
  const releasePrefix = `/integration/${releaseDigest}`;
  const integration = path.join(outputDir, 'integration');
  const releaseDirectory = path.join(outputDir, releasePrefix);
  fs.mkdirSync(integration, { recursive: true });
  fs.mkdirSync(releaseDirectory, { recursive: true });
  copyTree(path.join(root, 'runtime'), integration, copied);
  copyTree(path.join(root, 'runtime'), releaseDirectory, copied);

  const preloadFile = path.join(outputDir, 'assets/vendor-misc-CD2Bx3Yc.js');
  const preloadCode = fs.readFileSync(preloadFile, 'utf8').replace('/integration/__RELEASE_PREFIX__/', `${releasePrefix}/`);
  if (!preloadCode.includes(`${releasePrefix}/`)) throw new Error('Failed to inject release prefix into vendor-misc-CD2Bx3Yc.js');
  fs.writeFileSync(preloadFile, preloadCode, 'utf8');

  const publishedAssets = [];
  for (const file of fs.readdirSync(path.join(root, 'runtime')).sort()) {
    publishedAssets.push({ file: `${releasePrefix}/${file}`, sha256: hash(path.join(releaseDirectory, file)) });
  }
  copyTree(nativeDir, path.join(releaseDirectory, 'native'), copied);
  for (const asset of nativeAssets) publishedAssets.push({ file: `${releasePrefix}/native/${asset.file}`, sha256: asset.sha256 });
  for (const asset of compiledAssets) {
    const target = path.join(releaseDirectory, asset.path.slice(1));
    fs.mkdirSync(path.dirname(target), { recursive: true });
    fs.copyFileSync(path.join(outputDir, asset.path.slice(1)), target);
    publishedAssets.push({ file: releasePrefix + asset.path, sha256: hash(target) });
  }
  for (const file of canvasFiles) {
    publishedAssets.push({ file: `/canvas/${file}`, sha256: hash(path.join(outputDir, 'canvas', file)) });
  }

  const entries = {
    review: {
      script: releasePrefix + baseEntry.script,
      styles: baseEntry.styles.map(file => releasePrefix + file).concat(`${releasePrefix}/console.css`),
    },
    native: {
      script: `${releasePrefix}/native/${nativeEntry.script.replace(/^\.?\//, '')}`,
      styles: nativeEntry.styles.map(file => `${releasePrefix}/native/${file.replace(/^\.?\//, '')}`),
    },
  };
  fs.writeFileSync(path.join(integration, 'entries.js'), `/** @brief Generated production application entry descriptors. */\nexport const entries = ${JSON.stringify(entries, null, 2)};\n`);
  fs.copyFileSync(path.join(integration, 'entries.js'), path.join(releaseDirectory, 'entries.js'));
  publishedAssets.push({ file: `${releasePrefix}/entries.js`, sha256: hash(path.join(releaseDirectory, 'entries.js')) });

  fs.writeFileSync(path.join(outputDir, 'index.html'), `<!doctype html>
<html lang="zh-CN">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <link rel="icon" type="image/png" href="/logo.png?v=20260715" />
    <title>Sub2API - AI API Gateway</title>
    <style>
      html, body { min-height: 100%; margin: 0; background: var(--startup-bg); }
      :root { color-scheme: light; --startup-bg: #f6f6f7; --startup-text: #737379; --startup-line: #e3e3e6; --startup-accent: #52525b; }
      :root.dark { color-scheme: dark; --startup-bg: #15181f; --startup-text: #98a5b4; --startup-line: #27313d; --startup-accent: #82a7ff; }
      #startup-loading { position: fixed; inset: 0; z-index: 2147483647; display: grid; place-content: center; justify-items: center; gap: 12px; background: var(--startup-bg); color: var(--startup-text); font: 14px system-ui, sans-serif; }
      #startup-loading-brand { display: flex; align-items: center; gap: 8px; min-height: 32px; font-weight: 600; }
      #startup-loading-brand:empty { display: none; }
      #startup-loading-logo { width: 32px; height: 32px; object-fit: contain; }
      #startup-loading-indicator { width: 24px; height: 24px; border: 2px solid var(--startup-line); border-top-color: var(--startup-accent); border-radius: 50%; animation: startup-spin .8s linear infinite; }
      @keyframes startup-spin { to { transform: rotate(360deg); } }
      @media (prefers-reduced-motion: reduce) { #startup-loading-indicator { animation: none; } }
    </style>
    <script nonce="__CSP_NONCE_VALUE__">
      (() => {
        let theme = 'light'
        try { theme = localStorage.getItem('theme') === 'dark' ? 'dark' : 'light' } catch {}
        const root = document.documentElement
        root.classList.toggle('dark', theme === 'dark')
        root.dataset.theme = theme
        root.style.colorScheme = theme
      })()
    </script>
    <script type="module" src="${releasePrefix}/bootstrap.js"></script>
  </head>
  <body>
    <div id="app" class="isolate"></div>
    <div id="startup-loading" role="status" aria-live="polite">
      <div id="startup-loading-brand" aria-hidden="true"></div>
      <span id="startup-loading-indicator" aria-hidden="true"></span>
      <span id="startup-loading-label">正在加载页面</span>
    </div>
    <script nonce="__CSP_NONCE_VALUE__">
      (() => {
        const config = window.__APP_CONFIG__
        const name = typeof config?.site_name === 'string' ? config.site_name.trim() : ''
        const logo = typeof config?.site_logo === 'string' ? config.site_logo.trim() : ''
        const brand = document.getElementById('startup-loading-brand')
        const label = document.getElementById('startup-loading-label')
        if (name && brand) brand.textContent = name
        if (name && label) label.textContent = '正在加载 ' + name
        if (brand && /^(?:\\/(?!\\/)|data:image\\/|https?:\\/\\/)/i.test(logo)) {
          const image = document.createElement('img')
          image.id = 'startup-loading-logo'
          image.alt = ''
          image.src = logo
          brand.prepend(image)
        }
      })()
    </script>
  </body>
</html>
`, 'utf8');

  const manifest = {
    builtAt: new Date().toISOString(),
    source: 'kedaya-review/public',
    publicPages: { sourceCommit: '81025b8e210e3ddb33a8e78a8aa02aba0c3abc80', routes: [] },
    releasePrefix,
    entries,
    homeAssets: ['logo.png', 'logo.svg'].filter(file => fs.existsSync(path.join(outputDir, file))).map(file => ({ file: '/' + file, sha256: hash(path.join(outputDir, file)) })),
    changes,
    publishedAssets,
  };
  fs.writeFileSync(path.join(integration, 'build-manifest.json'), JSON.stringify(manifest, null, 2));
  return manifest;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const result = assemble();
  console.log(`Kedaya review base: ${result.publishedAssets.length} compiled assets; ${result.changes.length} production patches; ${path.resolve(root, '../../backend/internal/web/dist')}`);
}
