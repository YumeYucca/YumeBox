"""Hand verified inventories to the OpenWrt repository without sharing GitHub tokens."""
import json
import os
from pathlib import Path
import re
import subprocess
from time import sleep

from assets import digest, release_groups


FEED_REPO = 'YumeYucca/YumeBox-OpenWrt'
APP_REPO = 'YumeYucca/YumeBox'
ARCHIVE_TAG = 'nightly'


def push_json(root, path, data, message, *, branch='main'):
    def git(*args):
        subprocess.run(['git', '-C', root, *args], check=True)
    path.write_text(json.dumps(data, indent=2) + '\n', encoding='utf8')
    git('add', '--', path.relative_to(root))
    git('-c', 'user.name=github-actions[bot]', '-c', 'user.email=41898282+github-actions[bot]@users.noreply.github.com',
        'commit', '-m', message)
    if branch == 'main':
        git('pull', '--rebase', 'origin', 'main')
        git('push', 'origin', 'HEAD:main')
    elif branch in ('ci/archives', 'ci/publish'):
        # Dispatch branches carry only the pinned publisher plus a request, never change main.
        git('push', '--force-with-lease', 'origin', 'HEAD:refs/heads/' + branch)
    else:
        raise ValueError('Unexpected dispatch branch')
    return subprocess.check_output(['git', '-C', root, 'rev-parse', 'HEAD'], text=True).strip()


def remote_assets(tag):
    release = json.loads(subprocess.check_output(['gh', 'api', f'repos/{FEED_REPO}/releases/tags/{tag}']))
    if release['draft'] or release['tag_name'] != tag or (tag in ('pre-release', ARCHIVE_TAG) and not release['prerelease']):
        raise ValueError(f'Unexpected OpenWrt release for {tag}')
    return {a['name']: a for a in release['assets']}


def dispatch(workflow, request):
    run = os.environ['GITHUB_RUN_ID']
    name = 'nightly' if workflow == 'publish' else workflow
    request.update(run=run, attempt=os.environ['GITHUB_RUN_ATTEMPT'])
    sha = push_json('feed', Path('feed', name + '.json'), request, f'OpenWrt {name} from YumeBox run {run}',
                    branch='ci/' + workflow)
    path = f'repos/{FEED_REPO}/actions/workflows/{workflow}.yml/runs?head_sha={sha}&event=push'
    for _ in range(180):
        sleep(10)
        runs = json.loads(subprocess.check_output(['gh', 'api', path]))['workflow_runs']
        if runs and runs[0]['status'] == 'completed':
            if runs[0]['conclusion'] != 'success':
                raise ValueError('OpenWrt upload failed: ' + runs[0]['html_url'])
            return
    raise TimeoutError(f'OpenWrt upload did not complete for {sha}')


def publish_stable(version):
    tag = 'v' + version['name']
    if (os.environ['GITHUB_REPOSITORY'] != APP_REPO or version['channel'] != 'stable'
            or not re.fullmatch(r'v\d+\.\d+\.\d+', tag)):
        raise ValueError('Expected a stable YumeBox release')
    groups = release_groups(version)
    bundles = {name: digest(Path('publish', name)) for group, names in groups.items()
               if group.startswith('OpenWrt ') and group != 'OpenWrt feed' for name in names}
    feed = {name: digest(Path('publish', name)) for name in groups.get('OpenWrt feed', [])}
    dispatch('archives', dict(tag=tag, files=bundles, feed=feed))
    receipt = []
    for target, expected in [(tag, bundles), ('feed-' + tag, feed)]:
        if not expected:
            continue
        remote = remote_assets(target)
        if {n: a['digest'] for n, a in remote.items()} != {n: 'sha256:' + h for n, h in expected.items()}:
            raise ValueError(f'Invalid remote OpenWrt inventory for {target}')
        receipt.extend(json.dumps(dict(name=n, digest=a['digest'])) + '\n' for n, a in remote.items())
    Path('openwrt-receipt.jsonl').write_text(''.join(receipt), encoding='utf8')
    app = [str(p) for p in sorted(Path('publish').iterdir()) if p.name not in bundles and p.name not in feed]
    Path('app-release-files.txt').write_text('\n'.join(app) + '\n', encoding='utf8')


if __name__ == '__main__':
    publish_stable(json.loads(os.environ['YUME_VERSION']))
