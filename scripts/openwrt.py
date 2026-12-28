"""Prepare the local OpenWrt feed and validate inputs before handing it to the SDK."""
import argparse
import gzip
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import tarfile

from ci.openwrt_targets import CORES, PACKAGES, bundle, feed_packages, targets
from desktop import alpha
from version import ROOT, artifact_version, current

DIST = ROOT / 'openwrt/dist'
# ELF class, byte order and e_machine.
MACHINES = {
    '386': (1, 1, 3), 'amd64': (2, 1, 62), 'arm': (1, 1, 40), 'arm64': (2, 1, 183),
    'mips': (1, 2, 8), 'mipsle': (1, 1, 8), 'mips64': (2, 2, 8),
    'loong64': (2, 1, 258), 'riscv64': (2, 1, 243),
}


def check_core(binary, arch):
    data = binary.read_bytes()
    goarch, tune, _ = CORES[arch]
    bits, endian, machine = MACHINES[goarch]
    if (data[:6] != b'\x7fELF' + bytes([bits, endian])
            or int.from_bytes(data[18:20], 'little' if endian == 1 else 'big') != machine
            or f'GOARCH={goarch}\n'.encode() not in data or (tune and f'{tune}\n'.encode() not in data)
            or b'GOOS=linux' not in data or b'CGO_ENABLED=0' not in data
            or f'alpha-{alpha.REV[:8]}'.encode() not in data or b'with_gvisor' not in data
            or b'yaml-fix-merge-anchor-to-spec' not in data):
        raise ValueError(f'Expected Linux {arch} Mihomo alpha-{alpha.REV[:8]} with gVisor and yq: {binary}')


def prepare(core=None):
    version = current()
    if not re.fullmatch(r'\d+\.\d+\.\d+', version['base']) or not isinstance(version['code'], int):
        raise ValueError('Invalid OpenWrt version')
    web = DIST / 'web'
    from dashboard import validate
    validate(web)
    licenses = DIST / 'licenses'
    licenses.mkdir(exist_ok=True)
    overrides = DIST / 'overrides'
    shutil.copytree(ROOT / 'android/data/assets/overrides/builtin', overrides / 'builtin', dirs_exist_ok=True)
    shutil.copy2(ROOT / 'override/rust/src/engine/js/prelude.js', overrides)
    shutil.copyfile(ROOT / 'LICENSE', licenses / 'LICENSE')
    for name in ('Lucide.txt', 'MyGo.txt'):
        shutil.copyfile(ROOT / 'desktop/resources/licenses' / name, licenses / name)
    config = f"PKG_VERSION:={version['base']}\nPKG_RELEASE:={version['code']}\n"
    if core:
        config += f"YUME_CORE:={core}\nYUME_ARCHES:={' '.join(CORES[core][2])}\n"
    (DIST / 'version.mk').write_text(config, encoding='ascii', newline='\n')


def inventory(row, version):
    revision = f"{version['base']}-r{version['code']}"
    if row['series'] == '24.10':
        files = [f"{pkg}_{revision}_{row['arch'] if pkg == 'yumebox-mihomo-alpha' else 'all'}.ipk"
                 for pkg in PACKAGES]
        return files + ['Packages', 'Packages.gz', 'index.json']
    return [f'{pkg}-{revision}.apk' for pkg in PACKAGES] + ['packages.adb', 'index.json']


def checksums(folder, names):
    lines = []
    for name in names:
        path = folder / name
        if path.is_symlink() or not path.is_file() or not path.stat().st_size:
            raise ValueError(f'Missing or invalid SDK output: {path}')
        with path.open('rb') as stream:
            lines.append(f"{hashlib.file_digest(stream, 'sha256').hexdigest()}  {name}\n")
    return ''.join(lines)


def archive(folder, row, version):
    index = json.loads((folder / 'index.json').read_text(encoding='utf8'))
    expected = dict.fromkeys(PACKAGES, f"{version['base']}-r{version['code']}")
    if index['architecture'] != row['arch'] or index['packages'] != expected:
        raise ValueError(f'Unexpected SDK index: {index}')
    files = inventory(row, version)
    (folder / 'SHA256SUMS').write_text(checksums(folder, files), encoding='ascii', newline='\n')
    with tarfile.open(bundle(row, artifact_version(version)), 'w:gz', compresslevel=1) as tar:
        for name in [*files, 'SHA256SUMS']:
            tar.add(folder / name, arcname=name)


