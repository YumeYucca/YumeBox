"""Roll one serialized build into the nightly pre-release. Never mutate a stable release."""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
from time import sleep

from assets import NIGHTLY_TAG, check_files, digest, download_catalog, download_targets, release_files
from ci.openwrt_targets import common_target
from plan import NIGHTLY_NOTES
from release.desktop_updates import DESKTOP_MANIFEST, update_archives
from version import resolve


LEGACY_MARKER = '<!-- yumebox-nightly '
INVENTORY = 'nightly-inventory.json'
MANIFESTS = {'android': 'latest.json', 'desktop': DESKTOP_MANIFEST}
POINTERS = ('SHA256SUMS', *MANIFESTS.values())
METADATA = {name + suffix for name in POINTERS for suffix in ('', '.previous', '.next')}
OPENWRT_EXTRA = 'openwrt_extra'
PLATFORMS = ('android', 'desktop', 'pages', OPENWRT_EXTRA)
# Retained builds can use either historical suffix. Never match stable or PR files.
DATE_CODE = r'[0-9]{6}\.[0-9]{1,5}'
VERSION = rf'-(?:v\d+\.\d+\.\d+-(?:(?:g|n\.)[0-9a-f]{{8}}|{DATE_CODE})|{DATE_CODE})(?=\.)'
PACKAGE = re.compile(r'YumeBox-(?:android(?:-arm64)?|web|(?:windows|win|linux|macos|openwrt|wrt)-.+)'
                     + VERSION + r'\..+')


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


def inventory_asset(remote):
    # An interrupted rename leaves the last committed inventory under .previous.
    return remote.get(INVENTORY) or remote.get(INVENTORY + '.previous') or {}


def read_inventory(release, remote):
    asset = inventory_asset(remote)
    if asset:
        data = subprocess.check_output(['gh', 'api', '-H', 'Accept: application/octet-stream',
                                        f"repos/{{owner}}/{{repo}}/releases/assets/{asset['id']}"])
        if asset['digest'] != 'sha256:' + hashlib.sha256(data).hexdigest():
            raise ValueError('Corrupt Nightly inventory')
        return json.loads(data)
    body = release['body'] or ''
    if LEGACY_MARKER in body and body.rstrip().endswith(' -->'):
        return json.loads(body.rsplit(LEGACY_MARKER, 1)[1].rstrip()[:-4])
    if release['draft'] and body == NIGHTLY_NOTES:
        return {}
    raise ValueError('Missing Nightly inventory')


def managed_builds(release, remote=None):
    if release['tag_name'] != NIGHTLY_TAG or not release['prerelease'] or release.get('immutable'):
        raise ValueError('Refusing to modify an unmanaged or immutable release')
    builds = read_inventory(release, assets(release['id']) if remote is None else remote)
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
    remote = assets(release['id'])
    if not inventory_asset(remote) and LEGACY_MARKER not in (release['body'] or ''):
        return False
    builds = managed_builds(release, remote)
    if not complete(builds):
        return False
    expected, _ = inventory(builds)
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


def obsolete_assets(remote, expected):
    # Other attachments (including signed feed files) have separate owners.
    return {name for name in remote.keys() - expected.keys()
            if name in METADATA or PACKAGE.fullmatch(name)}


def reconcile(remote, expected, *, allow_missing=False, keep=()):
    # Restore the manifests matching the committed inventory before removing any APK.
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
    for name in obsolete_assets(remote, expected) - set(keep):
        delete(remote[name])
    return expected


def retire_legacy_groups(builds):
    # Read the original checksums before removing these groups. Their files
    # then follow the same catalog handoff as any other superseded download.
    migrate = False
    for group in ('retired_downloads', 'previous_android'):
        if group in builds:
            del builds[group]
            migrate = True
    return migrate


def queue_cleanup(builds, before):
    # Keep the old links alive through deployment, outside the new SHA256SUMS.
    pending = builds.pop('pending_cleanup', {}).get('remove', {})
    current = {name for build in builds.values() for name in build['files']}
    pending.update({name: before[name] for name in sorted(before.keys() - current - METADATA)})
    for name in current:
        pending.pop(name, None)
    if pending:
        builds['pending_cleanup'] = {'files': {}, 'remove': pending}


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
    for group, name in MANIFESTS.items():
        if group in groups:
            groups[group].append(name)
    return groups


