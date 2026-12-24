"""Send the complete verified build via the loopback Telegram Bot API in --local mode."""
import json
import os
from pathlib import Path
import time
import urllib.error
import urllib.request

from assets import check_files, checksums, groups


HINTS = {
    'Android': 'ARM64 · builtin includes Geo; external is the smaller update.',
    'Windows': 'x64 / ARM64 · setup EXE or portable ZIP. Extract the entire ZIP before running.',
    'Linux': 'x64 / ARM64 · DEB, RPM, tar.gz or AppImage. Mark the AppImage executable first.',
    'macOS': 'Intel / Apple silicon / Universal · DMG, PKG or zipped app.',
}


def albums(directory, version, channel):
    packages = groups(version, channel)
    check_files(directory, [name for names in packages.values() for name in names])
    result = []
    for platform, names in packages.items():
        manifest = directory / f'SHA256SUMS-{platform}.txt'
        checksums(directory, names, manifest)
        paths = [directory / name for name in names] + [manifest]
        if not 2 <= len(paths) <= 10 or any(p.stat().st_size > 2000 * 1024 * 1024 for p in paths):
            raise ValueError(f'{platform} exceeds Telegram album limits')
        # The bot server runs on this runner. Never buffer multi-GB multipart bodies in Python.
        media = [{'type': 'document', 'media': p.resolve().as_uri()} for p in paths]
        media[0]['caption'] = (f"YumeBox {version['name']} ({version['code']}) · {channel.title()} · {platform}\n"
                               + HINTS[platform])
        result.append((platform, media))
    return result


def send(media):
    url = f"http://127.0.0.1:8081/bot{os.environ['BOT_TOKEN']}/sendMediaGroup"
    data = {'chat_id': os.environ['CHAT_ID'], 'media': media}
    if os.getenv('MESSAGE_THREAD_ID'):
        data['message_thread_id'] = int(os.environ['MESSAGE_THREAD_ID'])
    request = urllib.request.Request(url, data=json.dumps(data).encode(), headers={'Content-Type': 'application/json'})
    for attempt in range(3):
        try:
            with urllib.request.urlopen(request, timeout=1800) as response:
                reply = json.load(response)
        except urllib.error.HTTPError as error:
            reply = json.load(error)
        if reply.get('ok') and len(reply['result']) == len(media):
            return
        # Only Telegram's explicit flood-control rejection is safe to retry.
        delay = reply.get('parameters', {}).get('retry_after')
        if reply.get('error_code') != 429 or not delay or attempt == 2:
            raise RuntimeError(f"Telegram rejected album: {reply.get('description', 'incomplete response')}")
        time.sleep(delay + 1)


if __name__ == '__main__':
    for platform, media in albums(Path('publish'), json.loads(os.environ['YUME_VERSION']), os.environ['CHANNEL']):
        send(media)
        print(f'Sent {platform}: {len(media) - 1} packages and SHA-256 checksums', flush=True)
