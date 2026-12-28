"""The same allowlist drives staging, Telegram and GitHub releases."""
import argparse
from datetime import datetime, timezone
import hashlib
import json
import lzma
import os
import sys
from pathlib import Path
from urllib.parse import quote
import zipfile

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from ci.openwrt_targets import bundle, feed_files, targets
from geo import ASSETS
from release.ci_release_notes import changelog_notes, commit_notes
from release.desktop_updates import DESKTOP_MANIFEST, desktop_manifest, update_archives
from version import artifact_name


DESKTOP = ('windows-amd64', 'windows-arm64', 'linux-amd64', 'linux-arm64', 'macos')
DESKTOP_PLATFORMS = {'windows': 'Windows', 'linux': 'Linux', 'macos': 'macOS'}
GEO = {'assets/geoip.metadb.xz': 'geoip.metadb', 'assets/geosite.dat.xz': 'geosite.dat',
       'assets/ASN.mmdb.xz': 'GeoLite2-ASN.mmdb'}
SIGNATURE_FILES = ['SHA256SUMS', 'SHA256SUMS.asc', 'yumebox-archive-key.asc']
DOWNLOAD_MANIFEST = 'download-manifest.json'
NIGHTLY_TAG = 'pre-release'


def apk_name(version):
    return artifact_name('android', version, 'apk', arch='arm64')


def web_name(version):
    return artifact_name('web', version, 'zip')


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


def _desktop_sources(target, version):
    """Keep the numeric package revision in MyGo paths, not in download names."""
    base = version['base']
    revision = f"{base}.{version['code']}"
    stem = f'yumebox-{revision}'
    if target == 'macos':
        for arch in ('amd64', 'arm64'):
            folder = Path(f'darwin-{arch}')
            for ext in ('dmg', 'pkg', 'zip'):
                source = f'{stem}-macos-{arch}' if ext == 'zip' else f'{stem}-{arch}'
                yield folder / f'{source}.{ext}', arch, ext
        return
    system, arch = target.split('-')
    if system == 'windows':
        yield Path(target) / f'yumebox-setup-{base}-{arch}.exe', arch, 'exe'
        yield Path(f'{stem}-{target}-portable.zip'), arch, 'zip'
        return
    rpm = {'amd64': 'x86_64', 'arm64': 'aarch64'}[arch]
    yield Path(target) / f'yumebox_{revision}_{arch}.deb', arch, 'deb'
    yield Path(target) / f'{stem}-1.{rpm}.rpm', arch, 'rpm'
    for ext in ('tar.gz', 'AppImage'):
        yield Path(target) / f'{stem}-{target}.{ext}', arch, ext


def _desktop_packages(target, version):
    platform = target.split('-')[0]
    for source, arch, ext in _desktop_sources(target, version):
        yield source, artifact_name(platform, version, ext, arch=arch), arch, ext


def desktop_files(target, version):
    for source, name, _, _ in _desktop_packages(target, version):
        yield source, name


def telegram_files(version, scope):
    if scope not in ('all', 'android', 'desktop'):
        raise ValueError(f'Invalid Telegram scope: {scope}')
    selected = [apk_name(version)] if scope != 'desktop' else []
    if scope != 'android':
        selected.extend(
            next(name for _, name, arch, fmt in _desktop_packages(target, version)
                 if (arch, fmt) == (architecture, extension))
            for target, architecture, extension in (
                ('windows-amd64', 'amd64', 'exe'),
                ('linux-amd64', 'amd64', 'AppImage'),
                ('macos', 'arm64', 'dmg'),
            )
        )
    return selected


def release_tag(version):
    channel = version.get('channel', 'stable')
    if channel == 'nightly':
        return NIGHTLY_TAG
    if channel != 'stable':
        raise ValueError('Only stable and Nightly builds have release tags')
    return 'v' + version['name']


def download_targets(version, scope='all', *, openwrt_full=True):
    """Describe only the installable downloads supplied by each package producer."""
    channel = version.get('channel', 'stable')
    if channel not in ('stable', 'nightly'):
        raise ValueError('Only release builds have a public inventory')
    if scope != 'all' and (channel != 'nightly' or scope not in ('android', 'desktop', 'desktop-only', 'pages')):
        raise ValueError(f'Invalid {channel} scope: {scope}')
    downloads = {}
    if scope in ('all', 'android'):
        downloads[apk_name(version)] = dict(platform='android', arch='arm64', format='apk')
    if scope in ('all', 'desktop', 'desktop-only'):
        for target in DESKTOP:
            platform = target.split('-')[0]
            for _, name, arch, fmt in _desktop_packages(target, version):
                downloads[name] = dict(platform=platform, arch=arch, format=fmt)
    if scope in ('all', 'desktop', 'pages'):
        downloads[web_name(version)] = dict(platform='web', arch='', format='zip')
        for row in targets(full=openwrt_full or channel == 'stable'):
            downloads[bundle(row, version)] = dict(
                platform='openwrt', arch=row['arch'], format='tar.gz', firmware=row['series'])
    return downloads