def asset_shape(name, version=''):
    # Compare old downloads by target while keeping the original links and hashes.
    if name.startswith('YumeBox-android-v'):
        name = name.replace('YumeBox-android-', 'YumeBox-android-arm64-', 1)
    elif name.startswith('YumeBox-win-'):
        name = name.replace('YumeBox-win-', 'YumeBox-windows-', 1)
    elif name.startswith(('YumeBox-openwrt-', 'YumeBox-wrt-')):
        name = re.sub(r'^YumeBox-(?:openwrt|wrt)-(\d+\.\d+|SNAPSHOT)-(.+)-v',
                      r'YumeBox-openwrt-\2-\1-v', name)
    return re.sub(VERSION, version, name)


def legacy_targets():
    version = resolve()
    stamp = f"-v{version['name']}."
    return {name.replace(stamp, '.'): target for name, target in download_targets(version).items()}


def complete(builds, *, groups=PLATFORMS):
    # Compare formats and architectures, not counts. Each group can be from a
    # different commit, and the retained APK cannot substitute for Android.
    version = resolve()

    for group, names in grouped_files(download_targets(version)).items():
        if group not in groups:
            continue
        if group == OPENWRT_EXTRA and group not in builds:
            continue  # A first push can publish before the first full OpenWrt run.
        files = builds.get(group, {}).get('files', {})
        if any(name not in MANIFESTS.values() and not PACKAGE.fullmatch(name) for name in files):
            return False
        shapes = {asset_shape(name, '-v' + version['name']) for name in files}
        if group == 'desktop':
            # A retained group may predate desktop updates or lack a signing key.
            if DESKTOP_MANIFEST not in files:
                names.remove(DESKTOP_MANIFEST)
            elif shapes - set(names):
                names.extend(update_archives(version))
        if shapes != set(names):
            return False
    return True


def needs_full_openwrt():
    # A failed or cancelled matrix migration can leave incompatible packages
    # long after openwrt_targets.py last changed. A quick run would retain them.
    release = find_release()
    if not release or release['draft']:
        # A new rolling tag has no extended architectures to carry forward.
        return True
    remote = assets(release['id'])
    builds = managed_builds(release, remote)
    if OPENWRT_EXTRA not in builds:
        return False
    if not complete(builds, groups=(OPENWRT_EXTRA,)):
        return True
    return any(remote.get(name, {}).get('digest') != 'sha256:' + sha
               for name, sha in builds[OPENWRT_EXTRA]['files'].items())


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
            downloads.update((name, legacy[asset_shape(name)]) for name in build['files'] if name not in POINTERS)
    return downloads


def select(builds, version, scope, commit, hashes, *, openwrt_full):
    # A slow all-platform job may still have a new desktop build but an obsolete APK.
    selected = {}
    targets = download_targets(version, scope, openwrt_full=openwrt_full)
    for group, names in grouped_files(targets).items():
        if version['code'] <= builds.get(group, {}).get('code', 0):
            continue
        if group == 'desktop' and version.get('updatePublicKey'):
            names.extend(update_archives(version))
        selected[group] = dict(code=version['code'], sha=commit, run=os.environ['GITHUB_RUN_ID'],
                               files={name: hashes[name] for name in names},
                               downloads={name: targets[name] for name in names if name in targets})
    return selected


def recover_inventory(remote):
    previous = INVENTORY + '.previous'
    if previous in remote:
        if INVENTORY in remote:
            delete(remote.pop(previous))
        else:
            rename(remote[previous], INVENTORY)
            remote[INVENTORY] = remote.pop(previous)
    if INVENTORY + '.next' in remote:
        delete(remote.pop(INVENTORY + '.next'))


def save_inventory(release_id, builds, remote):
    # The last rename commits the new set. Never overwrite the only good copy.
    name = INVENTORY + '.next'
    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp) / name
        path.write_bytes(json.dumps(builds, separators=(',', ':')).encode())
        sha = digest(path)
        upload([path])
    staged = assets(release_id)
    verify(staged, {name: sha})
    if inventory_asset(staged).get('digest') != inventory_asset(remote).get('digest'):
        raise ValueError('Nightly inventory changed during upload')
    if INVENTORY in staged:
        rename(staged[INVENTORY], INVENTORY + '.previous')
    rename(staged[name], INVENTORY)
    committed = assets(release_id)
    verify(committed, {INVENTORY: sha})
    recover_inventory(committed)


