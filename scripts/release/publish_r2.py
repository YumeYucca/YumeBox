"""Prepare the Android updater's APK and channel manifest."""
from datetime import datetime, timezone
import json
import os
from pathlib import Path
from urllib.parse import urlsplit

from assets import apk_name, check_files, digest
from ci_release_notes import changelog_notes, commit_notes


def prepare(directory, channel, version, public_base, commit, notes, existing):
    if channel not in ('nightly', 'stable'):
        raise ValueError(f'Invalid update channel: {channel}')
    base = public_base.strip().rstrip('/')
    url = urlsplit(base)
    if url.scheme != 'https' or not url.hostname or url.query or url.fragment:
        raise ValueError('R2_PUBLIC_BASE_URL must be an HTTPS base URL')
    name = apk_name(version)
    check_files(directory, [name])
    apk = directory / name
    code = version['code']
    if existing is not None:
        if existing['channel'] != channel:
            raise ValueError('Existing R2 channel does not match the destination')
        previous = int(existing['versionCode'])
        if previous > code or (previous == code and existing['commitSha'] == commit):
            return None
    sha = digest(apk)
    repo = os.environ['GITHUB_REPOSITORY']
    return {
        'schemaVersion': 1, 'channel': channel, 'versionName': version['name'], 'versionCode': code,
        'commitSha': commit, 'publishedAt': datetime.now(timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ'),
        'notes': notes,
        'releaseUrl': f"https://github.com/{repo}/releases/tag/v{version['base']}" if channel == 'stable' else '',
        'packages': [{
            # Omit the retired Geo flag so older clients still select the single APK.
            'id': 'android-arm64-v8a', 'abi': 'arm64-v8a', 'fileName': name,
            'downloadUrl': f'{base}/releases/{channel}/YumeBox-android.apk?v={code}-{sha[:8]}',
            'size': apk.stat().st_size, 'sha256': sha,
        }],
    }


def main():
    channel = os.environ['CHANNEL']
    sha = os.environ['GITHUB_SHA']
    current = Path('existing.json')
    existing = json.loads(current.read_text(encoding='utf8')) if current.exists() else None
    notes = changelog_notes(Path('CHANGELOG.md')) if channel == 'stable' else ''
    manifest = prepare(Path('apk'), channel, json.loads(os.environ['YUME_VERSION']),
                       os.environ['R2_PUBLIC_BASE_URL'], sha, notes or commit_notes(sha), existing)
    if manifest is None:
        print('An equal or newer Android build is already published.')
        return
    Path('latest.json').write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + '\n', encoding='utf8')


if __name__ == '__main__':
    main()
