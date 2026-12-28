"""Send a release preview followed by one installer group via the local Telegram Bot API."""

import argparse
import json
import os
import re
import time
import urllib.error
import urllib.request
from html import escape
from pathlib import Path

from assets import check_files, release_tag, telegram_files
from version import ROOT


def preview(version, include_android):
    photo = (ROOT / 'website/images/brand/project-preview.webp').resolve(strict=True)
    repo = f"{os.environ['GITHUB_SERVER_URL']}/{os.environ['GITHUB_REPOSITORY']}"
    url = escape(f'{repo}/releases/tag/{release_tag(version)}')
    if version['channel'] == 'nightly':
        lines = ['<b>YumeBox Nightly</b>', '', '⚠️ Nightly builds may be unstable. Use with caution.']
    else:
        lines = [f"<b>YumeBox {escape(version['name'])} ({version['code']})</b>"]
    lines.extend(['', '<b>GitHub Release</b>', f'<a href="{url}">{url}</a>'])
    if include_android:
        lines.extend(['', 'The Android APK includes Geo data for both installs and updates.'])
    return {'photo': photo.as_uri(), 'caption': '\n'.join(lines), 'parse_mode': 'HTML'}


def deliveries(directory, version, scope):
    names = telegram_files(version, scope)
    check_files(directory, names)
    paths = [directory / name for name in names]
    if not 1 <= len(paths) <= 10 or any(p.stat().st_size > 2000 * 1024 * 1024 for p in paths):
        raise ValueError('Installers exceed Telegram limits')
    # Telegram requires a separate photo and at least two documents per album.
    if len(paths) == 1:
        packages = {'document': paths[0].resolve().as_uri()}
    else:
        packages = {'media': [{'type': 'document', 'media': p.resolve().as_uri()} for p in paths]}
    return {'preview': preview(version, scope != 'desktop'), 'installers': packages}


def artifact_pattern(version, scope):
    files = telegram_files(version, scope)
    return files[0] if len(files) == 1 else '{' + ','.join(files) + '}'


def retry_after(reply):
    if reply.get('error_code') == 429:
        return reply.get('parameters', {}).get('retry_after')
    # The local API can wrap flood control in a 400 on the first album item.
    match = re.fullmatch(
        r'Bad Request: failed to send message #1 with the error message "Too Many Requests: retry after (\d+)"',
        reply.get('description', ''),
        re.IGNORECASE,
    )
    return int(match[1]) if match else None


def send(payload, receipt):
    if 'photo' in payload:
        method = 'sendPhoto'
    elif 'document' in payload:
        method = 'sendDocument'
    else:
        method = 'sendMediaGroup'
    url = f"http://127.0.0.1:8081/bot{os.environ['BOT_TOKEN']}/{method}"
    data = {'chat_id': os.environ['CHAT_ID'], **payload}
    if os.getenv('MESSAGE_THREAD_ID'):
        data['message_thread_id'] = int(os.environ['MESSAGE_THREAD_ID'])
    request = urllib.request.Request(url, data=json.dumps(data).encode(), headers={'Content-Type': 'application/json'})
    for attempt in range(3):
        # A lost response is not proof of rejection. Never replay an ambiguous upload.
        receipt.write_text('pending')
        try:
            with urllib.request.urlopen(request, timeout=1800) as response:
                reply = json.load(response)
        except urllib.error.HTTPError as error:
            reply = json.load(error)
        if reply.get('ok'):
            messages = reply['result'] if method == 'sendMediaGroup' else [reply['result']]
            expected = len(payload['media']) if method == 'sendMediaGroup' else 1
            if len(messages) != expected or not all(m.get('message_id') for m in messages):
                raise RuntimeError(f'Incomplete Telegram response for {receipt.name}')
            receipt.write_text('sent')
            return
        delay = retry_after(reply)
        if delay:
            receipt.unlink()
            if attempt < 2:
                time.sleep(delay + 1)
                continue
        raise RuntimeError(f"Telegram rejected {receipt.name}: {reply.get('description', 'unknown error')}")


def main():
    version = json.loads(os.environ['YUME_VERSION'])
    messages = deliveries(Path('publish'), version, os.environ['BUILD_SCOPE'])
    progress = Path('telegram-progress') / os.environ['GITHUB_RUN_ID']
    progress.mkdir(parents=True, exist_ok=True)
    sent = False
    for name, payload in messages.items():
        receipt = progress / name
        if receipt.exists():
            if receipt.read_text() != 'sent':
                raise RuntimeError(f'Unconfirmed Telegram delivery: {name}. Check the chat before resending.')
            continue
        if sent:
            time.sleep(1)
        send(payload, receipt)
        sent = True
        print(f'Sent {name}', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--artifact-pattern', action='store_true', help='print the exact GitHub Actions artifact glob')
    if parser.parse_args().artifact_pattern:
        print(artifact_pattern(json.loads(os.environ['YUME_VERSION']), os.environ['BUILD_SCOPE']))
    else:
        main()
