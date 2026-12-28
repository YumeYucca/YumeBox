"""Publish full and quick OpenWrt indexes without moving the app's rolling release."""
import argparse
import json
import os
from pathlib import Path
import re
import subprocess
from datetime import datetime, timezone, timedelta
from time import sleep

import nightly
from assets import digest, NIGHTLY_TAG
from ci.openwrt_targets import bundle, feed_files, targets
from version import artifact_version


REPO = 'YumeYucca/YumeBox'
FEED_REPO = 'YumeYucca/YumeBox-OpenWrt'
CATALOG = Path('gateway/catalogs/openwrt-nightly.json')


def asset_name(name, code, quick=False):
    # SDK package names already contain the revision and platform.
    if name.endswith(('.apk', '.ipk')):
        return name
    if name.endswith('.adb'):
        target = name.removeprefix('openwrt-').removesuffix('.adb')
        return f'OpenWrt-{target}-{code}.adb'
    prefix = 'OpenWrt-common' if quick else 'OpenWrt'
    return f'{prefix}-{code}-{name}'


def snapshot_files(manifest):
    quick = bool(manifest.get('updated') or manifest.get('quick'))
    version = dict(base=manifest['version'], code=manifest['code'], quick=quick)
    return {asset_name(name, version['code'], quick) for name in feed_files(version)}


def source_version(run, artifacts, current_run):
    if (run['repository']['full_name'] != REPO or run['head_repository']['full_name'] != REPO
            or run['head_branch'] != 'Moe' or run['path'] != '.github/workflows/ci-channel.yml'
            or run['event'] not in ('push', 'schedule', 'workflow_dispatch')
            or (run['conclusion'] != 'success' and str(run['id']) != current_run)):
        raise ValueError('Expected a trusted Moe Nightly build')
    day = datetime.fromisoformat(run['created_at']).astimezone(timezone(timedelta(hours=8))).strftime('%y%m%d')
    sample = next(iter(artifacts), '')
    stamp = re.search(r'-v(\d+\.\d+\.\d+)-(\d{6})\.(\d{1,5})\.tar\.gz$', sample)
    if not stamp or stamp[2] != day:
        raise ValueError('Expected dated OpenWrt packages from the requested build')
    version = dict(channel='nightly', base=stamp[1], build_date=day, code=int(stamp[3]))
    expected = {bundle(row, artifact_version(version)) for row in targets()}
    if set(artifacts) != expected:
        version['quick'] = True
        expected = {bundle(row, artifact_version(version)) for row in targets(full=False)}
    if set(artifacts) != expected or any(not re.fullmatch('sha256:[a-f0-9]{64}', d or '') for d in artifacts.values()):
        raise ValueError('Expected an entire quick or full OpenWrt matrix')
    return version


def source(run_id):
    if not re.fullmatch('[1-9][0-9]*', run_id):
        raise ValueError('Expected a numeric Nightly run ID')
    path = 'actions/runs/' + run_id
    run = nightly.api(path)
    pages = subprocess.check_output(['gh', 'api', '--paginate', '--slurp',
                                     f'repos/{REPO}/{path}/artifacts?per_page=100'])
    artifacts = {}
    for page in json.loads(pages):
        for item in page['artifacts']:
            name = item['name']
            if name.startswith('YumeBox-openwrt-'):
                if item['expired'] or name in artifacts:
                    raise ValueError(f'Expired or duplicate artifact: {name}')
                artifacts[name] = item['digest']
    return source_version(run, artifacts, os.environ['GITHUB_RUN_ID']), artifacts


def check_update(previous, manifest):
    if not previous:
        if manifest.get('updated'):
            raise ValueError('Publish a full feed before the first quick update')
        return
    if previous['keys'] != manifest['keys'] or not set(previous['targets']) <= set(manifest['targets']):
        raise ValueError('Refusing to change signing keys or drop published targets')
    baseline = previous.get('common', previous) if manifest.get('updated') else previous
    if baseline['code'] > manifest['code']:
        raise ValueError('Refusing to downgrade the OpenWrt Nightly feed')


def merge_catalog(previous, incoming):
    """Keep the full feed as the fallback for every target outside the quick matrix."""
    check_update(previous, incoming)
    if not previous:
        return incoming
    common = previous.get('common')
    if incoming.get('updated'):
        result = dict(previous, common=incoming)
        replaced = [common] if common else []
    else:
        result = dict(incoming)
        replaced = [previous]
        if common:
            if common['code'] > incoming['code']:
                result['common'] = common
            else:
                replaced.append(common)
    result['retained'] = [dict(version=s['version'], code=s['code'], quick=bool(s.get('updated')))
                          for s in replaced]
    return result


def active_files(catalog):
    files = {}
    for group in [catalog, catalog.get('common')]:
        if group:
            for name, entry in group['assets'].items():
                key = asset_name(name, group['code'], bool(group.get('updated')))
                files[key] = entry['sha256']
    return files


def push_json(root, path, data, message):
    def git(*args):
        subprocess.run(['git', '-C', root, *args], check=True)
    path.write_text(json.dumps(data, indent=2) + '\n', encoding='utf8')
    git('add', '--', path.relative_to(root))
    git('-c', 'user.name=github-actions[bot]', '-c', 'user.email=41898282+github-actions[bot]@users.noreply.github.com',
        'commit', '-m', message)
    # Other channels maintain disjoint files in the same branch.
    git('pull', '--rebase', 'origin', 'main')
    git('push', 'origin', 'HEAD:main')
    return subprocess.check_output(['git', '-C', root, 'rev-parse', 'HEAD'], text=True).strip()


