"""Submit stable manifests with gh. Each job uses its own token and destination."""
import argparse
import base64
import json
import os
from pathlib import Path
import re
import subprocess

from manifests import WINGET_ID


def api(path, method='GET', **body):
    cmd = ['gh', 'api', path, '--method', method]
    if body:
        cmd += ['--input', '-']
    return json.loads(subprocess.check_output(cmd, input=json.dumps(body).encode() if body else None))


def winget(folder, version):
    upstream = 'repos/microsoft/winget-pkgs'
    owner = api('user')['login']
    fork = f'repos/{owner}/winget-pkgs'
    branch = f'yumebox-{version}'
    head = f'{owner}:{branch}'
    if api(f'{upstream}/pulls?state=all&head={head}'):
        print(f'PR already exists for {head}')
        return
    base = api(upstream)['default_branch']
    parent = api(f'{upstream}/commits/{base}')
    directory = f'manifests/y/YumeYucca/YumeBox/{version}'
    title = f'New version: {WINGET_ID} version {version}'
    ref = f'refs/heads/{branch}'
    if any(item['ref'] == ref for item in api(f'{fork}/git/matching-refs/heads/{branch}')):
        raise ValueError(f'Existing branch without a PR, inspect {head} before submitting')
    entries = []
    for suffix in ('', '.installer', '.locale.en-US'):
        name = f'{WINGET_ID}{suffix}.yaml'
        entries.append(dict(path=f'{directory}/{name}', mode='100644', type='blob',
                            content=(folder / 'winget' / name).read_text(encoding='utf8')))
    tree = api(f'{fork}/git/trees', 'POST', base_tree=parent['commit']['tree']['sha'], tree=entries)
    commit = api(f'{fork}/git/commits', 'POST', message=title, tree=tree['sha'], parents=[parent['sha']])
    api(f'{fork}/git/refs', 'POST', ref=ref, sha=commit['sha'])
    print(api(f'{upstream}/pulls', 'POST', head=head, base=base, title=title)['html_url'])


def scoop(folder, version):
    repo = 'repos/YumeYucca/scoop-bucket'
    path = 'bucket/yumebox.json'
    files = api(f"{repo}/git/trees/{api(repo)['default_branch']}?recursive=1")
    if files['truncated']:
        raise ValueError('Incomplete bucket tree')
    payload = (folder / 'yumebox.json').read_bytes()
    options = {}
    for item in files['tree']:
        if item['path'] == path:
            old = json.loads(base64.b64decode(api(f'{repo}/contents/{path}')['content']))
            if old == json.loads(payload):
                return
            if tuple(map(int, old['version'].split('.'))) >= tuple(map(int, version.split('.'))):
                raise ValueError('Refusing to overwrite an equal or newer Scoop manifest')
            options['sha'] = item['sha']
    api(f'{repo}/contents/{path}', 'PUT', message=f'YumeBox {version}',
        content=base64.b64encode(payload).decode(), **options)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('channel', choices=['winget', 'scoop'])
    args = parser.parse_args()
    version = os.environ['VERSION']
    if not re.fullmatch(r'[0-9]+\.[0-9]+\.[0-9]+', version):
        parser.error('Invalid stable version')
    (winget if args.channel == 'winget' else scoop)(Path('distribution'), version)
