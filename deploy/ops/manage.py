#!/usr/bin/env python3
"""Sub2API 主机运维包（与应用镜像独立发布）。在仓库根目录执行：

  python3 deploy/ops/manage.py build /tmp/sub2api-ops-package
  sudo python3 /tmp/sub2api-ops-package/manage.py check
  sudo python3 /tmp/sub2api-ops-package/manage.py install

使用对应版本的完整 Git 检出、Go 和 Linux ARM64 目标。build 输出到全新目录；
传到目标机时保留整个目录，不要只传脚本。可用 stage /tmp/new-root 演练文件安装。
目标机需要 Docker、systemd、nginx、Python 3、jq、curl、gzip、flock 和已配置好
R2 的 Sub2API（容器名 sub2api / sub2api-postgres）。站点路径可用 --site 指定。

首次迁移：在该站点的 HTTPS server 块中添加下列一行，与本包的 map 一同生效：
    if (-f /run/sub2api-behavior/$sub2api_inference_guard) { return 429; }
先执行 install，由它统一 nginx -t 并按需 reload。已有部署先 check；install 只补缺，
遇到内容冲突会在写入前停止。升级或回退先将报告的差异文件备份到加载目录外，
确认维护任务空闲，再用目标 Git 版本重新构建安装。站点文件、R2 密钥、临时限流、
数据库快照与恢复结果由主机管理。首次安装后手动运行：
  sudo systemctl start sub2api-r2-verify.service
  sudo systemctl list-timers 'sub2api-*'
  sudo journalctl -u sub2api-r2-verify.service -n 20
只有最近的恢复验证和备份记录满足条件时，日志保留任务才会实际清理。
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent
OPS = Path('opt/sub2api-ops')
UNITS = Path('etc/systemd/system')
SITE = Path('/etc/nginx/sites-enabled/api.zhouz.online')
HOOK = 'if (-f /run/sub2api-behavior/$sub2api_inference_guard) { return 429; }'
MAP = '21-sub2api-behavior.conf'
TIMERS = ['sub2api-' + x + '.timer' for x in ('behavior', 'behavior-expire', 'r2-verify', 'log-retention')]
FILES = {name: OPS / name for name in ('watch.py', 'log-retention', 'verify-r2', 'r2check')}
FILES[MAP] = Path('etc/nginx/conf.d') / MAP
for timer in TIMERS:
    for name in (timer, timer.replace('.timer', '.service')):
        FILES[name] = UNITS / name


def run(*args, **kw):
    subprocess.run([str(x) for x in args], check=True, **kw)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def build(out):
    backend = HERE.parents[1] / 'backend'
    if out.exists():
        raise SystemExit('Choose a new package directory')
    with tempfile.TemporaryDirectory(dir=out.parent) as tmp:
        directory = Path(tmp)
        for name in [*FILES, 'manage.py']:
            if name != 'r2check':
                (directory / name).write_bytes((HERE / name).read_bytes().replace(b'\r\n', b'\n'))
        env = dict(os.environ, CGO_ENABLED='0', GOARCH='arm64', GOOS='linux')
        run('go', 'build', '-mod=readonly', '-buildvcs=false', '-trimpath', '-p', '2',
            '-ldflags', '-s -w', '-o', directory / 'r2check', './cmd/r2check', cwd=backend, env=env)
        manifest = {name: digest(directory / name) for name in [*FILES, 'manage.py']}
        (directory / 'sha256.json').write_text(json.dumps(manifest, indent=2) + '\n')
        directory.rename(out)
    print('Built', out)


def validate():
    manifest = json.loads((HERE / 'sha256.json').read_text())
    if set(manifest) != set(FILES) | {'manage.py'}:
        raise SystemExit('Unexpected package contents')
    for name, expected in manifest.items():
        if (HERE / name).is_symlink() or digest(HERE / name) != expected:
            raise SystemExit('Package mismatch: ' + name)
    for name in ('log-retention', 'verify-r2'):
        run('bash', '-n', HERE / name)
    run(sys.executable, '-B', HERE / 'watch.py', '--test')
    with (HERE / 'r2check').open('rb') as binary:
        elf = binary.read(20)
    if elf[:6] != b'\x7fELF\x02\x01' or elf[18:20] != b'\xb7\x00':
        raise SystemExit('Expected Linux ARM64 helper')


def reconcile(action, root, site):
    stage = action == 'stage'
    if stage:
        if root == Path('/') or root.is_symlink():
            raise SystemExit('Use a separate staging directory')
        root.mkdir(parents=True, exist_ok=True)
    elif os.geteuid() != 0:
        raise SystemExit('Run check/install as root on the target host')
    validate()
    missing, conflicts = [], []
    for name, relative in FILES.items():
        dest = root / relative
        if dest.is_symlink() or not dest.resolve().is_relative_to(root):
            conflicts.append(name)
        elif not dest.exists():
            missing.append(name)
        elif not dest.is_file() or digest(dest) != digest(HERE / name):
            conflicts.append(name)
    if conflicts:
        raise SystemExit('Content differs: ' + ', '.join(conflicts))
    if not stage:
        if sum(line.strip() == HOOK for line in site.read_text().splitlines()) != 1:
            raise SystemExit('Expected exactly one HTTPS server hook; see --help')
        if action == 'check' and missing:
            raise SystemExit('Missing: ' + ', '.join(missing))
    created = []
    try:
        for name in missing:
            dest = root / FILES[name]
            dest.parent.mkdir(parents=True, exist_ok=True, mode=0o700 if FILES[name].parent == OPS else 0o755)
            with tempfile.NamedTemporaryFile(dir=dest.parent, delete=False) as f:
                tmp = Path(f.name)
                f.write((HERE / name).read_bytes())
            try:
                tmp.chmod(0o700 if FILES[name].parent == OPS else 0o644)
                os.link(tmp, dest)
                created.append(dest)
            finally:
                tmp.unlink(missing_ok=True)
        if not stage:
            run('nginx', '-t')
    except BaseException:
        for path in reversed(created):
            path.unlink(missing_ok=True)
        raise
    if not stage:
        if action == 'install':
            Path('/run/sub2api-behavior').mkdir(mode=0o711, exist_ok=True)
            run('systemctl', 'daemon-reload')
            run('systemctl', 'reload', 'nginx')
            run('systemctl', 'enable', '--now', *TIMERS)
        for timer in TIMERS:
            run('systemctl', 'is-enabled', '--quiet', timer)
            run('systemctl', 'is-active', '--quiet', timer)
        run('curl', '-fsS', '--max-time', '5', 'http://127.0.0.1:8080/health', stdout=subprocess.DEVNULL)
    print(action, 'files:', len(FILES), 'created:', len(created))


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument('action', choices=('build', 'stage', 'check', 'install'), nargs='?', default='check')
    parser.add_argument('directory', type=Path, nargs='?')
    parser.add_argument('--site', type=Path, default=SITE)
    args = parser.parse_args()
    if (args.action in ('stage', 'build')) != bool(args.directory):
        parser.error('Only build and stage require a directory')
    if args.action == 'build':
        build(args.directory.resolve())
    else:
        reconcile(args.action, args.directory.resolve() if args.directory else Path('/'), args.site)


if __name__ == '__main__':
    main()
