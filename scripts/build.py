"""Package YumeBox from the repository root. `all` builds Android and the host desktop targets."""
import argparse
import os
import platform
import shutil
import subprocess
import sys
import tempfile

from ci.openwrt_targets import CORES
from version import ROOT, current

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
        if not (project / 'kernel/sources/mihomo/go.mod').is_file():
            subprocess.run([sys.executable, tools / 'sync_kernel.py', 'alpha'], cwd=project, check=True)
        subprocess.run([sys.executable, tools / 'native-build.py', '--all', '--channel', 'alpha'], cwd=project, check=True)
    version = current()
    gradle = ['cmd.exe', '/d', '/c', 'gradlew.bat'] if os.name == 'nt' else ['sh', './gradlew']
    options = [
        '-Pkernel.channel=alpha', '-Pgeo.bundle=' + str(args.builtin).lower(),
        '-Pbuild.number=' + str(version['number']), '-Pbuild.branch=' + version['branch'],
        '-Pbuild.hash=' + version['hash'],
    ]
    if args.channel:
        update = 'pre' if args.channel == 'nightly' else args.channel
        options.extend(['-Pupdate.channel=' + update, '-Pupdate.baseUrl=' + os.getenv('UPDATE_BASE', ''),
                        '-Papk.output.tail=' + version['name']])
        if args.channel == 'pr':
            options.append('-Papk.output.channel=pr')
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
        os.replace(binary, output / 'mihomo')
    licenses = output / 'licenses'
    licenses.mkdir(exist_ok=True)
    shutil.copyfile(ROOT / 'desktop/resources/licenses/Mihomo.txt', licenses / 'Mihomo.txt')
    print('Built:', output / 'mihomo')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('target', choices=['android', *TARGETS, *PAGES, *OPENWRT_MIHOMO, 'all'])
    parser.add_argument('--variant', choices=['debug', 'release'], default='release')
    parser.add_argument('--builtin', action='store_true', help='bundle Geo in the APK')
    parser.add_argument('--channel', choices=['pr', 'nightly', 'stable'], help='Android CI update and APK naming policy')
    parser.add_argument('--prepared', action='store_true', help='reuse Android native build outputs')
    args = parser.parse_args()
    if args.target in PAGES:
        from geo import prepare_browser_asn
        prepare_browser_asn()
        subprocess.run(['go', 'tool', 'mygo', 'build', '-platform', 'web', '-version', current()['base']],
                       cwd=ROOT / args.target, check=True)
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
