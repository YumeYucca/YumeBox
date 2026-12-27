"""Publish small, CORS-readable inventories without exposing a token to website visitors."""
import argparse
from http.server import BaseHTTPRequestHandler, HTTPServer
import json
import re
from subprocess import CalledProcessError, check_output
from time import monotonic
from urllib.parse import quote, urlsplit

from assets import DOWNLOAD_MANIFEST, download_manifest
from nightly import NIGHTLY_TAG, api, assets, find_release, managed_builds, verify


BRANCH = 'release-index'
REPO = 'YumeYucca/YumeBox'
FORMATS = {
    'android': {'apk'},
    'windows': {'exe', 'zip'},
    'macos': {'dmg', 'pkg', 'zip'},
    'linux': {'deb', 'rpm', 'AppImage', 'tar.gz'},
    'web': {'zip'},
    'openwrt': {'tar.gz'},
}
PACKAGE_NAME = re.compile(r'YumeBox-(.+)-v\d+\.\d+\.\d+(?:-n\.[a-f0-9]{8})?\.(.+)')
LEGACY_PLATFORMS = {'win': 'windows', 'wrt': 'openwrt'}


def legacy_targets(names):
    return {name: target for name in names if (target := legacy_target(name))}


def legacy_target(name):
    match = PACKAGE_NAME.fullmatch(name)
    if not match:
        return None
    target, fmt = match.groups()
    platform, _, arch = target.partition('-')
    # Only previous releases use the shortened platform names.
    platform = LEGACY_PLATFORMS.get(platform, platform)
    if fmt not in FORMATS.get(platform, ()):
        return None
    firmware = ''
    if platform == 'openwrt':
        firmware, _, arch = arch.partition('-')
        if not firmware or not arch:
            return None
    elif platform in ('windows', 'macos', 'linux'):
        if arch not in ('amd64', 'arm64'):
            return None
    elif arch:
        return None
    elif platform == 'android':
        arch = 'arm64'
    metadata = dict(platform=platform, arch=arch, format=fmt)
    if firmware:
        metadata['firmware'] = firmware
    return metadata


def catalog(release, remote, published=None):
    tag = release['tag_name']
    if release['draft'] or release['prerelease'] != (tag == NIGHTLY_TAG):
        raise ValueError('Expected a published stable release or rolling Nightly')
    if tag == NIGHTLY_TAG:
        # Use the committed groups, not retained APKs or uploads from a concurrent build.
        builds = managed_builds(release)
        current = {name: sha for group in ('android', 'desktop', 'pages')
                   for name, sha in builds[group]['files'].items()}
        verify(remote, current)
        targets = {}
        for group in ('android', 'desktop', 'pages'):
            build = builds[group]
            declared = build.get('downloads')
            if declared is None:
                declared = legacy_targets(build['files'])
            if declared.keys() - build['files'].keys():
                raise ValueError(f'Nightly download metadata references another build: {group}')
            targets.update(declared)
    elif re.fullmatch(r'v\d+\.\d+\.\d+', tag):
        if published is not None:
            return validate_manifest(tag, remote, published)
        targets = legacy_targets(remote)
    else:
        raise ValueError(f'Unexpected download tag: {tag}')
    if tag != NIGHTLY_TAG and not any(t['platform'] == 'android' for t in targets.values()):
        # Releases that predate the complete manifest exposed two Android variants.
        for variant in ('builtin', 'external'):
            name = f'YumeBox-{variant}-{tag.removeprefix("v")}.apk'
            if name in remote and remote[name].get('state', 'uploaded') == 'uploaded':
                targets[name] = dict(platform='android', arch='arm64', format='apk')
                break
    targets = {name: target for name, target in targets.items()
               if remote[name].get('state', 'uploaded') == 'uploaded'}
    if not targets:
        raise ValueError(f'Missing packages for {tag}')
    result = download_manifest(REPO, tag, targets, {name: remote[name]['size'] for name in targets})
    result['checksums'] = 'SHA256SUMS' in remote
    return result


