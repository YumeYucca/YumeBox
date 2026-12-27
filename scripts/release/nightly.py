"""Roll one serialized build into the nightly pre-release. Never mutate a stable release."""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
from time import time

from assets import NIGHTLY_TAG, check_files, digest, download_catalog, download_targets, release_files
from ci.openwrt_targets import common_target
from plan import NIGHTLY_NOTES
from version import resolve


MARKER = '<!-- yumebox-nightly '
POINTERS = ('SHA256SUMS', 'latest.json')
METADATA = {name + suffix for name in POINTERS for suffix in ('', '.previous', '.next')}
OPENWRT_EXTRA = 'openwrt_extra'
PLATFORMS = ('android', 'desktop', 'pages', OPENWRT_EXTRA)
# Match older published assets while their platform groups roll forward.
VERSION = r'-v\d+\.\d+\.\d+-(?:g|n\.)[0-9a-f]{8}'
CATALOG_GRACE_SECONDS = 2 * 60 * 60


def api(path, method='GET', **fields):
    args = ['gh', 'api', '--method', method, 'repos/{owner}/{repo}/' + path]
    if fields:
        args += ['--input', '-']
    data = subprocess.check_output(args, input=json.dumps(fields).encode() if fields else None)
    return json.loads(data) if data else None


def find_release():
    # gh release view also finds an unpublished draft left by an interrupted first upload.
    args = ['gh', 'release', 'view', NIGHTLY_TAG, '--json', 'databaseId']
    result = subprocess.run(args, capture_output=True, text=True)
    if result.returncode:
        if result.stderr.strip() != 'release not found':
            raise RuntimeError(result.stderr.strip())
        return None
    return api('releases/' + str(json.loads(result.stdout)['databaseId']))


def managed_builds(release):
    body = release['body'] or ''
    if (release['tag_name'] != NIGHTLY_TAG or not release['prerelease'] or release.get('immutable')
            or MARKER not in body or not body.rstrip().endswith(' -->')):
        raise ValueError('Refusing to modify an unmanaged or immutable release')
    builds = json.loads(body.rsplit(MARKER, 1)[1].rstrip()[:-4])
    pages = builds.get('pages')
    if pages and OPENWRT_EXTRA not in builds:
        # Earlier runs tracked all Web and OpenWrt assets in one group.
        downloads = pages.get('downloads')
        legacy = None
        extra = {}
        for name, sha in pages['files'].items():
            if not name.startswith(('YumeBox-openwrt-', 'YumeBox-wrt-')):
                continue
            if downloads is None:
                if legacy is None:
                    legacy = legacy_targets()
                target = legacy.get(asset_shape(name))
            else:
                target = downloads.get(name)
            if target and not common_target(target['firmware'], target['arch']):
                extra[name] = sha
        if extra:
            builds[OPENWRT_EXTRA] = {**pages, 'files': extra}
            pages['files'] = {name: sha for name, sha in pages['files'].items() if name not in extra}
            if downloads is not None:
                builds[OPENWRT_EXTRA]['downloads'] = {name: downloads.pop(name) for name in extra}
    return builds


def ready_for_increment():
    # Read only: the release may change while the build runs.
    release = find_release()
    if not release or release['draft']:
        return False
    builds = managed_builds(release)
    if not complete(builds):
        return False
    expected, _ = inventory(builds)
    remote = assets(release['id'])
    return all(remote.get(name, {}).get('digest') == 'sha256:' + sha for name, sha in expected.items())


def assets(release_id):
    pages = subprocess.check_output(['gh', 'api', '--paginate', '--slurp',
                                     f'repos/{{owner}}/{{repo}}/releases/{release_id}/assets?per_page=100'])
    return {asset['name']: asset for page in json.loads(pages) for asset in page}


def rename(asset, name):
    api(f"releases/assets/{asset['id']}", 'PATCH', name=name)


def delete(asset):
    api(f"releases/assets/{asset['id']}", 'DELETE')


