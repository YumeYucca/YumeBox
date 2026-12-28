"""Publish full and quick OpenWrt indexes without moving the app's rolling release."""
import argparse
import json
import os
from pathlib import Path
import re
import subprocess
from datetime import datetime, timezone, timedelta

import nightly
from openwrt_dispatch import FEED_REPO, dispatch, push_json, remote_assets
from assets import digest, NIGHTLY_TAG
from ci.openwrt_targets import KERNEL_PACKAGE, SERIES, bundle, feed_files, targets


REPO = 'YumeYucca/YumeBox'
CATALOG = Path('gateway/catalogs/openwrt-nightly.json')


def legacy_targets():
    """Reconstruct the full feed published before the Nikki matrix transition."""
    yield from (row for row in targets() if row['arch'] != 'mips64_octeonplus')
    for series, branch in SERIES.items():
        for arch in ('i386_pentium-mmx', 'arm_arm926ej-s', 'arm_xscale', 'arm_cortex-a7',
                     'arm_arm1176jzf-s_vfp', 'arm_cortex-a7_vfpv4'):
            yield dict(series=series, branch=branch, arch=arch)


def target_paths(rows):
    return {f"{r['branch']}/{r['arch']}" for r in rows}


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
    rows = legacy_targets() if manifest.get('legacy') and not quick else None
    names = feed_files(version, rows=rows)
    # Retained records written before the package rename have no kernel marker.
    if not manifest.get('kernel'):
        names = (name.replace(KERNEL_PACKAGE, 'yumebox-mihomo-alpha', 1) for name in names)
    return {asset_name(name, version['code'], quick) for name in names}


def source_base(sha):
    # Manual signing can target an earlier run, even after a product version bump.
    if not re.fullmatch('[0-9a-f]{40}', sha):
        raise ValueError('Invalid Nightly source commit')
    properties = subprocess.check_output(['gh', 'api', '-H', 'Accept: application/vnd.github.raw+json',
                                          f'repos/{REPO}/contents/product.properties?ref={sha}'], text=True)
    base, = re.findall(r'^project\.version\.name=(\d+\.\d+\.\d+)$', properties, re.MULTILINE)
    return base


def source_version(run, artifacts, current_run):
    if (run['repository']['full_name'] != REPO or run['head_repository']['full_name'] != REPO
            or run['head_branch'] != 'Moe' or run['path'] != '.github/workflows/ci-channel.yml'
            or run['event'] not in ('push', 'schedule', 'workflow_dispatch')
            or (run['conclusion'] != 'success' and str(run['id']) != current_run)):
        raise ValueError('Expected a trusted Moe Nightly build')
    day = datetime.fromisoformat(run['created_at']).astimezone(timezone(timedelta(hours=8))).strftime('%y%m%d')
    sample = next(iter(artifacts), '')
    stamp = re.search(r'-(\d{6})\.(\d{1,5})\.tar\.gz$', sample)
    if not stamp or stamp[1] != day:
        raise ValueError('Expected dated OpenWrt packages from the requested build')
    version = dict(channel='nightly', base=source_base(run['head_sha']), build_date=day, code=int(stamp[2]))
    if re.search(r'-v\d+\.\d+\.\d+-', sample):
        version['legacy_bundle'] = True
    if len(artifacts) == len(list(targets(full=False))):
        version['quick'] = True
    if (artifacts.keys() != source_names(version).keys()
            or any(not re.fullmatch('sha256:[a-f0-9]{64}', d or '') for d in artifacts.values())):
        raise ValueError('Expected an entire quick or full OpenWrt matrix')
    return version


def source_names(version):
    """Map a complete source run to the current archive names before assembly."""
    names = {}
    for row in targets(full=not version.get('quick')):
        name = bundle(row, version)
        source = name
        if version.get('legacy_bundle'):
            source = (f"YumeBox-openwrt-{row['series']}-{row['arch']}-v{version['base']}-"
                      f"{version['build_date']}.{version['code']}.tar.gz")
        names[source] = name
    return names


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
    old, new = set(previous['targets']), set(manifest['targets'])
    migration = (not manifest.get('updated') and old == target_paths(legacy_targets())
                 and new == target_paths(targets()))
    if previous['keys'] != manifest['keys'] or (not old <= new and not migration):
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
    result['retained'] = []
    for snapshot in replaced:
        retained = dict(version=snapshot['version'], code=snapshot['code'], quick=bool(snapshot.get('updated')))
        if snapshot.get('kernel') == KERNEL_PACKAGE:
            retained['kernel'] = KERNEL_PACKAGE
        if not retained['quick'] and set(snapshot['targets']) == target_paths(legacy_targets()):
            retained['legacy'] = True
        result['retained'].append(retained)
    return result


def active_files(catalog):
    files = {}
    for group in [catalog, catalog.get('common')]:
        if group:
            for name, entry in group['assets'].items():
                key = asset_name(name, group['code'], bool(group.get('updated')))
                files[key] = entry['sha256']
    return files


def commit_catalog(catalog):
    push_json('gateway', CATALOG, catalog, f"Publish signed OpenWrt Nightly {catalog.get('common', catalog)['code']}")


def feed_assets():
    return remote_assets(NIGHTLY_TAG)


def request_upload(request):
    # The destination workflow has its own contents:write token. Only metadata travels via Git.
    run = os.environ['GITHUB_RUN_ID']
    artifacts = nightly.api(f'actions/runs/{run}/artifacts?name=openwrt-feed&per_page=100')['artifacts']
    artifact, = [item for item in artifacts if item['name'] == 'openwrt-feed' and not item['expired']]
    dispatch('publish', dict(request, artifact=artifact['id']))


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
        if version.get('legacy_bundle'):
            for old, new in source_names(version).items():
                (Path('bundles') / old).rename(Path('bundles') / new)


if __name__ == '__main__':
    main()
