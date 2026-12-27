"""Roll one serialized build into the nightly pre-release. Never mutate a stable release."""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile

from assets import NIGHTLY_TAG, check_files, digest, release_files, release_groups
from version import resolve


MARKER = '<!-- yumebox-nightly '
POINTERS = ('SHA256SUMS', 'latest.json')
METADATA = {name + suffix for name in POINTERS for suffix in ('', '.previous', '.next')}
PLATFORMS = {
    'android': 'Android', 'desktop': 'Desktop', 'pages': 'Web / OpenWrt',
    'previous_android': 'Previous Android',
}
VERSION = r'-v\d+\.\d+\.\d+-n\.[0-9a-f]{8}'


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
    return json.loads(body.rsplit(MARKER, 1)[1].rstrip()[:-4])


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
                r'YumeBox-(?:android|win-.+|linux-.+|macos-.+|web|wrt-.+)' + VERSION + r'\..+', name):
            delete(remote[name])
    return expected


def grouped_files(version, scope):
    groups = {}
    for platform, names in release_groups(version, scope).items():
        if platform in ('Android', 'Android updates'):
            group = 'android'
        elif platform in ('Windows', 'Linux', 'macOS'):
            group = 'desktop'
        else:
            group = 'pages'
        groups.setdefault(group, []).extend(names)
    return groups


def complete(builds):
    # Compare formats and architectures, not counts. Each group can be from a
    # different commit, and the retained APK cannot substitute for Android.
    version = dict(resolve(), channel='nightly')
    for group, names in grouped_files(version, 'all').items():
        files = builds.get(group, {}).get('files', {})
        if {re.sub(VERSION, '-v' + version['name'], name) for name in files} != set(names):
            return False
    return True


def select(builds, version, scope, commit, hashes):
    # A slow all-platform job may still have a new desktop build but an obsolete APK.
    selected = {}
    for group, names in grouped_files(version, scope).items():
        if version['code'] <= builds.get(group, {}).get('code', 0):
            continue
        selected[group] = dict(code=version['code'], sha=commit, run=os.environ['GITHUB_RUN_ID'],
                               files={name: hashes[name] for name in names})
    return selected