def upload(paths):
    subprocess.run(['gh', 'release', 'upload', NIGHTLY_TAG, *paths], check=True)


def inventory(builds):
    files = {name: sha for build in builds.values() for name, sha in build['files'].items()}
    sums = ''.join(f'{sha}  {name}\n' for name, sha in sorted(files.items())).encode('ascii')
    if files:
        files['SHA256SUMS'] = hashlib.sha256(sums).hexdigest()
    return files, sums


def verify(remote, expected):
    for name, sha in expected.items():
        if remote.get(name, {}).get('digest') != 'sha256:' + sha:
            raise ValueError(f'Missing or corrupt Nightly asset: {name}')


def reconcile(remote, expected, *, allow_missing=False):
    # The release body is the commit point. Restore interrupted swaps before removing any APK.
    for name in POINTERS:
        old = name + '.previous'
        if old in remote and name in expected and remote[old]['digest'] == 'sha256:' + expected[name]:
            if name in remote:
                delete(remote.pop(name))
            rename(remote[old], name)
            remote[name] = remote.pop(old)
    if allow_missing:
        # A full build can replace lost files, but never trust a mismatched digest.
        expected = {name: sha for name, sha in expected.items() if name in remote}
    verify(remote, expected)
    for name in remote.keys() - expected.keys():
        if name in METADATA or re.fullmatch(
                r'YumeBox-(?:android|web|(?:windows|win|linux|macos|openwrt|wrt)-.+)' + VERSION + r'\..+', name):
            delete(remote[name])
    return expected


def retain_catalog_downloads(builds, before, now):
    # Keep links from the previous deployment working without retaining staged uploads.
    previous = builds.pop('retired_downloads', {}).get('expires', {})
    current = {name for build in builds.values() for name in build['files']}
    expires = {}
    for name in sorted(before.keys() - current - METADATA):
        deadline = previous.get(name, now + CATALOG_GRACE_SECONDS)
        if deadline > now:
            expires[name] = deadline
    if expires:
        builds['retired_downloads'] = {'files': {name: before[name] for name in expires}, 'expires': expires}


def grouped_files(targets):
    groups = {}
    for name, target in targets.items():
        platform = target['platform']
        if platform == 'android':
            group = 'android'
        elif platform in ('windows', 'linux', 'macos'):
            group = 'desktop'
        elif platform == 'openwrt' and not common_target(target['firmware'], target['arch']):
            group = OPENWRT_EXTRA
        else:
            group = 'pages'
        groups.setdefault(group, []).append(name)
    if 'android' in groups:
        groups['android'].append('latest.json')
    return groups


def asset_shape(name, version=''):
    if name.startswith('YumeBox-win-'):
        name = 'YumeBox-windows-' + name.removeprefix('YumeBox-win-')
    elif name.startswith('YumeBox-wrt-'):
        name = 'YumeBox-openwrt-' + name.removeprefix('YumeBox-wrt-')
    return re.sub(VERSION, version, name)


def legacy_targets():
    version = dict(resolve(), channel='nightly')
    stamp = f"-v{version['name']}."
    return {name.replace(stamp, '.'): target for name, target in download_targets(version).items()}


def complete(builds):
    # Compare formats and architectures, not counts. Each group can be from a
    # different commit, and the retained APK cannot substitute for Android.
    version = dict(resolve(), channel='nightly')

    for group, names in grouped_files(download_targets(version)).items():
        if group == OPENWRT_EXTRA and group not in builds:
            continue  # A first push can publish before the first full OpenWrt run.
        files = builds.get(group, {}).get('files', {})
        if {asset_shape(name, '-v' + version['name']) for name in files} != set(names):
            return False
    return True


def catalog_targets(builds):
    downloads = {}
    legacy = None
    for group in PLATFORMS:
        if group not in builds:
            continue
        build = builds[group]
        if 'downloads' in build:
            downloads.update(build['downloads'])
        else:
            # Records published before download metadata keep their original URLs.
            if legacy is None:
                legacy = legacy_targets()
            downloads.update((name, legacy[asset_shape(name)]) for name in build['files'] if name != 'latest.json')
    return downloads


