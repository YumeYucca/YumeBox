"""Send Android and desktop installers via the local Telegram Bot API."""

import argparse
import json
import os
import re
import time
import urllib.error
import urllib.request
from pathlib import Path

from assets import check_files, telegram_groups


def deliveries(directory, version, scope):
    selected = telegram_groups(version, scope)
    check_files(directory, [name for names in selected.values() for name in names])
    result = {}
    for platform, names in selected.items():
        paths = [directory / name for name in names]
        if not 1 <= len(paths) <= 10 or any(p.stat().st_size > 2000 * 1024 * 1024 for p in paths):
            raise ValueError(f'{platform} exceeds Telegram limits')
        # The local Bot API reads the files directly, including packages larger than 50 MB.
        if len(paths) == 1:
            result[platform] = {'document': paths[0].resolve().as_uri()}
        else:
            result[platform] = {'media': [{'type': 'document', 'media': p.resolve().as_uri()} for p in paths]}
    return result


def artifact_pattern(version, scope):
    files = [name for names in telegram_groups(version, scope).values() for name in names]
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
    method = 'sendDocument' if 'document' in payload else 'sendMediaGroup'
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
