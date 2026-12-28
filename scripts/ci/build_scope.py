"""Select application builds from a GitHub push or pull request."""
import json
import os
from pathlib import Path
import subprocess
import sys


ANDROID_FILES = {
    '.github/workflows/reusable-build-apk-only.yml',
    '.github/workflows/reusable-build-native-abi.yml',
}
CHECK_FILES = {
    'openwrt/tests/feed.py',
    'openwrt/tests/router.mjs',
    'scripts/release/openwrt_feed.py',
    'scripts/release/test_release.py',
    'scripts/desktop/test_override_tools.py',
}
MACOS_FILES = {'scripts/ci/idroid_darwin_toolchain.py', 'scripts/desktop/idroid.py'}
DESKTOP_FILES = {
    'scripts/desktop/appimage.py',
    'scripts/desktop/native.py',
    'scripts/desktop/override_tools.py',
    '.github/workflows/reusable-distribution.yml',
    'scripts/release/publish_windows.py',
    'scripts/release/sign-linux.sh',
    'scripts/release/sign-windows.ps1',
}


def classify(paths, *, pr=False):
    targets = set()
    for path in paths:
        if (path.startswith(('docs/', 'website/', 'analytics/')) or path.endswith('.md')
                or path in ('.gitignore', '.gitmodules', 'download', 'Download', 'Kernel-Builder', 'YumeBox-OpenWrt',
                            '.github/workflows/components.yml')):
            continue
        if path in CHECK_FILES:
            targets.add('checks')
        elif path in MACOS_FILES or path.startswith('desktop/packaging/darwin/'):
            targets.add('macos' if pr else 'desktop-only')
        elif path in DESKTOP_FILES or path.startswith('desktop/packaging/'):
            targets.add('desktop-only')
        elif path.startswith('android/data/assets/overrides/builtin/'):
            targets.update(('android', 'desktop'))
        elif path.startswith(('android/', 'scripts/android/')) or path in ANDROID_FILES:
            targets.add('android')
        elif path.startswith(('openwrt/', 'webpage/', 'desktop/pages/', 'scripts/web/', '.github/workflows/openwrt')) or path in (
                'go.mod', 'go.sum', 'scripts/dashboard.py', 'scripts/openwrt.py', 'scripts/ci/openwrt_targets.py'):
            targets.add('pages')
        elif path.startswith(('desktop/', 'scripts/desktop/')):
            targets.add('desktop')
        else:
            # Shared scripts, product.properties and unknown inputs can affect every build.
            return 'all'
    # Every package plan also runs the release and feed checks.
    if len(targets) > 1:
        targets.discard('checks')
    if len(targets) <= 1:
        return next(iter(targets), 'none')
    if 'android' in targets:
        return 'all'
    # Web and OpenWrt share a release group. All desktop installers form another.
    return 'desktop' if targets & {'desktop', 'pages'} else 'desktop-only'


def build_scope(event, payload):
    if event == 'pull_request':
        pr = payload['pull_request']
        revisions = [pr['base']['sha'] + '...' + pr['head']['sha']]
    elif event == 'push' and payload['before'] != '0' * 40:
        revisions = [payload['before'], payload['after']]
    else:
        return 'all'

    # A cross-platform move must count as a deletion and an addition.
    diff = subprocess.run(['git', 'diff', '--name-only', '-z', '--no-renames', *revisions, '--'],
                          stdout=subprocess.PIPE)
    if diff.returncode:
        print('::warning::Cannot compare revisions, building all platforms')
        return 'all'
    scope = classify(os.fsdecode(diff.stdout).split('\0')[:-1], pr=event == 'pull_request')
    if (event == 'push' and scope not in ('all', 'none', 'checks')
            and os.environ.get('GITHUB_REPOSITORY') == 'YumeYucca/YumeBox'):
        sys.path.insert(0, str(Path(__file__).resolve().parents[1] / 'release'))
        from nightly import ready_for_increment
        if not ready_for_increment():
            print('Nightly is missing a complete published inventory; building all platforms.')
            return 'all'
    return scope


if __name__ == '__main__':
    payload = json.loads(Path(os.environ['GITHUB_EVENT_PATH']).read_text(encoding='utf-8'))
    scope = build_scope(os.environ['GITHUB_EVENT_NAME'], payload)
    print(f'Build scope: {scope}')
    with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf-8') as output:
        print(f'scope={scope}', file=output)
