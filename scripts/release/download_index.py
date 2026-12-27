"""Publish small, CORS-readable inventories without exposing a token to website visitors."""
import json
import re

from nightly import NIGHTLY_TAG, api, assets, find_release, managed_builds, verify


BRANCH = 'release-index'


def catalog(release, remote):
    tag = release['tag_name']
    if release['draft'] or release['prerelease'] != (tag == NIGHTLY_TAG):
        raise ValueError('Expected a published stable release or rolling Nightly')
    if tag == NIGHTLY_TAG:
        # Use the committed groups, not retained APKs or uploads from a concurrent build.
        builds = managed_builds(release)
        current = {name: sha for group in ('android', 'desktop', 'pages')
                   for name, sha in builds[group]['files'].items()}
        verify(remote, current)
        names = current
    elif re.fullmatch(r'v\d+\.\d+\.\d+', tag):
        names = remote
    else:
        raise ValueError(f'Unexpected download tag: {tag}')
    sizes = {name: remote[name]['size'] for name in sorted(names) if name.startswith('YumeBox-')}
    if not sizes or not all(sizes.values()):
        raise ValueError(f'Missing or empty packages for {tag}')
    return {'tag': tag, 'files': sizes, 'checksums': 'SHA256SUMS' in remote}


def indexes():
    latest = api('releases/latest')
    stable = catalog(latest, assets(latest['id']))
    result = {'latest.json': stable, stable['tag'] + '.json': stable}
    nightly = find_release()
    if nightly and not nightly['draft']:
        result[NIGHTLY_TAG + '.json'] = catalog(nightly, assets(nightly['id']))
    return result


def publish():
    ref = 'refs/heads/' + BRANCH
    head = next((item['object']['sha'] for item in api('git/matching-refs/heads/' + BRANCH)
                 if item['ref'] == ref), None)
    # Keep historical stable catalogs. Never force-push or overwrite a concurrent update.
    base = api('git/commits/' + head)['tree']['sha'] if head else None
    files = [{'path': name, 'mode': '100644', 'type': 'blob', 'content': json.dumps(data, indent=2) + '\n'}
             for name, data in indexes().items()]
    tree = api('git/trees', 'POST', tree=files, **({'base_tree': base} if base else {}))['sha']
    if tree == base:
        return
    commit = api('git/commits', 'POST', message='Refresh YumeBox download catalogs', tree=tree,
                 parents=[head] if head else [])
    if head:
        api('git/refs/heads/' + BRANCH, 'PATCH', sha=commit['sha'], force=False)
    else:
        api('git/refs', 'POST', ref=ref, sha=commit['sha'])


if __name__ == '__main__':
    publish()
