"""Package YumeBox from the repository root. `all` builds Android and the host desktop targets."""
import argparse
import os
import platform
import shutil
import subprocess
import sys
import tempfile

from ci.openwrt_targets import CORES
from version import ROOT, artifact_version, current

TARGETS = {
    'windows': 'windows/amd64,windows/arm64',
    'linux': 'linux/amd64,linux/arm64',
    'macos': 'darwin/amd64,darwin/arm64',
}
PAGES = ('openwrt', 'webpage')
OPENWRT_MIHOMO = {f'openwrt-mihomo-{arch}': arch for arch in CORES}
for system in ('windows', 'linux'):
    for target in TARGETS[system].split(','):
        TARGETS[target.replace('/', '-')] = target


def android(args):
    project = ROOT / 'android'
    tools = ROOT / 'scripts/android'
    if not args.prepared:
        from desktop import alpha

        source = project / 'kernel/sources/mihomo'
        if not (source / 'go.mod').is_file():
            subprocess.run([sys.executable, tools / 'sync_kernel.py', 'alpha', '--bundled'],
                           cwd=project, check=True)
        actual = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=source, text=True).strip()
        if actual != alpha.REV:
            raise ValueError('Bundled Android builds require the pinned Alpha revision. '
                             'Run scripts/android/sync_kernel.py alpha --bundled after preserving local kernel edits.')
        selected = subprocess.check_output(['go', 'list', '-mod=readonly', '-m', alpha.YAML_MODULE],
                                           cwd=project / 'kernel/adapters/mihomo', text=True).strip()
        if selected != f"{alpha.YAML_MODULE} {alpha.LOCK['yamlVersion']}":
            raise ValueError(f'Unexpected Android Mihomo YAML module: {selected}')
        subprocess.run([sys.executable, tools / 'native-build.py', '--all', '--channel', 'alpha'], cwd=project, check=True)
    version = current()
    gradle = ['cmd.exe', '/d', '/c', 'gradlew.bat'] if os.name == 'nt' else ['sh', './gradlew']
    options = [
        '-Pkernel.channel=alpha',
        '-Pbuild.number=' + str(version['number']), '-Pbuild.branch=' + version['branch'],
        '-Pbuild.hash=' + version['hash'],
        '-Pbuild.suffix=' + version.get('suffix', ''),
    ]
    if args.channel:
        update = 'pre' if args.channel == 'nightly' else args.channel
        repo = os.getenv('GITHUB_REPOSITORY', 'YumeYucca/YumeBox')
        base = 'https://update.yumebox.yumeyuka.moe' if args.channel != 'pr' and repo == 'YumeYucca/YumeBox' else ''
        options.extend(['-Pupdate.channel=' + update, '-Pupdate.baseUrl=' + base,
                        '-Papk.output.tail=v' + artifact_version(version)])
    subprocess.run([*gradle, 'package' + args.variant.capitalize(), '--no-daemon', '--build-cache', *options],
                   cwd=project, check=True)


def openwrt_mihomo(arch):
    from desktop import alpha

    output = ROOT / 'openwrt/dist/bin' / arch
    output.mkdir(parents=True, exist_ok=True)
    # Alpha's cache is host-oriented; isolate each cross-build before replacing the SDK input.
    with tempfile.TemporaryDirectory(prefix='.mihomo-', dir=output) as stage:
        goarch, tune, _ = CORES[arch]
        binary = alpha.build('linux', goarch, dest=stage, openwrt=True, tune=tune)
        from openwrt import check_core
        check_core(binary, arch)
        env = dict(os.environ, GOOS='linux', GOARCH=goarch, CGO_ENABLED='0')
        if tune:
            key, value = tune.split('=', 1)
            env[key] = value
        helper = os.path.join(stage, 'yumebox-override')
        subprocess.run(['go', 'build', '-trimpath', '-ldflags=-s -w', '-o', helper, './cmd/yumebox-override'],
                       cwd=ROOT / 'desktop', env=env, check=True)
        os.replace(binary, output / 'mihomo')
        os.replace(helper, output / 'yumebox-override')
    licenses = output / 'licenses'
    licenses.mkdir(exist_ok=True)
    shutil.copyfile(ROOT / 'desktop/resources/licenses/Mihomo.txt', licenses / 'Mihomo.txt')
    print('Built:', output / 'mihomo')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('target', choices=['android', *TARGETS, *PAGES, *OPENWRT_MIHOMO, 'all'])
    parser.add_argument('--variant', choices=['debug', 'release'], default='release')
    parser.add_argument('--channel', choices=['pr', 'nightly', 'stable'], help='Android CI update and APK naming policy')
    parser.add_argument('--prepared', action='store_true', help='reuse Android native build outputs')
    args = parser.parse_args()
    if args.target in PAGES:
        from dashboard import build
        build(args.target)
        if args.target == 'openwrt':
            from openwrt import prepare
            prepare()
        return
    if args.target in OPENWRT_MIHOMO:
        openwrt_mihomo(OPENWRT_MIHOMO[args.target])
        return
    if args.target in ('android', 'all'):
        android(args)
    if args.target != 'android':
        system = platform.system().lower() if args.target == 'all' else args.target
        target = 'macos' if system == 'darwin' else system
        subprocess.run([sys.executable, ROOT / 'scripts/desktop/native.py', '--platforms', TARGETS[target]],
                       cwd=ROOT / 'desktop', check=True)


if __name__ == '__main__':
    main()
