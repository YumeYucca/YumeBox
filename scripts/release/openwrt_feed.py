"""Publish a complete Nightly feed without moving the app's rolling release."""
import argparse
import json
import os
from pathlib import Path
import re
import subprocess
from datetime import datetime, timezone, timedelta

import nightly
from assets import digest, NIGHTLY_TAG
from ci.openwrt_targets import bundle, feed_files, targets
from version import artifact_version


REPO = 'YumeYucca/YumeBox'
CATALOG = Path('gateway/catalogs/openwrt-nightly.json')


def asset_name(name, code):
    # SDK package names already contain the revision and platform.
    if name.endswith(('.apk', '.ipk')):
        return name
    if name.endswith('.adb'):
        target = name.removeprefix('openwrt-').removesuffix('.adb')
        return f'OpenWrt-{target}-{code}.adb'
    return f'OpenWrt-{code}-{name}'


def snapshot_files(manifest):
    version = dict(base=manifest['version'], code=manifest['code'])
    return {asset_name(name, version['code']) for name in feed_files(version)}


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
    if set(artifacts) != expected or any(not re.fullmatch('sha256:[a-f0-9]{64}', d or '') for d in artifacts.values()):
        raise ValueError('Only a complete OpenWrt matrix can replace the signed feed')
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
        return
    if previous['keys'] != manifest['keys'] or not set(previous['targets']) <= set(manifest['targets']):
        raise ValueError('Refusing to change signing keys or drop published targets')
    if previous['code'] > manifest['code']:
        raise ValueError('Refusing to downgrade the OpenWrt Nightly feed')


def commit_catalog(catalog):
    def git(*args):
        subprocess.run(['git', '-C', 'gateway', *args], check=True)
    CATALOG.write_text(json.dumps(catalog, indent=2) + '\n', encoding='utf8')
    git('add', '--', 'catalogs/' + CATALOG.name)
    git('-c', 'user.name=github-actions[bot]', '-c', 'user.email=41898282+github-actions[bot]@users.noreply.github.com',
        'commit', '-m', f"Publish signed OpenWrt Nightly {catalog['code']}")
    # Other channels maintain disjoint files in the same branch.
    git('pull', '--rebase', 'origin', 'main')
    git('push', 'origin', 'HEAD:main')


def publish(version, run_id):
    public = Path('public')
    if {p.name for p in public.iterdir()} != set(feed_files(version)):
        raise ValueError('Unexpected signed feed inventory')
    manifest = json.loads((public / 'feed.json').read_text())
    if (manifest['code'] != version['code'] or manifest['version'] != version['base']
            or manifest['channel'] != 'nightly'):
        raise ValueError('Signed feed version mismatch')
    previous = json.loads(CATALOG.read_text()) if CATALOG.exists() else None
    check_update(previous, manifest)
    release = nightly.find_release()
    builds = nightly.managed_builds(release)
    if release['draft'] or builds.get(nightly.OPENWRT_EXTRA, {}).get('run') != run_id:
        raise ValueError('Expected the full matrix currently published on pre-release')
    remote = nightly.assets(release['id'])
    code = version['code']
    if previous and previous['code'] == code:
        nightly.verify(remote, {asset_name(k, code): v['sha256'] for k, v in previous['assets'].items()})
        print('This feed is already published')
        return
    catalog = dict(manifest, tag=NIGHTLY_TAG, run=run_id, packages={}, assets={})
    if previous:
        catalog['retained'] = dict(version=previous['version'], code=previous['code'])
    stage = Path('upload')
    stage.mkdir()
    expected = {}
    for path in sorted(public.iterdir()):
        name = asset_name(path.name, code)
        sha = digest(path)
        expected[name] = sha
        catalog['assets'][path.name] = dict(size=path.stat().st_size, sha256=sha,
            href=f'https://github.com/{REPO}/releases/download/{NIGHTLY_TAG}/{name}')
        if name in remote:
            nightly.verify(remote, {name: sha})
        else:
            (stage / name).hardlink_to(path)
    if pending := sorted(stage.iterdir()):
        nightly.upload(pending)
    nightly.verify(nightly.assets(release['id']), expected)
    commit_catalog(catalog)
    # Keep the preceding snapshot available through the gateway cache transition.
    if previous and (retired := previous.get('retained')) and retired['code'] < previous['code']:
        if not re.fullmatch(r'\d+\.\d+\.\d+', retired['version']):
            raise ValueError('Invalid retained feed version')
        for name in sorted(snapshot_files(retired) & remote.keys()):
            nightly.delete(remote[name])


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