def release_target(builds):
    # A slower build can supply one platform while another already has a newer commit.
    return max((builds[group] for group in PLATFORMS if group in builds),
               key=lambda build: build['code'])['sha']


def workflows_current(commit):
    # GitHub checks workflow changes on both the release target and the tag.
    # Compare tree IDs, not branch tips: unrelated pushes must not block a release.
    def tree(path):
        for entry in api(path):
            if entry['name'] == 'workflows' and entry['type'] == 'dir' and entry['sha']:
                return entry['sha']
        raise ValueError('Cannot verify the .github/workflows tree for Nightly')

    return tree(f'contents/.github?ref={commit}') == tree('contents/.github')


def skip_publication(target):
    message = (f'Nightly publication skipped: .github/workflows at {target} differs from the '
               'default branch. Run Nightly on the latest revision instead of retrying the old run.')
    print('::warning::' + message)
    if summary := os.getenv('GITHUB_STEP_SUMMARY'):
        with open(summary, 'a', encoding='utf8') as output:
            print(message, file=output)


def stage(folder, release_id, changed, expected, sums):
    packages = {name: sha for build in changed.values() for name, sha in build['files'].items()
                if name not in POINTERS}
    if packages:
        upload([folder / name for name in packages])
        verify(assets(release_id), packages)
    # Switch only the manifests whose packages have just been verified.
    pointers = ['SHA256SUMS', *(name for group, name in MANIFESTS.items() if group in changed)]
    with tempfile.TemporaryDirectory(dir=folder) as tmp:
        (Path(tmp) / 'SHA256SUMS.next').write_bytes(sums)
        for name in pointers[1:]:
            (Path(tmp) / (name + '.next')).hardlink_to(folder / name)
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
    if not release and scope != 'all':
        raise ValueError('First Nightly requires all platforms')
    remote = assets(release['id']) if release else {}
    builds = managed_builds(release, remote) if release else {}
    if scope != 'all' and (release['draft'] or not complete(builds)):
        raise ValueError('Nightly inventory changed; rerun with all platforms')
    changed = select(builds, version, scope, commit, hashes, openwrt_full=openwrt_full)
    target = release_target({**builds, **changed})
    # Check before creating a draft or reconciling assets (which can rename/delete files).
    if not workflows_current(target):
        skip_publication(target)
        return None
    if not release:
        release = api('releases', 'POST', tag_name=NIGHTLY_TAG, name='YumeBox Nightly', draft=True,
                      prerelease=True, target_commitish=commit, body=NIGHTLY_NOTES)
        builds = managed_builds(release, remote)
    release_id = release['id']
    original, old_sums = inventory(builds)
    recover_inventory(remote)
    keep = builds.get('pending_cleanup', {}).get('remove', {})
    before = reconcile(remote, original, allow_missing=scope == 'all', keep=keep)
    migrate = retire_legacy_groups(builds)
    builds.update(changed)
    if not complete(builds):
        raise ValueError('Incomplete Nightly inventory; a newer full build is required')
    if website_catalog is not None:
        queue_cleanup(builds, before)
    else:
        migrate = migrate or bool(keep)
        builds.pop('pending_cleanup', None)
    expected, _ = inventory(builds)
    # On a same-commit retry the version gate keeps the original files. Restore
    # missing ones only from byte-identical inputs, never downgrade newer groups.
    missing = (original.keys() - before.keys()) & expected.keys()
    if changed or migrate:
        missing.discard('SHA256SUMS')
        missing.difference_update(name for group, name in MANIFESTS.items() if group in changed)
    if missing:
        if 'SHA256SUMS' in missing:
            (folder / 'SHA256SUMS').write_bytes(old_sums)
        if any(name not in hashes and name != 'SHA256SUMS' or digest(folder / name) != expected[name]
               for name in missing):
            raise ValueError('Missing retained Nightly asset; a newer full build is required')
        upload([folder / name for name in missing])
        verify(assets(release_id), {name: expected[name] for name in missing})
        before.update((name, expected[name]) for name in missing)
    if not finish_release(folder, release, builds, changed, before, remote, repo, website_catalog, migrate):
        skip_publication(target)
        return None
    # Recover notifications on a failed job retry, never on a later run of the same commit.
    notify = {group for group, build in builds.items() if group in ('android', 'desktop')
              and build['run'] == os.environ['GITHUB_RUN_ID']
              and all(hashes.get(n) == sha for n, sha in build['files'].items() if n not in POINTERS)}
    return 'all' if len(notify) == 2 else next(iter(notify), '')


