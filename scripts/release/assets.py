"""The same allowlist drives staging, Telegram albums and stable releases."""
import argparse
import hashlib
import json
import os
import sys
from pathlib import Path
import zipfile

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from ci.openwrt_targets import bundle, feed_files, targets


DESKTOP = ('windows-amd64', 'windows-arm64', 'linux-amd64', 'linux-arm64', 'macos')
VARIANTS = ('builtin', 'external')
GEO = {'assets/geoip.metadb.xz', 'assets/geosite.dat.xz', 'assets/ASN.mmdb.xz'}


def apk_name(version, variant, channel):
    prefix = f'YumeBox-{variant}' + ('-pr' if channel == 'pr' else '')
    return f"{prefix}-{version['name']}.apk"


def desktop_files(target, version):
    """Keep the numeric package revision in MyGo paths, not in download names."""
    base = version['base']
    revision = f"{base}.{version['code']}"
    stem = f'yumebox-{revision}'
    public = f'YumeBox-{target}'
    if target == 'macos':
        for arch in ('amd64', 'arm64'):
            folder = Path(f'darwin-{arch}')
            for ext in ('dmg', 'pkg', 'zip'):
                source = f'{stem}-macos-{arch}' if ext == 'zip' else f'{stem}-{arch}'
                yield folder / f'{source}.{ext}', f'{public}-{arch}-v{base}.{ext}'
        return
    system, arch = target.split('-')
    if system == 'windows':
        yield Path(target) / f'yumebox-setup-{base}-{arch}.exe', f'{public}-setup-v{base}.exe'
        yield Path(f'{stem}-{target}-portable.zip'), f'{public}-portable-v{base}.zip'
        return
    rpm = {'amd64': 'x86_64', 'arm64': 'aarch64'}[arch]
    linux = f'{public}-v{base}'
    yield Path(target) / f'yumebox_{revision}_{arch}.deb', f'{linux}.deb'
    yield Path(target) / f'{stem}-1.{rpm}.rpm', f'{linux}.rpm'
    for ext in ('tar.gz', 'AppImage'):
        yield Path(target) / f'{stem}-{target}.{ext}', f'{linux}.{ext}'


def groups(version, channel):
    result = {'Android': [apk_name(version, variant, channel) for variant in VARIANTS]}
    for target in DESKTOP:
        platform = {'windows': 'Windows', 'linux': 'Linux', 'macos': 'macOS'}[target.split('-')[0]]
        result.setdefault(platform, []).extend(name for _, name in desktop_files(target, version))
    return result


def release_files(version):
    packages = groups(version, 'stable')
    names = [name for platform in ('Android', 'Windows', 'Linux') for name in packages[platform]]
    names.extend(bundle(row, version) for row in targets())
    if os.environ.get('OPENWRT_FEED') == 'true':
        names.extend(feed_files(version))
    return names


def digest(path):
    with path.open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()


def check_files(directory, names):
    actual = {p.name for p in directory.iterdir()}
    expected = set(names)
    if actual != expected:
        raise ValueError(f'Missing: {expected - actual}; unexpected: {actual - expected}')
    for name in names:
        path = directory / name
        if path.is_symlink() or not path.is_file() or not path.stat().st_size:
            raise ValueError(f'Invalid package: {path}')


def checksums(directory, names, output):
    lines = [f'{digest(directory / name)}  {name}\n' for name in names]
    output.write_text(''.join(lines), encoding='ascii', newline='\n')


def verify_apk(path, version, variant, build):
    info = json.loads(path.with_suffix('.apk.json').read_text(encoding='utf8'))
    expected = dict(versionName=version['name'], versionCode=version['code'], variant=build,
                    geo=variant, signed=True, kernelChannel='alpha', sha256=digest(path))
    for key, value in expected.items():
        if info.get(key) != value:
            raise ValueError(f'{path}: invalid {key}')
    with zipfile.ZipFile(path) as apk:
        names = set(apk.namelist())
        if 'lib/arm64-v8a/libmihomo.so' not in names or 'lib/arm64-v8a/libpreview.so' not in names:
            raise ValueError(f'{path}: missing arm64-v8a bootstrap')
        # The editor and APK loader also ship XZ files; only inspect database assets.
        geo = names & (GEO | {'assets/country.mmdb.xz', 'assets/BundleMRS.7z'})
        if geo != (GEO if variant == 'builtin' else set()):
            raise ValueError(f'{path}: invalid Geo payload {geo}')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('target', choices=[*DESKTOP, 'android', 'release'])
    parser.add_argument('--channel', choices=['pr', 'nightly', 'stable'])
    parser.add_argument('--variant', choices=VARIANTS)
    args = parser.parse_args()
    version = json.loads(os.environ['YUME_VERSION'])
    publish = Path('publish')
    if args.target == 'release':
        names = release_files(version)
        check_files(publish, names)
        checksums(publish, names, publish / 'SHA256SUMS')
        return
    publish.mkdir()
    if args.target == 'android':
        if not args.variant or not args.channel:
            parser.error('Android requires --channel and --variant')
        build = 'debug' if args.channel == 'pr' else 'release'
        name = apk_name(version, args.variant, args.channel)
        apk = Path('android/output_apk') / build / name
        verify_apk(apk, version, args.variant, build)
        os.link(apk, publish / name)
        return
    for relative, name in desktop_files(args.target, version):
        src = Path('desktop/dist') / relative
        if not src.is_file() or not src.stat().st_size:
            raise ValueError(f'Missing package: {src}')
        os.link(src, publish / name)


if __name__ == '__main__':
    main()