def notes(repo, builds):
    url = f'https://github.com/{repo}'
    base = f'{url}/releases/download/{NIGHTLY_TAG}'
    # Resolve each link from its own successful build, not the newest commit.
    files = {re.sub(VERSION, '', name.removeprefix('YumeBox-')): name
             for group, build in builds.items() if group != 'previous_android' for name in build['files']}

    def link(key, label):
        return f'[{label}]({base}/{files[key]})'

    def desktop(system, extension):
        options = [('arm64', 'Apple silicon'), ('amd64', 'Intel')] if system == 'macos' else [
            ('amd64', 'x64'), ('arm64', 'ARM64')]
        return ' · '.join(link(f'{system}-{arch}.{extension}', label) for arch, label in options)

    lines = [f'For testing only. [Latest stable release]({url}/releases/latest) · [SHA256SUMS]({base}/SHA256SUMS)',
             '', '| Platform | Download |', '| --- | --- |']
    if 'android' in builds:
        lines.append(f"| **Android** | {link('android.apk', 'ARM64 APK')} |")
    if 'desktop' in builds:
        lines += [f"| **Windows** EXE | {desktop('win', 'exe')} |",
                  f"| **macOS** DMG | {desktop('macos', 'dmg')} |",
                  f"| **Linux** AppImage | {desktop('linux', 'AppImage')} |"]
    if 'pages' in builds:
        lines.append(f"| **Web** | {link('web.zip', 'Self-hosted ZIP')} |")

    if 'desktop' in builds:
        lines += ['', '<details><summary><strong>More desktop formats</strong> · ZIP, PKG, DEB, RPM, tar.gz</summary>',
                  '', '| Package | Download |', '| --- | --- |',
                  f"| Windows portable ZIP | {desktop('win', 'zip')} |",
                  f"| macOS installer PKG | {desktop('macos', 'pkg')} |",
                  f"| macOS ZIP | {desktop('macos', 'zip')} |",
                  f"| Debian / Ubuntu DEB | {desktop('linux', 'deb')} |",
                  f"| Fedora / openSUSE RPM | {desktop('linux', 'rpm')} |",
                  f"| Linux tar.gz | {desktop('linux', 'tar.gz')} |", '', '</details>']
    if 'pages' in builds:
        routers = {}
        for key in files:
            if key.startswith('wrt-'):
                _, series, arch = key.removesuffix('.tar.gz').split('-', 2)
                routers.setdefault(arch, []).append(link(key, series))
        lines += ['', '<details><summary><strong>OpenWrt</strong> · Offline packages with LuCI</summary>', '',
                  'Match `DISTRIB_ARCH` and the firmware version in `/etc/openwrt_release`. '
                  f"[Installation guide]({url}/blob/{builds['pages']['sha']}/openwrt/README.md#离线安装)",
                  '', '| Architecture | OpenWrt version |', '| --- | --- |']
        lines.extend(f"| `{arch}` | {' · '.join(links)} |" for arch, links in routers.items())
        lines += ['', '</details>']

    lines += ['', '<details><summary><strong>Build details</strong> · Commits and update files</summary>', '',
              'Each platform keeps its last successful build.', '',
              '| Platform | Build | Commit |', '| --- | --- | --- |']
    for group, label in PLATFORMS.items():
        if group not in builds:
            continue
        build = builds[group]
        sha = build['sha']
        lines.append(f"| {label} | [{build['code']}]({url}/actions/runs/{build['run']}) | "
                     f"[`{sha[:8]}`]({url}/commit/{sha}) |")
    if 'android' in builds:
        updates = link('latest.json', 'Android update manifest')
        if 'previous_android' in builds:
            previous, = builds['previous_android']['files']
            updates += f' · [Previous APK]({base}/{previous})'
        lines += ['', updates]
    lines += ['', '</details>', '', MARKER + json.dumps(builds, separators=(',', ':')) + ' -->']
    return '\n'.join(lines)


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


def publish(folder, version, scope, commit, repo):
    if version['channel'] != 'nightly' or version['suffix'] != 'n.' + commit[:8]:
        raise ValueError('Expected a Nightly build of the checked-out commit')
    names = release_files(version, scope)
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
    changed = select(builds, version, scope, commit, hashes)
    if 'android' in changed and 'android' in builds:
        previous = builds['android']
        apk = {name: sha for name, sha in previous['files'].items() if name.endswith('.apk') and name in before}
        if apk:
            builds['previous_android'] = {**previous, 'files': apk}
    builds.update(changed)
    if not complete(builds):
        raise ValueError('Incomplete Nightly inventory; a newer full build is required')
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
    newest = max(builds.values(), key=lambda build: build['code'])
    if changed:
        try:
            staged = stage(folder, release_id, changed, expected, sums)
            for name, asset in staged.items():
                if name in before:
                    rename(remote[name], name + '.previous')
                rename(asset, name)
            verify(assets(release_id), expected)
            updated = api(f'releases/{release_id}', 'PATCH', body=notes(repo, builds), draft=False,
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
            print(f'Legacy Android 302: `/releases/nightly/latest.json` → `{url}`', file=summary)
    reconcile(assets(release_id), expected)
    # Recover notifications on a failed job retry, never on a later run of the same commit.
    notify = {group for group, build in builds.items() if group in ('android', 'desktop')
              and build['run'] == os.environ['GITHUB_RUN_ID']
              and all(hashes.get(n) == sha for n, sha in build['files'].items() if n != 'latest.json')}
    return 'all' if len(notify) == 2 else next(iter(notify), '')


if __name__ == '__main__':
    scope = publish(Path('publish'), json.loads(os.environ['YUME_VERSION']), os.environ['BUILD_SCOPE'],
                    os.environ['GITHUB_SHA'], os.environ['GITHUB_REPOSITORY'])
    with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf8') as output:
        print(f'notify_scope={scope}', file=output)
