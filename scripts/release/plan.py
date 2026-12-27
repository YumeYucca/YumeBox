"""Preview public downloads, render the release guide and verify the uploaded draft."""
import argparse
import json
import os
from pathlib import Path
import re
import sys

from assets import check_files, digest, release_files, release_groups, release_tag, verification_files
from version import current


def check_stable_upgrade(version, tag, previous_code=None):
    if not re.fullmatch(r'v[0-9]+\.[0-9]+\.[0-9]+', tag):
        raise ValueError(f'Unrecognized Latest tag: {tag}')
    if tuple(map(int, version['base'].split('.'))) <= tuple(map(int, tag[1:].split('.'))):
        raise ValueError(f"v{version['base']} must be newer than Latest ({tag})")
    if previous_code is not None and version['code'] <= previous_code:
        raise ValueError(f"Build {version['code']} must be newer than {previous_code}")


def report(version, *, links=False, scope='all'):
    tag = release_tag(version)
    packages = release_groups(version, scope)
    nightly = version.get('channel') == 'nightly'
    packages['Checksums' if nightly else 'Checksums and key'] = verification_files(version)
    total = sum(map(len, packages.values()))
    repo = os.getenv('GITHUB_REPOSITORY', 'YumeYucca/YumeBox')
    url = f'https://github.com/{repo}/releases/download/{tag}'
    lines = [f"## {tag} · build {version['code']} · {total} assets", '']
    if nightly:
        lines += [f'Rolling Nightly · {scope} · only this build’s files are listed. Other platforms are retained.', '']
    lines += ['| Platform | Files | Downloads |', '| --- | ---: | --- |']
    for platform, names in packages.items():
        if links and platform == 'OpenWrt feed':
            detail = f'[Installer]({url}/install.sh) · signed opkg and apk repositories'
        elif links:
            labels = [name.removeprefix('YumeBox-').replace('-v' + version['name'], '') for name in names]
            if platform.startswith('OpenWrt '):
                series = platform.split()[1]
                labels = [label.removeprefix(f'wrt-{series}-').removesuffix('.tar.gz') for label in labels]
            detail = ' · '.join(f'[{label}]({url}/{name})' for label, name in zip(labels, names, strict=True))
        else:
            detail = f'`{names[0]}`' + (' …' if len(names) > 1 else '')
        lines.append(f'| {platform} | {len(names)} | {detail} |')
    if links:
        if 'Windows' in packages:
            lines += ['', 'Windows EXE installs the app. ZIP is portable. macOS builds are ad-hoc signed and lack Apple notarization.']
        if 'Web' in packages:
            lines += ['', 'Extract the Web ZIP at the root of a static site. OpenWrt archives already include the LuCI dashboard.',
                      f'For OpenWrt, match both the release series and `DISTRIB_ARCH`. [Installation guide](https://github.com/{repo}/blob/{tag}/openwrt/README.md)']
    else:
        lines += ['', '<details><summary>All filenames</summary>', '', '```',
                  *release_files(version, scope), *verification_files(version), '```', '', '</details>']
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


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--links', action='store_true')
    mode.add_argument('--tag', action='store_true')
    mode.add_argument('--verify-draft', action='store_true')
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
        uploaded = [json.loads(line) for line in sys.stdin]
        size = verify_draft(Path('publish'), current(), uploaded, scope)
        print(f'Verified {len(uploaded)} assets, {size:,} bytes')
    else:
        print(report(json.load(sys.stdin) if args.stdin else current(), links=args.links, scope=scope))
