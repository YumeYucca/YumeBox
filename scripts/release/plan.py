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


CODE_SIGNING_POLICY = '[Code signing policy](https://github.com/YumeYucca/YumeBox/blob/Moe/CODE_SIGNING.md)'


def download_description(channel):
    return (
        '## Description\n'
        "**Don't waste time digging through release assets. The "
        f'[{channel.capitalize()} download page](https://yumebox.yumeyuka.moe/en/download?channel={channel}) '
        'automatically recommends the right installer for your device.**'
    )


NIGHTLY_NOTES = (
    '![YumeBox Nightly](https://yumebox.yumeyuka.moe/images/brand/project-preview.webp)\n\n'
    f'{download_description("nightly")}'
    '\n\n_Nightly builds may be unstable. Use with caution._'
    f'\n\n{CODE_SIGNING_POLICY}'
)


def check_stable_upgrade(version, tag, previous_code=None):
    if not re.fullmatch(r'v[0-9]+\.[0-9]+\.[0-9]+', tag):
        raise ValueError(f'Unrecognized Latest tag: {tag}')
    if tuple(map(int, version['base'].split('.'))) <= tuple(map(int, tag[1:].split('.'))):
        raise ValueError(f"v{version['base']} must be newer than Latest ({tag})")
    if previous_code is not None and version['code'] <= previous_code:
        raise ValueError(f"Build {version['code']} must be newer than {previous_code}")


def stable_download_links(tag):
    site = 'https://yumebox.yumeyuka.moe'
    return [
        download_description('stable'), '',
        f'_For {tag}, expand Assets below if the download page shows a newer version._',
        '', CODE_SIGNING_POLICY,
        '', f'[最新稳定版]({site}/download?channel=stable) · [中文文档]({site}/introduction) · '
        f'[Documentation]({site}/en/introduction)',
    ]


def checksum_links(repo, tag, filenames):
    url = f'https://github.com/{repo}/releases/download/{tag}'
    return ' · '.join(f'[{name}]({url}/{name})' for name in filenames)


def report(version, *, links=False, scope='all', openwrt_full=True):
    tag = release_tag(version)
    verification = verification_files(version)
    nightly = version.get('channel') == 'nightly'
    if links:
        if nightly:
            return NIGHTLY_NOTES + '\n'
        repo = os.getenv('GITHUB_REPOSITORY', 'YumeYucca/YumeBox')
        lines = stable_download_links(tag)
        lines += ['', f"{tag} · Build {version['code']}"]
        lines += ['', checksum_links(repo, tag, verification)]
        return '\n'.join(lines) + '\n'

    packages = release_groups(version, scope, openwrt_full=openwrt_full)
    packages['Checksums' if nightly else 'Checksums and key'] = verification
    total = sum(map(len, packages.values()))
    lines = [f"## {tag} · build {version['code']} · {total} assets", '']
    if nightly:
        lines += [f'Rolling Nightly · {scope} · only this build’s files are listed. Other platforms are retained.', '']
    repo = os.getenv('GITHUB_REPOSITORY', 'YumeYucca/YumeBox')
    feed_count = len(packages.get('OpenWrt feed', [])) if repo == 'YumeYucca/YumeBox' else 0
    lines += [f'- `{repo}` · `{tag}` · {total - feed_count} assets']
    if feed_count:
        lines += [f'- `YumeYucca/OpenWrt` · `feed-{tag}` · {feed_count} signed feed assets']
    if nightly and repo == 'YumeYucca/YumeBox' and any(key.startswith('OpenWrt ') for key in packages):
        lines += [f'- Signed feeds publish separately to `YumeYucca/OpenWrt` · `{tag}` when enabled on Moe.']
    lines.append('')
    lines += ['| Platform | Files | Downloads |', '| --- | ---: | --- |']
    for platform, names in packages.items():
        detail = f'`{names[0]}`' + (' …' if len(names) > 1 else '')
        lines.append(f'| {platform} | {len(names)} | {detail} |')
    lines += ['', '<details><summary>All filenames</summary>', '', '```',
              *(name for names in packages.values() for name in names), '```', '', '</details>']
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
        print(report(json.load(sys.stdin) if args.stdin else current(), links=args.links, scope=scope,
                     openwrt_full=os.getenv('OPENWRT_FULL', 'true') == 'true'))
