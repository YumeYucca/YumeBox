"""OpenWrt package ABIs, shared by the SDK matrix and stable asset inventory."""
import json
import os
from pathlib import Path
import sys

if __name__ == '__main__':
    sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from version import artifact_name

# Match nikkinikki-org/OpenWrt-nikki v1.27.0 package architectures and series exclusions.
CORES = {
    'amd64': ('amd64', 'GOAMD64=v1', ['x86_64']),
    '386': ('386', 'GO386=softfloat', ['i386_pentium4']),
    'arm64': ('arm64', 'GOARM64=v8.0', [
        'aarch64_generic', 'aarch64_cortex-a53', 'aarch64_cortex-a72', 'aarch64_cortex-a76']),
    'armv5': ('arm', 'GOARM=5,softfloat', ['arm_cortex-a9']),
    'armv7': ('arm', 'GOARM=7,hardfloat', [
        'arm_cortex-a5_vfpv4', 'arm_cortex-a7_neon-vfpv4',
        'arm_cortex-a8_vfpv3', 'arm_cortex-a9_vfpv3-d16', 'arm_cortex-a9_neon', 'arm_cortex-a15_neon-vfpv4']),
    'mips': ('mips', 'GOMIPS=softfloat', ['mips_24kc', 'mips_4kec', 'mips_mips32']),
    'mipsle': ('mipsle', 'GOMIPS=softfloat', [
        'mipsel_24kc', 'mipsel_24kc_24kf', 'mipsel_74kc', 'mipsel_mips32']),
    'mips64': ('mips64', 'GOMIPS64=softfloat', ['mips64_octeonplus']),
    'loong64': ('loong64', '', ['loongarch64_generic']),
    'riscv64': ('riscv64', 'GORISCV64=rva20u64', ['riscv64_riscv64', 'riscv64_generic']),
}
SERIES = {'24.10': 'openwrt-24.10', '25.12': 'openwrt-25.12', 'SNAPSHOT': 'SNAPSHOT'}
KERNEL_PACKAGE = 'yumebox-kernel'
PACKAGES = (KERNEL_PACKAGE, 'yumebox', 'yumebox-dashboard', 'luci-app-yumebox')

COMMON_SERIES = ('24.10', '25.12')
COMMON_ARCHES = ('x86_64', 'aarch64_generic', 'aarch64_cortex-a53', 'aarch64_cortex-a72', 'aarch64_cortex-a76')


def common_target(series, arch):
    return series in COMMON_SERIES and arch in COMMON_ARCHES


def targets(*, full=True):
    for series, branch in SERIES.items():
        for core, (_, _, arches) in CORES.items():
            for arch in arches:
                if series == '24.10' and arch == 'riscv64_generic':
                    continue
                if series != '24.10' and arch in ('mips_4kec', 'riscv64_riscv64'):
                    continue
                if not full and not common_target(series, arch):
                    continue
                yield dict(series=series, branch=branch, arch=arch, core=core)


def build_matrix(*, full, pull_request):
    rows = list(targets(full=full))
    if pull_request and not full:
        # Cover both package managers and both core architectures. Only release
        # workflows need every Cortex variant of the same arm64 payload.
        rows = [row for row in rows if row['arch'] in ('x86_64', 'aarch64_generic')]
    return rows


def bundle(target, version):
    return artifact_name('openwrt', version, 'tar.gz', arch=target['arch'], firmware=target['series'])


def feed_packages(row, version):
    """One canonical copy of each architecture-independent package per series."""
    revision = f"{version['base']}-r{version['code']}"
    for name in PACKAGES:
        native = name == KERNEL_PACKAGE
        if not native and row['arch'] != 'x86_64':
            continue
        if row['series'] == '24.10':
            yield f"{name}_{revision}_{row['arch'] if native else 'all'}.ipk"
        else:
            yield f"{name}-{revision}-{row['branch']}-{row['arch'] if native else 'noarch'}.apk"


def feed_files(version, *, rows=None):
    yield from ('Packages.gz', 'Packages.sig', 'key-build.pub', 'public-key.pem', 'install.sh', 'feed.json')
    if rows is None:
        rows = targets(full=not version.get('quick'))
    for row in rows:
        yield from feed_packages(row, version)
        if row['series'] != '24.10':
            yield f"{row['branch']}-{row['arch']}.adb"


if __name__ == '__main__':
    rows = build_matrix(full=os.getenv('OPENWRT_FULL', 'true') == 'true',
                        pull_request=os.getenv('GITHUB_EVENT_NAME') == 'pull_request')
    with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf8') as f:
        print('matrix=' + json.dumps({'include': rows}, separators=(',', ':')), file=f)
        print('cores=' + json.dumps(sorted({row['core'] for row in rows})), file=f)
        print('packages=' + ' '.join(PACKAGES), file=f)