def finish_release(folder, release, builds, changed, before, remote, repo, website_catalog, migrate, *, refresh=False):
    release_id, body = release['id'], release['body']
    expected, sums = inventory(builds)
    keep = builds.get('pending_cleanup', {}).get('remove', {})
    if refresh:
        keep = remote.keys() - METADATA
    target = release_target(builds)
    write_inventory = bool(changed) or migrate or INVENTORY not in remote
    if write_inventory or release['draft'] or body != NIGHTLY_NOTES or release.get('target_commitish') != target:
        try:
            staged = stage(folder, release_id, changed, expected, sums) if changed or migrate else {}
            # Large uploads can take minutes. Recheck before switching the live manifests.
            if not refresh and not workflows_current(target):
                current = assets(release_id)
                if (api(f'releases/{release_id}')['body'] != body
                        or inventory_asset(current).get('digest') != inventory_asset(remote).get('digest')):
                    raise ValueError('Nightly changed during upload')
                reconcile(current, before, keep=keep)
                return False
            for name, asset in staged.items():
                if name in before:
                    rename(remote[name], name + '.previous')
                rename(asset, name)
            verify(assets(release_id), expected)
            if write_inventory:
                save_inventory(release_id, builds, remote)
            updated = api(f'releases/{release_id}', 'PATCH', body=NIGHTLY_NOTES, draft=False,
                          prerelease=True, make_latest='false', target_commitish=target)
            if (updated['draft'] or not updated['prerelease'] or updated['tag_name'] != NIGHTLY_TAG
                    or updated['body'] != NIGHTLY_NOTES):
                raise ValueError('Nightly must be a published pre-release with the updated inventory')
        except (OSError, ValueError, subprocess.CalledProcessError):
            # A lost rename response can mean the new inventory is already live.
            current = assets(release_id)
            recover_inventory(current)
            if (inventory_asset(current).get('digest') == inventory_asset(remote).get('digest')
                    and api(f'releases/{release_id}')['body'] == body):
                reconcile(current, before, keep=keep)
            raise
    if not refresh and api(f'git/ref/tags/{NIGHTLY_TAG}')['object']['sha'] != target:
        api(f'git/refs/tags/{NIGHTLY_TAG}', 'PATCH', sha=target, force=True)
    for group, name in MANIFESTS.items():
        if name not in expected:
            continue
        url = f'https://github.com/{repo}/releases/download/{NIGHTLY_TAG}/{name}'
        data = subprocess.check_output(['curl', '-fsSL', '--retry', '5', '--retry-all-errors', url])
        if hashlib.sha256(data).hexdigest() != expected[name]:
            raise ValueError(f'Published {group} manifest differs from the verified asset')
        with open(os.environ['GITHUB_STEP_SUMMARY'], 'a', encoding='utf8') as summary:
            print(f'Verified {group} update manifest: `{url}`', file=summary)
    published = assets(release_id)
    reconcile(published, expected, keep=keep)
    if website_catalog is not None:
        catalog = public_catalog(repo, builds, published)
        website_catalog.write_text(json.dumps(catalog, indent=2) + '\n', encoding='utf8')
    return True


def public_catalog(repo, builds, published):
    downloads = catalog_targets(builds)
    active = {name for group in PLATFORMS if group in builds for name in builds[group]['files']}
    active.add('SHA256SUMS')
    sizes = {name: published[name]['size'] for name in active}
    digests = {name: published[name]['digest'].removeprefix('sha256:') for name in active}
    return download_catalog(repo, NIGHTLY_TAG, downloads, sizes, digests)


