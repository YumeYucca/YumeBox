"""OpenWrt package ABIs, shared by the SDK matrix and stable asset inventory."""
import json
import os
import sys

# Use a common CPU baseline within each family. Go's ARM port needs ARMv5+.
# The 32-bit PowerPC, big-endian ARM and POWER8-incompatible e5500 SDKs
# have no compatible upstream Go target.
CORES = {
    'amd64': ('amd64', 'GOAMD64=v1', ['x86_64']),
    '386': ('386', 'GO386=softfloat', ['i386_pentium-mmx', 'i386_pentium4']),
    'arm64': ('arm64', 'GOARM64=v8.0', [
        'aarch64_generic', 'aarch64_cortex-a53', 'aarch64_cortex-a72', 'aarch64_cortex-a76']),
    'armv5': ('arm', 'GOARM=5,softfloat', ['arm_arm926ej-s', 'arm_xscale', 'arm_cortex-a7', 'arm_cortex-a9']),
    'armv6': ('arm', 'GOARM=6,hardfloat', ['arm_arm1176jzf-s_vfp']),
    'armv7': ('arm', 'GOARM=7,hardfloat', [
        'arm_cortex-a5_vfpv4', 'arm_cortex-a7_neon-vfpv4', 'arm_cortex-a7_vfpv4',
        'arm_cortex-a8_vfpv3', 'arm_cortex-a9_vfpv3-d16', 'arm_cortex-a9_neon', 'arm_cortex-a15_neon-vfpv4']),
    'mips': ('mips', 'GOMIPS=softfloat', ['mips_24kc', 'mips_4kec', 'mips_mips32']),
    'mipsle': ('mipsle', 'GOMIPS=softfloat', [
        'mipsel_24kc', 'mipsel_24kc_24kf', 'mipsel_74kc', 'mipsel_mips32']),
    'mips64': ('mips64', 'GOMIPS64=softfloat', ['mips64_mips64r2', 'mips64_octeonplus']),
    'mips64le': ('mips64le', 'GOMIPS64=softfloat', ['mips64el_mips64r2']),
    'loong64': ('loong64', '', ['loongarch64_generic']),
    'riscv64': ('riscv64', 'GORISCV64=rva20u64', ['riscv64_riscv64', 'riscv64_generic']),
}
SERIES = {'24.10': 'openwrt-24.10', '25.12': 'openwrt-25.12', 'SNAPSHOT': 'SNAPSHOT'}
PACKAGES = ('yumebox-mihomo-alpha', 'yumebox', 'yumebox-dashboard', 'luci-app-yumebox')


def targets(full=True):
    for series, branch in SERIES.items():
        if not full and series == 'SNAPSHOT':
            continue
        for core, (_, _, arches) in CORES.items():
            if not full and core not in ('amd64', 'arm64'):
                continue
            for arch in arches:
                if series == '24.10' and arch == 'riscv64_generic':
                    continue
                if series != '24.10' and arch in ('mips_4kec', 'riscv64_riscv64'):
                    continue
                yield dict(series=series, branch=branch, arch=arch, core=core)


def bundle(target, version):
    return f"YumeBox-openwrt-{target['series']}-{target['arch']}-v{version['base']}.tar.gz"


def feed_packages(row, version):
    """One canonical copy of each architecture-independent package per series."""
    revision = f"{version['base']}-r{version['code']}"
    for name in PACKAGES:
        native = name == 'yumebox-mihomo-alpha'
        if not native and row['arch'] != 'x86_64':
            continue
        if row['series'] == '24.10':
            yield f"{name}_{revision}_{row['arch'] if native else 'all'}.ipk"
        else:
            yield f"{name}-{revision}-{row['branch']}-{row['arch'] if native else 'noarch'}.apk"


def feed_files(version):
    yield from ('Packages.gz', 'Packages.sig', 'key-build.pub', 'public-key.pem', 'install.sh', 'feed.json')
    for row in targets():
        yield from feed_packages(row, version)
        if row['series'] != '24.10':
            yield f"{row['branch']}-{row['arch']}.adb"


if __name__ == '__main__':
    rows = list(targets(sys.argv[1] == 'full'))
    with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf8') as f:
        print('matrix=' + json.dumps({'include': rows}, separators=(',', ':')), file=f)
        print('cores=' + json.dumps(sorted({row['core'] for row in rows})), file=f)
        print('packages=' + ' '.join(PACKAGES), file=f)
