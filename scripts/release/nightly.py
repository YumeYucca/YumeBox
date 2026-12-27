"""Roll one serialized build into the nightly pre-release. Never mutate a stable release."""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile

from assets import NIGHTLY_TAG, check_files, release_files, release_groups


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


def get_release(commit):
    # gh release view also finds an unpublished draft left by an interrupted first upload.
    args = ['gh', 'release', 'view', NIGHTLY_TAG, '--json', 'databaseId']
    result = subprocess.run(args, capture_output=True, text=True)
    if result.returncode:
        if result.stderr.strip() != 'release not found':
            raise RuntimeError(result.stderr.strip())
        return api('releases', 'POST', tag_name=NIGHTLY_TAG, name='YumeBox Nightly', draft=True,
                   prerelease=True, target_commitish=commit, body=MARKER + '{} -->')
    return api('releases/' + str(json.loads(result.stdout)['databaseId']))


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


def reconcile(remote, expected):
    # The release body is the commit point. Restore interrupted swaps before removing any APK.
    for name in POINTERS:
        old = name + '.previous'
        if old in remote and name in expected and remote[old]['digest'] == 'sha256:' + expected[name]:
            if name in remote:
                delete(remote.pop(name))
            rename(remote[old], name)
            remote[name] = remote.pop(old)
    verify(remote, expected)
    for name in remote.keys() - expected.keys():
        if name in METADATA or re.fullmatch(
                r'YumeBox-(?:android|win-.+|linux-.+|macos-.+|web|wrt-.+)' + VERSION + r'\..+', name):
            delete(remote[name])


def select(builds, version, scope, commit, hashes):
    # A slow all-platform job may still have a new desktop build but an obsolete APK.
    selected = {}
    for platform, names in release_groups(version, scope).items():
        if platform in ('Android', 'Android updates'):
            group = 'android'
        elif platform in ('Windows', 'Linux', 'macOS'):
            group = 'desktop'
        else:
            group = 'pages'
        if version['code'] <= builds.get(group, {}).get('code', 0):
            continue
        if group not in selected:
            selected[group] = dict(code=version['code'], sha=commit, run=os.environ['GITHUB_RUN_ID'], files={})
        build = selected[group]
        build['files'].update((name, hashes[name]) for name in names)
    return selected


def notes(repo, builds):
    url = f'https://github.com/{repo}'
    lines = ['Rolling pre-release. Each platform keeps its last successful build.', '',
             '| Platform | Build | Downloads |', '| --- | --- | --- |']
    for group, label in PLATFORMS.items():
        if group not in builds:
            continue
        build = builds[group]
        sha = build['sha']
        links = []
        for name in build['files']:
            short = re.sub(VERSION, '', name.removeprefix('YumeBox-'))
            links.append(f'[{short}]({url}/releases/download/{NIGHTLY_TAG}/{name})')
        lines.append(f"| {label} | [{build['code']} · {sha[:8]}]({url}/commit/{sha}) | {' · '.join(links)} |")
    lines += ['', f'[SHA256SUMS]({url}/releases/download/{NIGHTLY_TAG}/SHA256SUMS)', '',
              MARKER + json.dumps(builds, separators=(',', ':')) + ' -->']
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
    release = get_release(commit)
    body = release['body'] or ''
    if (release['tag_name'] != NIGHTLY_TAG or not release['prerelease'] or release.get('immutable')
            or MARKER not in body or not body.rstrip().endswith(' -->')):
        raise ValueError('Refusing to modify an unmanaged or immutable release')
    builds = json.loads(body.rsplit(MARKER, 1)[1].rstrip()[:-4])
    release_id = release['id']
    before, _ = inventory(builds)
    remote = assets(release_id)
    reconcile(remote, before)
    changed = select(builds, version, scope, commit, hashes)
    if 'android' in changed and 'android' in builds:
        previous = builds['android']
        apk = {name: sha for name, sha in previous['files'].items() if name.endswith('.apk')}
        builds['previous_android'] = {**previous, 'files': apk}
    builds.update(changed)
    expected, sums = inventory(builds)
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
