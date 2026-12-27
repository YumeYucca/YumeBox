"""Preview public downloads, render GitHub release notes and verify the uploaded draft."""
import argparse
import json
import os
from pathlib import Path
import re
import sys

from assets import (check_files, digest, download_catalog, download_targets, release_files,
                    release_groups, release_tag, verification_files)
from version import current


NIGHTLY_WARNING = '每夜版仅供测试。 / Nightly builds are for testing only.'


def check_stable_upgrade(version, tag, previous_code=None):
    if not re.fullmatch(r'v[0-9]+\.[0-9]+\.[0-9]+', tag):
        raise ValueError(f'Unrecognized Latest tag: {tag}')
    if tuple(map(int, version['base'].split('.'))) <= tuple(map(int, tag[1:].split('.'))):
        raise ValueError(f"v{version['base']} must be newer than Latest ({tag})")
    if previous_code is not None and version['code'] <= previous_code:
        raise ValueError(f"Build {version['code']} must be newer than {previous_code}")


def download_links(channel, tag):
    site = 'https://yumebox.yumeyuka.moe'
    query = f'channel={channel}'
    if channel == 'stable':
        query += f'&tag={tag}'
        zh, en = '稳定版下载', 'Stable downloads'
    else:
        zh, en = '每夜版下载', 'Nightly downloads'
    return [
        '## 下载 / Downloads', '',
        f'[{zh}]({site}/download?{query}) · [文档]({site}/introduction)', '',
        f'[{en}]({site}/en/download?{query}) · [Documentation]({site}/en/introduction)',
    ]


def checksum_links(repo, tag, filenames):
    url = f'https://github.com/{repo}/releases/download/{tag}'
    return ' · '.join(f'[{name}]({url}/{name})' for name in filenames)


def report(version, *, links=False, scope='all'):
    tag = release_tag(version)
    verification = verification_files(version)
    nightly = version.get('channel') == 'nightly'
    if links:
        repo = os.getenv('GITHUB_REPOSITORY', 'YumeYucca/YumeBox')
        lines = download_links('nightly' if nightly else 'stable', tag)
        if nightly:
            lines += ['', NIGHTLY_WARNING]
        else:
            lines += ['', f"{tag} · Build {version['code']}"]
        lines += ['', checksum_links(repo, tag, verification)]
        return '\n'.join(lines) + '\n'

    packages = release_groups(version, scope)
    packages['Checksums' if nightly else 'Checksums and key'] = verification
    total = sum(map(len, packages.values()))
    lines = [f"## {tag} · build {version['code']} · {total} assets", '']
    if nightly:
        lines += [f'Rolling Nightly · {scope} · only this build’s files are listed. Other platforms are retained.', '']
    lines += ['| Platform | Files | Downloads |', '| --- | ---: | --- |']
    for platform, names in packages.items():
        detail = f'`{names[0]}`' + (' …' if len(names) > 1 else '')
        lines.append(f'| {platform} | {len(names)} | {detail} |')
    lines += ['', '<details><summary>All filenames</summary>', '', '```',
              *release_files(version, scope), *verification, '```', '', '</details>']
    return '\n'.join(lines) + '\n'


def verify_draft(folder, version, uploaded, scope='all'):
    names = release_files(version, scope) + verification_files(version)
    check_files(folder, names)
    expected = {name: 'sha256:' + digest(folder / name) for name in names}
    actual = {item['name']: item['digest'] for item in uploaded}
    if len(uploaded) != len(names) or actual != expected:
        changed = [name for name in names if actual.get(name) != expected[name]]
        raise ValueError(f'Draft has {len(uploaded)}/{len(names)} assets. Missing or corrupt: {changed}. '
                         f'Unexpected: {actual.keys() - expected.keys()}')
    return sum((folder / name).stat().st_size for name in names)


def stable_catalog(folder, version, repo, verified):
    hashes = {asset['name']: asset['digest'].removeprefix('sha256:') for asset in verified}
    sizes = {name: (folder / name).stat().st_size for name in hashes}
    return download_catalog(repo, release_tag(version), download_targets(version), sizes, hashes)


def uploaded_assets():
    return [json.loads(line) for line in sys.stdin]


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--links', action='store_true')
    mode.add_argument('--tag', action='store_true')
    mode.add_argument('--verify-draft', action='store_true')
    mode.add_argument('--export-catalog', type=Path, help='export a catalog from the verified stable draft receipt')
    mode.add_argument('--check-latest', metavar='TAG', help='check Latest and its optional Android manifest on stdin')
    mode.add_argument('--stdin', action='store_true', help='read the version JSON from scripts/version.py')
    args = parser.parse_args()
    scope = os.environ.get('BUILD_SCOPE', 'all')
    if args.tag:
        print(release_tag(current()))
    elif args.check_latest is not None:
        raw = sys.stdin.read()
        manifest = json.loads(raw) if raw else None
        if raw and (manifest['channel'] != 'stable' or type(manifest['versionCode']) is not int):
            raise ValueError('Invalid stable update manifest')
        check_stable_upgrade(current(), args.check_latest, manifest['versionCode'] if raw else None)
    elif args.verify_draft:
        uploaded = uploaded_assets()
        size = verify_draft(Path('publish'), current(), uploaded, scope)
        print(f'Verified {len(uploaded)} assets, {size:,} bytes')
    elif args.export_catalog is not None:
        catalog = stable_catalog(Path('publish'), current(), os.environ['GITHUB_REPOSITORY'], uploaded_assets())
        args.export_catalog.write_text(json.dumps(catalog, indent=2) + '\n', encoding='utf8')
    else:
        print(report(json.load(sys.stdin) if args.stdin else current(), links=args.links, scope=scope))
