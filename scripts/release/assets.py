"""The same allowlist drives staging, Telegram and GitHub releases."""
import argparse
import hashlib
import json
import lzma
import os
import sys
from pathlib import Path
import zipfile

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from ci.openwrt_targets import bundle, feed_files, targets
from geo import ASSETS


DESKTOP = ('windows-amd64', 'windows-arm64', 'linux-amd64', 'linux-arm64', 'macos')
GEO = {'assets/geoip.metadb.xz': 'geoip.metadb', 'assets/geosite.dat.xz': 'geosite.dat',
       'assets/ASN.mmdb.xz': 'GeoLite2-ASN.mmdb'}
SIGNATURE_FILES = ['SHA256SUMS', 'SHA256SUMS.asc', 'yumebox-archive-key.asc']


def apk_name(version):
    return f"YumeBox-android-v{version['name']}.apk"


def web_name(version):
    return f"YumeBox-web-v{version['name']}.zip"


def package_web(site, output):
    from dashboard import validate
    validate(site)
    if not (site / 'wasm_exec.js').stat().st_size:
        raise ValueError('Missing WASM runtime')
    with zipfile.ZipFile(output, 'x', zipfile.ZIP_DEFLATED) as archive:
        for path in sorted(site.rglob('*')):
            if path.is_symlink():
                raise ValueError(f'Unexpected link in Web build: {path}')
            if path.is_file():
                archive.write(path, path.relative_to(site))


def desktop_files(target, version):
    """Keep the numeric package revision in MyGo paths, not in download names."""
    base = version['base']
    tag = 'v' + version['name']
    revision = f"{base}.{version['code']}"
    stem = f'yumebox-{revision}'
    public = f'YumeBox-{target}'
    if target == 'macos':
        for arch in ('amd64', 'arm64'):
            folder = Path(f'darwin-{arch}')
            for ext in ('dmg', 'pkg', 'zip'):
                source = f'{stem}-macos-{arch}' if ext == 'zip' else f'{stem}-{arch}'
                yield folder / f'{source}.{ext}', f'{public}-{arch}-{tag}.{ext}'
        return
    system, arch = target.split('-')
    if system == 'windows':
        yield Path(target) / f'yumebox-setup-{base}-{arch}.exe', f'YumeBox-win-{arch}-{tag}.exe'
        yield Path(f'{stem}-{target}-portable.zip'), f'YumeBox-win-{arch}-{tag}.zip'
        return
    rpm = {'amd64': 'x86_64', 'arm64': 'aarch64'}[arch]
    linux = f'{public}-{tag}'
    yield Path(target) / f'yumebox_{revision}_{arch}.deb', f'{linux}.deb'
    yield Path(target) / f'{stem}-1.{rpm}.rpm', f'{linux}.rpm'
    for ext in ('tar.gz', 'AppImage'):
        yield Path(target) / f'{stem}-{target}.{ext}', f'{linux}.{ext}'


def groups(version):
    result = {'Android': [apk_name(version)]}
    for target in DESKTOP:
        platform = {'windows': 'Windows', 'linux': 'Linux', 'macos': 'macOS'}[target.split('-')[0]]
        result.setdefault(platform, []).extend(name for _, name in desktop_files(target, version))
    return result


def release_groups(version):
    channel = version.get('channel', 'stable')
    if channel not in ('stable', 'prerelease'):
        raise ValueError('Only tagged releases have a public inventory')
    packages = groups(version)
    packages['Web'] = [web_name(version)]
    for row in targets(full=channel == 'stable'):
        packages.setdefault('OpenWrt ' + row['series'], []).append(bundle(row, version))
    if channel == 'stable' and os.environ.get('OPENWRT_FEED') == 'true':
        packages['OpenWrt feed'] = list(feed_files(version))
    return packages


def release_files(version):
    return [name for names in release_groups(version).values() for name in names]


def digest(path):
    with path.open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()


def check_files(directory, names):
    actual = {p.name for p in directory.iterdir()}
    expected = set(names)
    if len(expected) != len(names):
        raise ValueError('Duplicate release filename')
    if actual != expected:
        raise ValueError(f'Missing: {expected - actual}; unexpected: {actual - expected}')
    for name in names:
        path = directory / name
        if path.is_symlink() or not path.is_file() or not path.stat().st_size:
            raise ValueError(f'Invalid package: {path}')


def checksums(directory, names, output):
    lines = [f'{digest(directory / name)}  {name}\n' for name in names]
    output.write_text(''.join(lines), encoding='ascii', newline='\n')


def verify_apk(path, version, build):
    info = json.loads(path.with_suffix('.apk.json').read_text(encoding='utf8'))
    expected = dict(versionName=version['name'], versionCode=version['code'], variant=build,
                    signed=True, kernelChannel='alpha', sha256=digest(path))
    for key, value in expected.items():
        if info.get(key) != value:
            raise ValueError(f'{path}: invalid {key}')
    with zipfile.ZipFile(path) as apk:
        names = set(apk.namelist())
        if 'lib/arm64-v8a/libmihomo.so' not in names or 'lib/arm64-v8a/libpreview.so' not in names:
            raise ValueError(f'{path}: missing arm64-v8a bootstrap')
        # The editor and APK loader also ship XZ files; only inspect database assets.
        if names & {'assets/country.mmdb.xz', 'assets/BundleMRS.7z'}:
            raise ValueError(f'{path}: obsolete Geo payload')
        for asset, source in GEO.items():
            if apk.namelist().count(asset) != 1:
                raise ValueError(f'{path}: missing or duplicate {asset}')
            with apk.open(asset) as raw, lzma.open(raw) as data:
                if hashlib.file_digest(data, 'sha256').hexdigest() != ASSETS[source]:
                    raise ValueError(f'{path}: invalid Geo database {asset}')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('target', choices=[*DESKTOP, 'android', 'web', 'release'])
    parser.add_argument('--channel', choices=['pr', 'nightly', 'prerelease', 'stable'])
    args = parser.parse_args()
    version = json.loads(os.environ['YUME_VERSION'])
    publish = Path('publish')
    if args.target == 'release':
        names = release_files(version)
        check_files(publish, names)
        checksums(publish, names, publish / 'SHA256SUMS')
        return
    publish.mkdir()
    if args.target == 'web':
        package_web(Path('webpage/dist/web'), publish / web_name(version))
        return
    if args.target == 'android':
        if not args.channel:
            parser.error('Android requires --channel')
        build = 'debug' if args.channel == 'pr' else 'release'
        name = apk_name(version)
        apk = Path('android/output_apk') / build / name
        verify_apk(apk, version, build)
        os.link(apk, publish / name)
        return
    for relative, name in desktop_files(args.target, version):
        src = Path('desktop/dist') / relative
        if not src.is_file() or not src.stat().st_size:
            raise ValueError(f'Missing package: {src}')
        os.link(src, publish / name)


if __name__ == '__main__':
    main()