def validate_manifest(tag, remote, data):
    if data['tag'] != tag or data['packages'].keys() != FORMATS.keys():
        raise ValueError(f'Incomplete download manifest for {tag}')
    seen = set()
    for platform, files in data['packages'].items():
        if not files or (platform == 'android' and len(files) != 1):
            raise ValueError(f'Unexpected {platform} inventory for {tag}')
        for file in files:
            name = file['name']
            asset = remote.get(name, {})
            href = f'https://github.com/{REPO}/releases/download/{tag}/{quote(name, safe="")}'
            if (name in seen or asset.get('state', 'uploaded') != 'uploaded'
                    or file['size'] <= 0 or file['size'] != asset.get('size') or file['href'] != href):
                raise ValueError(f'Invalid published package in {tag}: {name}')
            seen.add(name)
    return data


def read_catalog(release):
    remote = assets(release['id'])
    published = None
    if DOWNLOAD_MANIFEST in remote:
        published = json.loads(check_output(['gh', 'release', 'download', release['tag_name'],
                                              '--pattern', DOWNLOAD_MANIFEST, '--output', '-']))
    return catalog(release, remote, published)


def indexes(channel='all'):
    result = {}
    if channel != 'nightly':
        stable = read_catalog(api('releases/latest'))
        result.update({'latest.json': stable, stable['tag'] + '.json': stable})
    if channel != 'stable':
        nightly = find_release()
        if nightly and not nightly['draft']:
            result[NIGHTLY_TAG + '.json'] = read_catalog(nightly)
    return result


def publish(channel):
    ref = 'refs/heads/' + BRANCH
    head = next((item['object']['sha'] for item in api('git/matching-refs/heads/' + BRANCH)
                 if item['ref'] == ref), None)
    # Keep historical stable catalogs. Never force-push or overwrite a concurrent update.
    base = api('git/commits/' + head)['tree']['sha'] if head else None
    files = [{'path': name, 'mode': '100644', 'type': 'blob', 'content': json.dumps(data, indent=2) + '\n'}
             for name, data in indexes(channel).items()]
    if not files:
        return
    tree = api('git/trees', 'POST', tree=files, **({'base_tree': base} if base else {}))['sha']
    if tree == base:
        return
    commit = api('git/commits', 'POST', message='Refresh YumeBox download catalogs', tree=tree,
                 parents=[head] if head else [])
    if head:
        api('git/refs/heads/' + BRANCH, 'PATCH', sha=commit['sha'], force=False)
    else:
        api('git/refs', 'POST', ref=ref, sha=commit['sha'])


def preview():
    """Serve real release inventories to the local site using the developer's gh session."""
    cache = {}

    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            origin = self.headers.get('Origin')
            if origin and not re.fullmatch(r'http://(?:localhost|127\.0\.0\.1|\[::1\])(?::\d+)?', origin):
                self.send_error(403)
                return
            name = urlsplit(self.path).path.removeprefix('/')
            if not re.fullmatch(r'(?:latest|pre-release|v\d+\.\d+\.\d+)\.json', name):
                self.send_error(404)
                return
            try:
                value = cache.get(name)
                if not value or monotonic() >= value[0]:
                    key = name.removesuffix('.json')
                    endpoint = 'releases/latest' if key == 'latest' else 'releases/tags/' + key
                    value = (monotonic() + 60, read_catalog(api(endpoint)))
                    cache[name] = value
            except (CalledProcessError, ValueError, RuntimeError):
                self.send_error(503, 'Could not read release inventory')
                return
            body = json.dumps(value[1]).encode()
            self.send_response(200)
            if origin:
                self.send_header('Access-Control-Allow-Origin', origin)
                self.send_header('Vary', 'Origin')
            self.send_header('Content-Type', 'application/json')
            self.send_header('Content-Length', str(len(body)))
            self.end_headers()
            self.wfile.write(body)

    with HTTPServer(('127.0.0.1', 3148), Handler) as server:
        server.serve_forever()


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--preview', action='store_true', help='serve the live catalogues on 127.0.0.1:3148 without publishing')
    parser.add_argument('--channel', choices=('all', 'stable', 'nightly'), default='all')
    args = parser.parse_args()
    if args.preview:
        preview()
    else:
        publish(args.channel)