def commit_catalog(catalog):
    push_json('gateway', CATALOG, catalog, f"Publish signed OpenWrt Nightly {catalog.get('common', catalog)['code']}")


def feed_assets():
    path = f'repos/{FEED_REPO}/releases/tags/{NIGHTLY_TAG}'
    release = json.loads(subprocess.check_output(['gh', 'api', path]))
    if release['draft'] or not release['prerelease']:
        raise ValueError('Expected a published OpenWrt Nightly')
    return {a['name']: a for a in release['assets']}


def request_upload(request):
    # The destination workflow has its own contents:write token. Only metadata travels via Git.
    run = os.environ['GITHUB_RUN_ID']
    artifacts = nightly.api(f'actions/runs/{run}/artifacts?name=openwrt-feed&per_page=100')['artifacts']
    artifact, = [item for item in artifacts if item['name'] == 'openwrt-feed' and not item['expired']]
    request.update(run=run, attempt=os.environ['GITHUB_RUN_ATTEMPT'], artifact=artifact['id'])
    sha = push_json('feed', Path('feed/nightly.json'), request, f'Request signed Nightly feed from {run}')
    path = f'repos/{FEED_REPO}/actions/workflows/publish.yml/runs?head_sha={sha}&event=push'
    for _ in range(180):
        sleep(10)
        runs = json.loads(subprocess.check_output(['gh', 'api', path]))['workflow_runs']
        if runs and runs[0]['status'] == 'completed':
            if runs[0]['conclusion'] != 'success':
                raise ValueError('OpenWrt upload failed: ' + runs[0]['html_url'])
            return
    raise TimeoutError(f'OpenWrt upload did not complete for {sha}')


def publish(version, run_id):
    public = Path('public')
    if {p.name for p in public.iterdir()} != set(feed_files(version)):
        raise ValueError('Unexpected signed feed inventory')
    manifest = json.loads((public / 'feed.json').read_text())
    quick = version.get('quick', False)
    updated = [f"{r['branch']}/{r['arch']}" for r in targets(full=False)] if quick else []
    if (manifest['code'] != version['code'] or manifest['version'] != version['base']
            or manifest['channel'] != 'nightly' or manifest.get('updated', []) != updated):
        raise ValueError('Signed feed version mismatch')
    previous = json.loads(CATALOG.read_text()) if CATALOG.exists() else None
    check_update(previous, manifest)
    release = nightly.find_release()
    builds = nightly.managed_builds(release)
    group = 'pages' if quick else nightly.OPENWRT_EXTRA
    code = version['code']
    baseline = previous.get('common', previous) if quick else previous
    # Scheduled rebuilds of the same commit keep the original release run ID.
    # Verify the live feed without accepting any files from the new run.
    published = baseline and baseline['code'] == code and baseline['version'] == version['base']
    build = builds.get(group, {})
    if release['draft'] or build.get('code') != code or (not published and build.get('run') != run_id):
        raise ValueError('Expected the selected matrix currently published on pre-release')
    if published:
        nightly.verify(feed_assets(), active_files(previous))
        print('This feed is already published')
        return
    catalog = dict(manifest, tag=NIGHTLY_TAG, run=run_id, packages={}, assets={})
    sources = {}
    for path in sorted(public.iterdir()):
        name = asset_name(path.name, code, quick)
        sources[name] = path.name
        catalog['assets'][path.name] = dict(size=path.stat().st_size, sha256=digest(path),
            href=f'https://github.com/{FEED_REPO}/releases/download/{NIGHTLY_TAG}/{name}')
    catalog = merge_catalog(previous, catalog)
    expected = active_files(catalog)
    # Keep the preceding snapshot available through the gateway cache transition.
    snapshots = previous.get('retained', []) if previous else []
    protected = set(expected) | (set(active_files(previous)) if previous else set())
    retire = set()
    for retired in ([snapshots] if isinstance(snapshots, dict) else snapshots):
        if not re.fullmatch(r'\d+\.\d+\.\d+', retired['version']):
            raise ValueError('Invalid retained feed version')
        retire.update(snapshot_files(retired) - protected)
    request_upload(dict(sources=sources, files=expected, retire=sorted(retire)))
    nightly.verify(feed_assets(), expected)
    commit_catalog(catalog)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('action', choices=('plan', 'verify', 'publish'))
    action = parser.parse_args().action
    run_id = os.environ['SOURCE_RUN']
    if action == 'publish':
        publish(json.loads(os.environ['YUME_VERSION']), run_id)
        return
    version, artifacts = source(run_id)
    if action == 'plan':
        with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf8') as out:
            print('version=' + json.dumps(version), file=out)
            print('run=' + run_id, file=out)
    else:
        if version != json.loads(os.environ['YUME_VERSION']):
            raise ValueError('Nightly source changed during signing')
        for name, sha in artifacts.items():
            if 'sha256:' + digest(Path('bundles') / name) != sha:
                raise ValueError(f'Artifact digest mismatch: {name}')


if __name__ == '__main__':
    main()
