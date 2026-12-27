"""Publish small, CORS-readable inventories without exposing a token to website visitors."""
import argparse
from http.server import BaseHTTPRequestHandler, HTTPServer
import json
import re
from subprocess import CalledProcessError
from time import monotonic
from urllib.parse import urlsplit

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


def preview():
    """Serve real release inventories to the local site using the developer's gh session."""
    snapshot = indexes()
    expires = monotonic() + 60

    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            nonlocal snapshot, expires
            origin = self.headers.get('Origin')
            if origin and not re.fullmatch(r'http://(?:localhost|127\.0\.0\.1|\[::1\])(?::\d+)?', origin):
                self.send_error(403)
                return
            name = urlsplit(self.path).path.removeprefix('/')
            if not re.fullmatch(r'(?:latest|pre-release|v\d+\.\d+\.\d+)\.json', name):
                self.send_error(404)
                return
            try:
                if monotonic() >= expires:
                    snapshot = indexes()
                    expires = monotonic() + 60
                if name not in snapshot and name.startswith('v'):
                    release = api('releases/tags/' + name.removesuffix('.json'))
                    snapshot[name] = catalog(release, assets(release['id']))
            except (CalledProcessError, ValueError, RuntimeError):
                self.send_error(503, 'Could not read release inventory')
                return
            if name not in snapshot:
                self.send_error(404)
                return
            body = json.dumps(snapshot[name]).encode()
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
    if parser.parse_args().preview:
        preview()
    else:
        publish()