def refresh_catalog(repo, path):
    """Migrate the old grace-period inventory without building or moving the tag."""
    release = find_release()
    remote = assets(release['id'])
    builds = managed_builds(release, remote)
    if release['draft'] or not complete(builds):
        raise ValueError('Expected a complete published Nightly')
    recover_inventory(remote)
    before, _ = inventory(builds)
    reconcile(remote, before, keep=remote.keys() - METADATA)
    migrate = retire_legacy_groups(builds)
    queue_cleanup(builds, before)
    with tempfile.TemporaryDirectory() as folder:
        finish_release(Path(folder), release, builds, {}, before, remote, repo, path, migrate, refresh=True)


def wait_for_catalog(catalog):
    url = 'https://update.yumebox.yumeyuka.moe/api/downloads?channel=nightly'
    for attempt in range(40):
        if attempt:
            sleep(10)
        try:
            if json.loads(subprocess.check_output(['curl', '-fsSL', '--max-time', '12', url])) == catalog:
                return
        except (subprocess.CalledProcessError, ValueError):
            continue
    raise ValueError('Public Nightly catalog has not switched. Keeping previous downloads')


def cleanup(repo, catalog):
    release = find_release()
    release_id = release['id']
    original = assets(release_id)
    builds = managed_builds(release, original)
    pending = builds.pop('pending_cleanup', {}).get('remove', {})
    if release['draft'] or not complete(builds):
        raise ValueError('Expected a complete published Nightly')
    expected, _ = inventory(builds)
    if expected.keys() & pending.keys() or not all(PACKAGE.fullmatch(k) for k in pending):
        raise ValueError('Refusing to remove protected Nightly assets')
    # Include orphaned uploads from interrupted runs, even without a cleanup queue.
    obsolete = obsolete_assets(original, expected)
    if not pending and not obsolete and INVENTORY in original and release['body'] == NIGHTLY_NOTES:
        verify(original, expected)
        recover_inventory(original)
        return
    wait_for_catalog(catalog)

    def unchanged(snapshot):
        current = find_release()
        return (current and current['id'] == release_id and current['body'] == release['body']
                and inventory_asset(snapshot).get('digest') == inventory_asset(original).get('digest'))

    remote = assets(release_id)
    verify(remote, expected)
    verify(remote, {k: v for k, v in pending.items() if k in remote})
    if not unchanged(remote) or public_catalog(repo, builds, remote) != catalog:
        raise ValueError('Nightly changed during cleanup')
    for name in sorted(obsolete & remote.keys()):
        delete(remote[name])
    remaining = assets(release_id)
    verify(remaining, expected)
    if obsolete_assets(remaining, expected) or not unchanged(remaining):
        raise ValueError('Nightly cleanup incomplete or release changed')
    recover_inventory(remaining)
    if pending or INVENTORY not in remaining:
        save_inventory(release_id, builds, remaining)
    if release['body'] != NIGHTLY_NOTES:
        api(f'releases/{release_id}', 'PATCH', body=NIGHTLY_NOTES)
    print(f"Removed {len(obsolete)} superseded Nightly downloads")


if __name__ == '__main__':
    if sys.argv[1:] == ['--needs-full-openwrt']:
        print('true' if needs_full_openwrt() else 'false')
        sys.exit(0)
    catalog = os.environ.get('DOWNLOAD_CATALOG_PATH')
    if sys.argv[1:] == ['--refresh-catalog']:
        refresh_catalog(os.environ['GITHUB_REPOSITORY'], Path(catalog))
        sys.exit(0)
    if sys.argv[1:] == ['--cleanup']:
        cleanup(os.environ['GITHUB_REPOSITORY'], json.loads(Path(catalog).read_text(encoding='utf8')))
        sys.exit(0)
    scope = publish(Path('publish'), json.loads(os.environ['YUME_VERSION']), os.environ['BUILD_SCOPE'],
                    os.environ['GITHUB_SHA'], os.environ['GITHUB_REPOSITORY'],
                    openwrt_full=os.getenv('OPENWRT_FULL', 'true') == 'true',
                    website_catalog=Path(catalog) if catalog else None)
    with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf8') as output:
        print(f'published={"true" if scope is not None else "false"}', file=output)
        print(f'notify_scope={scope or ""}', file=output)
