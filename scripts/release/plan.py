"""Preview public downloads, render the release guide and verify the uploaded draft."""
import argparse
import json
import os
from pathlib import Path
import sys

from assets import SIGNATURE_FILES, check_files, digest, release_files, release_groups
from version import current


def report(version, *, links=False):
    tag = 'v' + version['name']
    packages = release_groups(version)
    packages['Checksums and key'] = SIGNATURE_FILES
    total = sum(map(len, packages.values()))
    repo = os.getenv('GITHUB_REPOSITORY', 'YumeYucca/YumeBox')
    url = f'https://github.com/{repo}/releases/download/{tag}'
    lines = [f"## {tag} · build {version['code']} · {total} assets", '']
    if version.get('channel') == 'prerelease':
        lines += ['Pre-release for testing. OpenWrt includes x86_64 and ARM64 on 24.10 and 25.12.', '']
    lines += ['| Platform | Files | Downloads |', '| --- | ---: | --- |']
    for platform, names in packages.items():
        if links and platform == 'OpenWrt feed':
            detail = f'[Installer]({url}/install.sh) · signed opkg and apk repositories'
        elif links:
            labels = [name.removeprefix('YumeBox-').replace('-' + tag, '') for name in names]
            if platform.startswith('OpenWrt '):
                series = platform.split()[1]
                labels = [label.removeprefix(f'wrt-{series}-').removesuffix('.tar.gz') for label in labels]
            detail = ' · '.join(f'[{label}]({url}/{name})' for label, name in zip(labels, names, strict=True))
        else:
            detail = f'`{names[0]}`' + (' …' if len(names) > 1 else '')
        lines.append(f'| {platform} | {len(names)} | {detail} |')
    if links:
        lines += ['', 'Windows EXE installs the app. ZIP is portable. macOS builds are ad-hoc signed and lack Apple notarization.',
                  'Extract the Web ZIP at the root of a static site. OpenWrt archives already include the LuCI dashboard.',
                  f'For OpenWrt, match both the release series and `DISTRIB_ARCH`. [Installation guide](https://github.com/{repo}/blob/{tag}/openwrt/README.md)']
    else:
        lines += ['', '<details><summary>All filenames</summary>', '', '```',
                  *release_files(version), *SIGNATURE_FILES, '```', '', '</details>']
    return '\n'.join(lines) + '\n'


def verify_draft(folder, version, uploaded):
    names = release_files(version) + SIGNATURE_FILES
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
    mode.add_argument('--verify-draft', action='store_true')
    mode.add_argument('--stdin', action='store_true', help='read the version JSON from scripts/version.py')
    args = parser.parse_args()
    if args.verify_draft:
        uploaded = [json.loads(line) for line in sys.stdin]
        size = verify_draft(Path('publish'), current(), uploaded)
        print(f'Verified {len(uploaded)} assets, {size:,} bytes')
    else:
        print(report(json.load(sys.stdin) if args.stdin else current(), links=args.links))