def download_manifest(repo, tag, targets, sizes):
    base = f'https://github.com/{repo}/releases/download/{quote(tag, safe="")}'
    packages = {}
    for name in sorted(targets):
        target = targets[name]
        size = sizes[name]
        if size <= 0:
            raise ValueError(f'Empty package for {tag}: {name}')
        record = dict(name=name, href=f'{base}/{quote(name, safe="")}', size=size,
                      arch=target['arch'], format=target['format'])
        if 'firmware' in target:
            record['firmware'] = target['firmware']
        packages.setdefault(target['platform'], []).append(record)
    return dict(tag=tag, packages=packages, checksums=True)


def download_catalog(repo, tag, targets, sizes, hashes):
    """Extend the public inventory with verified downloads and release attachments."""
    catalog = download_manifest(repo, tag, targets, sizes)
    for packages in catalog['packages'].values():
        for package in packages:
            package['sha256'] = hashes[package['name']]
    base = f'https://github.com/{repo}/releases/download/{quote(tag, safe="")}'
    feed_base = f'https://github.com/YumeYucca/OpenWrt/releases/download/feed-{tag}'
    dedicated = repo == 'YumeYucca/YumeBox' and tag != NIGHTLY_TAG and 'feed.json' in hashes
    metadata = {*SIGNATURE_FILES, DOWNLOAD_MANIFEST, 'latest.json', DESKTOP_MANIFEST}
    metadata.update(name for name in hashes if name.startswith(('YumeBox-windows-', 'YumeBox-macos-')))
    catalog['assets'] = {
        name: dict(href=f'{feed_base if dedicated and name not in metadata else base}/{quote(name, safe="")}',
                   size=sizes[name], sha256=hashes[name])
        for name in sorted(hashes.keys() - targets.keys())
    }
    return catalog


def release_groups(version, scope='all', *, openwrt_full=True):
    platforms = {'android': 'Android', **DESKTOP_PLATFORMS, 'web': 'Web'}
    packages = {}
    for name, target in download_targets(version, scope, openwrt_full=openwrt_full).items():
        if target['platform'] == 'openwrt':
            platform = 'OpenWrt ' + target['firmware']
        else:
            platform = platforms[target['platform']]
        packages.setdefault(platform, []).append(name)
    if 'Android' in packages:
        packages['Android updates'] = ['latest.json']
    if 'Windows' in packages:
        packages['Desktop updates'] = [DESKTOP_MANIFEST]
        if version.get('updatePublicKey'):
            packages['Desktop updates'].extend(update_archives(version))
    if version.get('channel', 'stable') == 'stable':
        packages['Download manifest'] = [DOWNLOAD_MANIFEST]
        if os.environ.get('OPENWRT_FEED') == 'true':
            packages['OpenWrt feed'] = list(feed_files(version))
    return packages


def _write_manifest(path, manifest):
    with path.open('x', encoding='utf8', newline='\n') as stream:
        print(json.dumps(manifest, ensure_ascii=False, indent=2), file=stream)


def release_files(version, scope='all', *, openwrt_full=True):
    return [name for names in release_groups(version, scope, openwrt_full=openwrt_full).values() for name in names]


def verification_files(version):
    return ['SHA256SUMS'] if version.get('channel') == 'nightly' else SIGNATURE_FILES


def android_manifest(directory, version, scope, repo, commit, notes):
    if 'latest.json' not in release_files(version, scope):
        raise ValueError('No Android update in this release')
    tag = release_tag(version)
    url = f'https://github.com/{repo}/releases'
    name = apk_name(version)
    apk = directory / name
    return {
        'schemaVersion': 1, 'channel': version['channel'], 'versionName': version['name'],
        'versionCode': version['code'], 'commitSha': commit, 'notes': notes,
        'publishedAt': datetime.now(timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ'),
        'releaseUrl': f'{url}/tag/{tag}',
        'packages': [{
            # Omitting the retired Geo flag keeps the v1.0.0 updater compatible.
            'id': 'android-arm64-v8a', 'abi': 'arm64-v8a', 'fileName': name,
            'downloadUrl': f'{url}/download/{tag}/{name}',
            'size': apk.stat().st_size, 'sha256': digest(apk),
        }],
    }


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
    parser.add_argument('--channel', choices=['pr', 'nightly', 'stable'])
    args = parser.parse_args()
    version = json.loads(os.environ['YUME_VERSION'])
    publish = Path('publish')
    if args.target == 'release':
        scope = os.environ.get('BUILD_SCOPE', 'all')
        names = release_files(version, scope, openwrt_full=os.getenv('OPENWRT_FULL', 'true') == 'true')
        if 'latest.json' in names or DESKTOP_MANIFEST in names:
            commit, repo = os.environ['GITHUB_SHA'], os.environ['GITHUB_REPOSITORY']
            notes = changelog_notes(Path('CHANGELOG.md')) if version['channel'] == 'stable' else ''
            notes = notes or commit_notes(commit)
            if 'latest.json' in names:
                _write_manifest(publish / 'latest.json', android_manifest(publish, version, scope, repo, commit, notes))
            if DESKTOP_MANIFEST in names:
                manifest = desktop_manifest(publish, version, repo, release_tag(version), commit, notes)
                _write_manifest(publish / DESKTOP_MANIFEST, manifest)
        if DOWNLOAD_MANIFEST in names:
            downloads = download_targets(version, scope)
            sizes = {name: (publish / name).stat().st_size for name in downloads}
            manifest = download_manifest(os.environ['GITHUB_REPOSITORY'], release_tag(version), downloads, sizes)
            _write_manifest(publish / DOWNLOAD_MANIFEST, manifest)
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