def select(builds, version, scope, commit, hashes, *, openwrt_full):
    # A slow all-platform job may still have a new desktop build but an obsolete APK.
    selected = {}
    targets = download_targets(version, scope, openwrt_full=openwrt_full)
    for group, names in grouped_files(targets).items():
        if version['code'] <= builds.get(group, {}).get('code', 0):
            continue
        selected[group] = dict(code=version['code'], sha=commit, run=os.environ['GITHUB_RUN_ID'],
                               files={name: hashes[name] for name in names},
                               downloads={name: targets[name] for name in names if name in targets})
    return selected


def notes(builds):
    records = json.dumps(builds, separators=(',', ':'))
    return f'{NIGHTLY_NOTES}\n\n{MARKER}{records} -->'


def stage(folder, release_id, changed, expected, sums):
    packages = {name: sha for build in changed.values() for name, sha in build['files'].items()
                if name != 'latest.json'}
    upload([folder / name for name in packages])
    verify(assets(release_id), packages)
    # Stage both fixed names only after the versioned packages are downloadable.
    pointers = POINTERS if 'android' in changed else ('SHA256SUMS',)
    with tempfile.TemporaryDirectory(dir=folder) as tmp:
        (Path(tmp) / 'SHA256SUMS.next').write_bytes(sums)
        if 'android' in changed:
            (Path(tmp) / 'latest.json.next').hardlink_to(folder / 'latest.json')
        upload([Path(tmp) / (name + '.next') for name in pointers])
    staged = assets(release_id)
    verify(staged, {name + '.next': expected[name] for name in pointers})
    return {name: staged[name + '.next'] for name in pointers}