def flatten(source, public, version):
    """GitHub Release assets share a single flat directory."""
    public.mkdir()
    records = []
    for row in targets(full=not version.get('quick')):
        directory = source / row['branch'] / row['arch'] / 'yumebox'
        files = list(feed_packages(row, version))
        if row['series'] == '24.10':
            # opkg always appends /Packages.gz and /Packages.sig to the feed URL.
            # Keep SDK metadata intact, including dependency and ABI information.
            index = (directory / 'Packages').read_text(encoding='utf8')
            for name in files:
                record, = [r for r in index.strip().split('\n\n') if f'Filename: {name}' in r.splitlines()]
                path = directory / name
                with path.open('rb') as stream:
                    digest = hashlib.file_digest(stream, 'sha256').hexdigest()
                if f'SHA256sum: {digest}' not in record.splitlines():
                    raise ValueError(f'Wrong opkg digest for {name}')
                records.append(record)
                path.rename(public / name)
        else:
            # apk mkndx reads the selected noarch packages from the same directory
            # as the target-specific core. Name them exactly as pkgname-spec will.
            for name in files:
                original = name.split(f"-{row['branch']}-", 1)[0] + '.apk'
                (directory / original).rename(public / name)
    data = ('\n\n'.join(records) + '\n\n').encode()
    # Match the OpenWrt SDK padding for older usign implementations.
    if (64 + len(data)) % 128 in (110, 111):
        data += b'\n\n'
    (source / 'Packages').write_bytes(data)
    (public / 'Packages.gz').write_bytes(gzip.compress(data, mtime=0))


def assemble(archives, public, version):
    rows = list(targets(full=not version.get('quick')))
    bundle_version = artifact_version(version)
    if {p.name for p in archives.iterdir()} != {bundle(row, bundle_version) for row in rows}:
        raise ValueError('Incomplete or unexpected OpenWrt artifact set')
    source = public.parent / 'sdk-feeds'
    for row in rows:
        directory = source / row['branch'] / row['arch'] / 'yumebox'
        directory.mkdir(parents=True)
        files = inventory(row, version)
        with tarfile.open(archives / bundle(row, bundle_version)) as tar:
            if sorted(tar.getnames()) != sorted([*files, 'SHA256SUMS']):
                raise ValueError(f'Unexpected archive contents for {row}')
            for name in files:
                if not tar.getmember(name).isfile():
                    raise ValueError(f'Not a regular file: {name}')
                tar.extract(name, directory, filter='data')
            if checksums(directory, files).encode() != tar.extractfile('SHA256SUMS').read():
                raise ValueError(f'Corrupt OpenWrt bundle for {row}')
    flatten(source, public, version)


def installer(public, base, version):
    base = base.rstrip('/')
    if not re.fullmatch(r'https://[a-zA-Z0-9.-]+(?:/[a-zA-Z0-9._-]+)*', base):
        raise ValueError('Expected an HTTPS public feed URL')
    paths = [f"{row['branch']}/{row['arch']}" for row in targets()]
    keys = {}
    script = (ROOT / 'openwrt/install.sh').read_text(encoding='utf8')
    for token, name in [('USIGN', 'key-build.pub'), ('APK', 'public-key.pem')]:
        keys[name] = hashlib.sha256((public / name).read_bytes()).hexdigest()
        script = script.replace(f'@{token}_SHA@', keys[name])
    channel = version.get('channel', 'stable')
    apk_key = 'yumebox-nightly.pem' if channel == 'nightly' else 'yumebox.pem'
    script = script.replace('@BASE@', base).replace('@TARGETS@', '|'.join(paths)).replace('@APK_KEY@', apk_key)
    (public / 'install.sh').write_text(script, encoding='utf8', newline='\n')
    manifest = dict(version=version['base'], code=version['code'], channel=channel, keys=keys, targets=paths)
    if version.get('quick'):
        manifest['updated'] = [f"{row['branch']}/{row['arch']}" for row in targets(full=False)]
    (public / 'feed.json').write_text(json.dumps(manifest, indent=2) + '\n', encoding='ascii')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    action = parser.add_mutually_exclusive_group(required=True)
    action.add_argument('arch', nargs='?', choices=CORES)
    action.add_argument('--bundle', nargs=2, metavar=('SERIES', 'ARCH'))
    action.add_argument('--assemble', action='store_true')
    action.add_argument('--installer', metavar='BASE_URL')
    args = parser.parse_args()
    if args.bundle:
        series, arch = args.bundle
        row, = [t for t in targets() if (t['series'], t['arch']) == (series, arch)]
        archive(Path(os.environ['ARTIFACTS_DIR']) / 'bin/packages' / arch / 'yumebox', row, current())
    elif args.assemble:
        assemble(Path('bundles'), Path('public'), current())
    elif args.installer:
        installer(Path('public'), args.installer, current())
    else:
        check_core(DIST / 'bin' / args.arch / 'mihomo', args.arch)
        prepare(args.arch)