def publish(folder, version, scope, commit, repo, *, openwrt_full=True, website_catalog=None):
    if version['channel'] != 'nightly' or version['suffix'] != 'n.' + commit[:8]:
        raise ValueError('Expected a Nightly build of the checked-out commit')
    names = release_files(version, scope, openwrt_full=openwrt_full)
    check_files(folder, names + ['SHA256SUMS'])
    lines = (folder / 'SHA256SUMS').read_text(encoding='ascii').splitlines()
    hashes = {name: sha for sha, name in (line.split('  ', 1) for line in lines)}
    if hashes.keys() != set(names):
        raise ValueError('Unexpected Nightly checksum inventory')
    release = find_release()
    if not release:
        if scope != 'all':
            raise ValueError('First Nightly requires all platforms')
        release = api('releases', 'POST', tag_name=NIGHTLY_TAG, name='YumeBox Nightly', draft=True,
                      prerelease=True, target_commitish=commit, body=MARKER + '{} -->')
    builds = managed_builds(release)
    body = release['body']
    if scope != 'all' and (release['draft'] or not complete(builds)):
        raise ValueError('Nightly inventory changed; rerun with all platforms')
    release_id = release['id']
    original, old_sums = inventory(builds)
    remote = assets(release_id)
    before = reconcile(remote, original, allow_missing=scope == 'all')
    changed = select(builds, version, scope, commit, hashes, openwrt_full=openwrt_full)
    if 'android' in changed and 'android' in builds:
        previous = builds['android']
        apk = {name: sha for name, sha in previous['files'].items() if name.endswith('.apk') and name in before}
        if apk:
            builds['previous_android'] = {**previous, 'files': apk}
    builds.update(changed)
    if not complete(builds):
        raise ValueError('Incomplete Nightly inventory; a newer full build is required')
    if changed and website_catalog is not None:
        retain_catalog_downloads(builds, before, int(time()))
    expected, sums = inventory(builds)
    # On a same-commit retry the version gate keeps the original files. Restore
    # missing ones only from byte-identical inputs, never downgrade newer groups.
    missing = (original.keys() - before.keys()) & expected.keys()
    if changed:
        missing.discard('SHA256SUMS')
        if 'android' in changed:
            missing.discard('latest.json')
    if missing:
        if 'SHA256SUMS' in missing:
            (folder / 'SHA256SUMS').write_bytes(old_sums)
        if any(name not in hashes and name != 'SHA256SUMS' or digest(folder / name) != expected[name]
               for name in missing):
            raise ValueError('Missing retained Nightly asset; a newer full build is required')
        upload([folder / name for name in missing])
        verify(assets(release_id), {name: expected[name] for name in missing})
        before.update((name, expected[name]) for name in missing)
    newest = max((builds[group] for group in PLATFORMS if group in builds), key=lambda build: build['code'])
    if changed:
        try:
            staged = stage(folder, release_id, changed, expected, sums)
            for name, asset in staged.items():
                if name in before:
                    rename(remote[name], name + '.previous')
                rename(asset, name)
            verify(assets(release_id), expected)
            updated = api(f'releases/{release_id}', 'PATCH', body=notes(builds), draft=False,
                          prerelease=True, make_latest='false', target_commitish=newest['sha'])
            if (updated['draft'] or not updated['prerelease'] or updated['tag_name'] != NIGHTLY_TAG
                    or updated['body'] == body):
                raise ValueError('Nightly must be a published pre-release with the updated inventory')
        except (OSError, ValueError, subprocess.CalledProcessError):
            # A lost API response can mean the PATCH succeeded. Consult GitHub before rollback.
            current = api(f'releases/{release_id}')
            if current['body'] == body:
                reconcile(assets(release_id), before)
            raise
    if api(f'git/ref/tags/{NIGHTLY_TAG}')['object']['sha'] != newest['sha']:
        api(f'git/refs/tags/{NIGHTLY_TAG}', 'PATCH', sha=newest['sha'], force=True)
    if 'latest.json' in expected:
        url = f'https://github.com/{repo}/releases/download/{NIGHTLY_TAG}/latest.json'
        data = subprocess.check_output(['curl', '-fsSL', '--retry', '5', '--retry-all-errors', url])
        if hashlib.sha256(data).hexdigest() != expected['latest.json']:
            raise ValueError('Published Android manifest differs from the verified asset')
        with open(os.environ['GITHUB_STEP_SUMMARY'], 'a', encoding='utf8') as summary:
            print(f'Verified Android update manifest: `{url}`', file=summary)
    published = assets(release_id)
    reconcile(published, expected)
    if website_catalog is not None:
        downloads = catalog_targets(builds)
        active = {name for group in PLATFORMS if group in builds for name in builds[group]['files']}
        active.add('SHA256SUMS')
        sizes = {name: published[name]['size'] for name in active}
        digests = {name: published[name]['digest'].removeprefix('sha256:') for name in active}
        catalog = download_catalog(repo, NIGHTLY_TAG, downloads, sizes, digests)
        website_catalog.write_text(json.dumps(catalog, indent=2) + '\n', encoding='utf8')
    # Recover notifications on a failed job retry, never on a later run of the same commit.
    notify = {group for group, build in builds.items() if group in ('android', 'desktop')
              and build['run'] == os.environ['GITHUB_RUN_ID']
              and all(hashes.get(n) == sha for n, sha in build['files'].items() if n != 'latest.json')}
    return 'all' if len(notify) == 2 else next(iter(notify), '')


if __name__ == '__main__':
    catalog = os.environ.get('DOWNLOAD_CATALOG_PATH')
    scope = publish(Path('publish'), json.loads(os.environ['YUME_VERSION']), os.environ['BUILD_SCOPE'],
                    os.environ['GITHUB_SHA'], os.environ['GITHUB_REPOSITORY'],
                    openwrt_full=os.getenv('OPENWRT_FULL', 'true') == 'true',
                    website_catalog=Path(catalog) if catalog else None)
    with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf8') as output:
        print(f'notify_scope={scope}', file=output)
