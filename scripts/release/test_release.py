"""Exercise the release and updater contracts without credentials or platform builds."""
from contextlib import chdir
import hashlib
import io
import json
import lzma
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
import zipfile
from unittest.mock import patch

import nightly
from assets import (ASSETS, GEO, SIGNATURE_FILES, android_manifest, apk_name, check_files, checksums,
                    digest, groups, release_files, release_tag, verification_files, verify_apk)
from manifests import render
from download_index import catalog
from plan import check_stable_upgrade, report, verify_draft
from version import ROOT, ci_version, resolve
from yumebot import deliveries, main as notify, send
from ci.build_scope import build_scope


class ReleaseTest(unittest.TestCase):
    def test_versions(self):
        local = resolve()
        desktop = json.loads((ROOT / 'desktop/mygo.json').read_text(encoding='utf8'))
        self.assertEqual((desktop['version'], desktop['versionName'], desktop['versionCode']),
                         (local['base'], local['name'], local['code']))
        versions = [ci_version(channel, 123, '0123456789') for channel in ('nightly', 'stable')]
        self.assertEqual([v['name'] for v in versions], [local['base'] + '-n.01234567', local['base']])
        self.assertEqual([v['code'] for v in versions], [local['code'] + 369, local['code'] + 371])
        self.assertLess(versions[-1]['code'], ci_version('nightly', 124, 'abcdef01')['code'])
        with self.assertRaises(ValueError):
            ci_version('stable', 65535)

    def test_stable_upgrade_requires_a_newer_package_version(self):
        version = dict(base='1.10.0', code=7000)
        check_stable_upgrade(version, 'v1.9.9')
        check_stable_upgrade(version, 'v1.9.9', 6999)
        for tag, code in [('v1.10.0', 6999), ('v1.11.0', 6999), ('v1.11.0', None),
                          ('v1.9.9', 7000), ('v1.9.9', 7001), ('pre-release', None)]:
            with self.subTest(tag=tag, code=code), self.assertRaises(ValueError):
                check_stable_upgrade(version, tag, code)

    def test_website_catalog_keeps_packages_not_repository_metadata(self):
        version = ci_version('stable', 123)
        release = dict(tag_name=release_tag(version), draft=False, prerelease=False)
        with patch.dict(os.environ, OPENWRT_FEED='true'):
            remote = {name: dict(size=123) for name in release_files(version) + SIGNATURE_FILES}
        result = catalog(release, remote)
        self.assertTrue(result['checksums'])
        self.assertEqual(len(result['files']), 102)
        self.assertIn(f"YumeBox-wrt-SNAPSHOT-aarch64_generic-v{version['name']}.tar.gz", result['files'])
        self.assertNotIn('latest.json', result['files'])
        self.assertNotIn('install.sh', result['files'])
        with self.assertRaises(ValueError):
            catalog(dict(release, draft=True), remote)

    def test_public_inventory(self):
        for feed, total in [('false', 106), ('true', 257)]:
            with self.subTest(feed=feed), patch.dict(os.environ, OPENWRT_FEED=feed):
                v = ci_version('stable', 123)
                names = release_files(v)
                self.assertEqual(len(set(names + SIGNATURE_FILES)), total)
                preview = report(v)
                self.assertIn(f'{total} assets', preview)
                notes = report(v, links=True)
                self.assertIn(f'(https://yumebox.yumeyuka.moe/download?channel=stable&tag={release_tag(v)})', notes)
                self.assertIn(f'(https://yumebox.yumeyuka.moe/en/download?channel=stable&tag={release_tag(v)})', notes)
                self.assertIn('(https://yumebox.yumeyuka.moe/introduction)', notes)
                self.assertIn('(https://yumebox.yumeyuka.moe/en/introduction)', notes)
                for name in names + SIGNATURE_FILES:
                    self.assertIn(f'\n{name}\n', preview)
                    if name.startswith('YumeBox-'):
                        self.assertIn('-v' + v['name'] + '.', name)
                    if name in SIGNATURE_FILES:
                        self.assertIn(f'/download/{release_tag(v)}/{name})', notes)
                    else:
                        self.assertNotIn(name, notes)
                with tempfile.TemporaryDirectory() as tmp:
                    directory = Path(tmp)
                    for name in names:
                        (directory / name).write_bytes(b'package')
                    check_files(directory, names)
                    sums = directory / 'SHA256SUMS'
                    checksums(directory, names, sums)
                    for name in SIGNATURE_FILES[1:]:
                        (directory / name).write_bytes(b'fixture')
                    draft = [dict(name=n, digest='sha256:' + digest(directory / n)) for n in names + SIGNATURE_FILES]
                    self.assertEqual(verify_draft(directory, v, draft), sum(p.stat().st_size for p in directory.iterdir()))
                    for invalid in (draft[:-1], draft + draft[:1], [*draft[:-1], dict(draft[-1], digest='bad')]):
                        with self.assertRaises(ValueError):
                            verify_draft(directory, v, invalid)
                    output = directory / 'distribution'
                    render(v, sums, output, build_aur=True)
                    scoop = json.loads((output / 'yumebox.json').read_text())
                    self.assertTrue(scoop['architecture']['64bit']['url'].endswith(f"/YumeBox-win-amd64-v{v['name']}.zip"))

    def test_geo_payload(self):
        v = ci_version('stable', 123)
        pins = {name: hashlib.sha256(name.encode()).hexdigest() for name in GEO.values()}
        with tempfile.TemporaryDirectory() as tmp, patch.dict(ASSETS, pins):
            path = Path(tmp) / apk_name(v)
            for failure in ('missing', 'corrupt', None):
                with zipfile.ZipFile(path, 'w') as apk:
                    for lib in ('libmihomo.so', 'libpreview.so'):
                        apk.writestr('lib/arm64-v8a/' + lib, b'fixture')
                    for asset, source in GEO.items():
                        if source == 'geosite.dat' and failure == 'missing':
                            continue
                        data = b'wrong' if failure == 'corrupt' else source.encode()
                        apk.writestr(asset, lzma.compress(data, preset=0))
                info = dict(versionName=v['name'], versionCode=v['code'], variant='release',
                            signed=True, kernelChannel='alpha', sha256=digest(path))
                path.with_suffix('.apk.json').write_text(json.dumps(info))
                if failure:
                    with self.assertRaises(ValueError):
                        verify_apk(path, v, 'release')
                else:
                    verify_apk(path, v, 'release')

    def test_nightly_scopes(self):
        sha = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, env=os.environ.copy(), text=True).strip()
        v = ci_version('nightly', 123, sha)
        for scope, total in [('android', 3), ('desktop', 30), ('pages', 12), ('all', 32)]:
            with self.subTest(scope=scope), tempfile.TemporaryDirectory() as tmp:
                folder = Path(tmp) / 'publish'
                folder.mkdir()
                names = release_files(v, scope)
                tag = release_tag(v)
                self.assertEqual(tag, 'pre-release')
                preview = report(v, scope=scope)
                self.assertIn(f'{total} assets', preview)
                for name in names:
                    self.assertIn(f'\n{name}\n', preview)
                notes = report(v, scope=scope, links=True)
                self.assertIn('(https://yumebox.yumeyuka.moe/download?channel=nightly)', notes)
                self.assertIn('(https://yumebox.yumeyuka.moe/en/download?channel=nightly)', notes)
                self.assertIn(f'/download/{tag}/SHA256SUMS)', notes)
                for name in names:
                    self.assertNotIn(name, notes)
                self.assertEqual('latest.json' in names, scope in ('android', 'all'))
                for name in names:
                    if name != 'latest.json':
                        (folder / name).write_bytes(b'fixture')
                env = dict(os.environ, YUME_VERSION=json.dumps(v), GITHUB_REPOSITORY='test/YumeBox',
                           GITHUB_SHA=sha, BUILD_SCOPE=scope, OPENWRT_FEED='true')
                subprocess.run([sys.executable, '-B', ROOT / 'scripts/release/assets.py', 'release'],
                               env=env, cwd=tmp, check=True)
                files = names + verification_files(v)
                self.assertEqual(len(files), total)
                draft = [dict(name=n, digest='sha256:' + digest(folder / n)) for n in files]
                verify_draft(folder, v, draft, scope)
                if 'latest.json' in names:
                    self.assertIn('  latest.json\n', (folder / 'SHA256SUMS').read_text())
                    manifest = json.loads((folder / 'latest.json').read_text(encoding='utf8'))
                    self.assertEqual(manifest['packages'][0]['sha256'], digest(folder / apk_name(v)))
                    self.assertEqual(manifest['releaseUrl'], 'https://github.com/test/YumeBox/releases/tag/pre-release')
                    self.assertEqual(manifest['packages'][0]['downloadUrl'],
                                     f'https://github.com/test/YumeBox/releases/download/pre-release/{apk_name(v)}')
        with self.assertRaises(ValueError):
            release_files(ci_version('pr', 123, '12345678'))

    @patch.dict(os.environ, GITHUB_REPOSITORY='YumeYucca/YumeBox', BOT_TOKEN='test', CHAT_ID='test')
    def test_delivery(self):
        for channel in ('nightly', 'stable'):
            v = ci_version(channel, 123, '12345678')
            with tempfile.TemporaryDirectory() as tmp:
                folder = Path(tmp) / 'publish'
                folder.mkdir()
                name = f"YumeBox-android-v{v['name']}.apk"
                self.assertEqual(groups(v)['Android'], [name])
                (folder / name).write_bytes(b'fixture')
                manifest = android_manifest(folder, v, 'all', 'test/YumeBox', '12345678', 'notes')
                package, = manifest['packages']
                self.assertEqual(package['fileName'], name)
                self.assertNotIn('geoBundled', package)
                tag = release_tag(v)
                self.assertEqual(manifest['channel'], channel)
                self.assertEqual(package['downloadUrl'], f'https://github.com/test/YumeBox/releases/download/{tag}/{name}')
                android = deliveries(folder, v, 'android')
                self.assertEqual(android, {'Android': {'document': (folder / name).resolve().as_uri()}})
                with patch('yumebot.urllib.request.urlopen', return_value=io.BytesIO(
                        b'{"ok":true,"result":{"message_id":1}}')) as post:
                    receipt = Path(tmp) / 'receipt'
                    send(android['Android'], receipt)
                    self.assertTrue(post.call_args.args[0].full_url.endswith('/sendDocument'))
                    self.assertEqual(receipt.read_text(), 'sent')
                desktop = [f"YumeBox-{platform}-{arch}-v{v['name']}.{ext}"
                           for platform, ext in [('win', 'exe'), ('linux', 'AppImage'), ('macos', 'dmg')]
                           for arch in ('amd64', 'arm64')]
                for scope in ('android', 'desktop', 'all'):
                    work = Path(tmp) / scope
                    publish = work / 'publish'
                    publish.mkdir(parents=True)
                    expected = []
                    if scope != 'desktop':
                        (publish / name).write_bytes(b'fixture')
                        expected.append({'document': (publish / name).resolve().as_uri()})
                    if scope != 'android':
                        for filename in desktop:
                            (publish / filename).write_bytes(b'fixture')
                        expected.append({'media': [{'type': 'document', 'media': (publish / f).resolve().as_uri()}
                                                   for f in desktop]})
                    with (self.subTest(channel=channel, scope=scope), chdir(work),
                          patch.dict(os.environ, YUME_VERSION=json.dumps(v), BUILD_SCOPE=scope, GITHUB_RUN_ID='1'),
                          patch('yumebot.send') as post, patch('yumebot.time.sleep')):
                        notify()
                        self.assertEqual([call.args[0] for call in post.call_args_list], expected)


class RollingNightlyTest(unittest.TestCase):
    """Exercise publishing, including failed swaps, without access to a GitHub repository."""

    def setUp(self):
        self.release = dict(id=7, tag_name='pre-release', draft=True, prerelease=True, body=nightly.MARKER + '{} -->')
        self.files = {}
        self.tag = ''
        self.fail_swap = False
        self.enterContext(patch.object(nightly, 'find_release', lambda: self.release.copy()))
        self.enterContext(patch.object(nightly, 'api', self.api))
        self.enterContext(patch.object(nightly, 'upload', self.upload))
        self.enterContext(patch.object(nightly, 'assets', self.assets))
        self.enterContext(patch.object(subprocess, 'check_output', lambda args: self.files['latest.json']))

    def assets(self, release_id):
        return {name: dict(id=name, size=len(data), digest='sha256:' + hashlib.sha256(data).hexdigest())
                for name, data in self.files.items()}

    def upload(self, paths):
        for path in paths:
            self.assertNotIn(path.name, self.files)
            self.files[path.name] = path.read_bytes()

    def api(self, path, method='GET', **fields):
        if path.startswith('releases/assets/'):
            name = path.split('/')[-1]
            if method == 'DELETE':
                del self.files[name]
            else:
                if self.fail_swap and name == 'latest.json.next':
                    raise OSError('manifest rename failed')
                self.assertNotIn(fields['name'], self.files)
                self.files[fields['name']] = self.files.pop(name)
        elif path == 'releases/7':
            self.release.update(fields)
            return self.release.copy()
        elif path == 'git/ref/tags/pre-release':
            return {'object': {'sha': self.tag}}
        elif path == 'git/refs/tags/pre-release':
            self.tag = fields['sha']
        else:
            self.fail(path)

    def roll(self, count, scope, run=None):
        commit = f'{count:08x}' + '0' * 32
        v = ci_version('nightly', count, commit)
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, GITHUB_RUN_ID=str(run or count),
                                                             GITHUB_STEP_SUMMARY=os.devnull):
            folder = Path(tmp)
            names = release_files(v, scope)
            for name in names:
                if name != 'latest.json':
                    (folder / name).write_bytes(name.encode())
            if 'latest.json' in names:
                manifest = android_manifest(folder, v, scope, 'owner/repo', commit, '')
                (folder / 'latest.json').write_text(json.dumps(manifest))
            checksums(folder, names, folder / 'SHA256SUMS')
            notify = nightly.publish(folder, v, scope, commit, 'owner/repo')
        expected = {name: hashlib.sha256(data).hexdigest() for name, data in self.files.items() if name != 'SHA256SUMS'}
        self.assertEqual({name: sha for sha, name in (line.split('  ') for line in
                          self.files['SHA256SUMS'].decode().splitlines())}, expected)
        self.assertFalse(self.release['draft'])
        self.assertTrue(self.release['prerelease'])
        self.assertEqual(self.release['make_latest'], 'false')
        visible, _ = self.release['body'].split(nightly.MARKER)
        self.assertIn('(https://yumebox.yumeyuka.moe/download?channel=nightly)', visible)
        self.assertIn('(https://yumebox.yumeyuka.moe/en/download?channel=nightly)', visible)
        downloads = [link.split(')', 1)[0] for link in visible.split('/download/pre-release/')[1:]]
        self.assertCountEqual(downloads, ['SHA256SUMS', 'latest.json'])
        builds = nightly.managed_builds(self.release)
        self.assertEqual({name: sha for build in builds.values() for name, sha in build['files'].items()}, expected)
        if 'latest.json' in self.files:
            package, = json.loads(self.files['latest.json'])['packages']
            self.assertEqual(expected[package['fileName']], package['sha256'])
        return notify

    @patch.dict(os.environ, GITHUB_REPOSITORY='YumeYucca/YumeBox')
    def test_nightly_scope_requires_complete_downloads(self):
        push = dict(before='a' * 40, after='b' * 40)
        pr = dict(pull_request=dict(base=dict(sha=push['before']), head=dict(sha=push['after'])))

        def scope(path, event='push'):
            diff = subprocess.CompletedProcess([], 0, path.encode() + b'\0')
            with patch.object(subprocess, 'run', return_value=diff):
                return build_scope(event, pr if event == 'pull_request' else push)

        with patch.object(nightly, 'find_release', return_value=None):
            self.assertEqual(scope('desktop/pages/router.go'), 'all')
            with self.assertRaisesRegex(ValueError, 'First Nightly'):
                self.roll(1, 'pages')
        self.assertEqual(scope('android/app/build.gradle.kts'), 'all')
        self.assertEqual(scope('desktop/pages/router.go', 'pull_request'), 'pages')
        self.assertEqual(scope('docs/help.md'), 'none')
        with patch.dict(os.environ, GITHUB_REPOSITORY='fork/YumeBox'):
            self.assertEqual(scope('desktop/pages/router.go'), 'pages')
        with self.assertRaisesRegex(ValueError, 'inventory changed'):
            self.roll(1, 'pages')
        self.assertTrue(self.release['draft'])
        self.assertFalse(self.files)

        self.roll(2, 'all')
        self.roll(3, 'android')
        self.roll(4, 'pages')
        self.assertEqual(scope('desktop/pages/router.go'), 'pages')
        self.assertEqual(scope('android/app/build.gradle.kts'), 'android')
        self.assertEqual(scope('desktop/internal/dashboard/tabs.go'), 'desktop')
        self.assertEqual(build_scope('schedule', {}), 'all')
        self.assertEqual(build_scope('workflow_dispatch', {}), 'all')
        for name in list(self.files):
            with self.subTest(missing=name):
                data = self.files.pop(name)
                self.assertEqual(scope('desktop/pages/router.go'), 'all')
                self.files[name] = data

    def test_fill_partial_nightly_and_repair_missing_assets(self):
        self.roll(1, 'all')
        # A legacy pages-only publication has a valid checksum but no installers.
        pages = {'pages': nightly.managed_builds(self.release)['pages']}
        self.release['body'] = nightly.notes('owner/repo', pages)
        expected, sums = nightly.inventory(pages)
        self.files = {n: self.files[n] for n in expected}
        self.files['SHA256SUMS'] = sums
        self.assertFalse(nightly.ready_for_increment())
        self.assertEqual(self.roll(2, 'all'), 'all')
        self.assertTrue(nightly.ready_for_increment())
        self.assertEqual(len(self.files), 32)
        del self.files['latest.json'], self.files['SHA256SUMS']
        del self.files[next(n for n in self.files if n.endswith('.apk'))]
        self.assertEqual(self.roll(3, 'all'), 'all')
        self.assertTrue(nightly.ready_for_increment())
        original = self.files.copy()
        del self.files['SHA256SUMS']
        del self.files[next(n for n in self.files if n.endswith('.dmg'))]
        self.assertEqual(self.roll(3, 'all', run=4), '')
        self.assertEqual(self.files, original)

    def test_partial_builds_and_late_arrivals(self):
        self.assertEqual(self.roll(11, 'all'), 'all')
        self.assertEqual(self.roll(14, 'android'), 'android')
        android = self.files['latest.json']
        self.assertEqual(self.roll(13, 'all'), 'desktop')
        self.assertEqual(self.files['latest.json'], android)
        self.assertEqual(self.tag[:8], '0000000e')
        self.assertEqual(self.roll(16, 'pages'), '')
        self.assertEqual(self.roll(15, 'desktop'), 'desktop')
        self.assertEqual(len(self.files), 33)
        self.assertEqual(self.files['latest.json'], android)
        self.assertIn('-n.00000010.zip', next(n for n in self.files if n.startswith('YumeBox-web-')))
        self.assertIn('-n.0000000f.exe', next(n for n in self.files if n.endswith('.exe')))
        builds = nightly.managed_builds(self.release)
        self.assertEqual(builds['android']['sha'][:8], '0000000e')
        self.assertEqual(builds['desktop']['sha'][:8], '0000000f')
        self.assertEqual(builds['pages']['sha'][:8], '00000010')
        self.assertIn(json.loads(android)['packages'][0]['fileName'], builds['android']['files'])
        self.assertIn('YumeBox-wrt-25.12-aarch64_cortex-a53-v' + resolve()['base'] + '-n.00000010.tar.gz',
                      builds['pages']['files'])
        previous = self.files.copy()
        self.assertEqual(self.roll(11, 'all', run=17), '')
        self.assertEqual(self.roll(16, 'pages', run=18), '')
        self.assertEqual(self.files, previous)

    def test_previous_apk_survives_until_the_next_android_roll(self):
        self.roll(1, 'all')
        first = json.loads(self.files['latest.json'])['packages'][0]['fileName']
        original = self.files[first]
        self.assertEqual(self.roll(2, 'android'), 'android')
        second = json.loads(self.files['latest.json'])['packages'][0]['fileName']
        builds = nightly.managed_builds(self.release)
        self.assertEqual(set(builds['android']['files']), {second, 'latest.json'})
        self.assertEqual(set(builds['previous_android']['files']), {first})
        remote = self.assets(self.release['id'])
        remote['YumeBox-android-v1.1.0-n.12345678.apk'] = dict(size=42)
        packages = catalog(self.release, remote)['files']
        self.assertEqual([name for name in packages if name.endswith('.apk')], [second])
        self.assertEqual(packages[second], len(self.files[second]))
        remote[second]['digest'] = 'sha256:' + '0' * 64
        with self.assertRaises(ValueError):
            catalog(self.release, remote)
        visible, _ = self.release['body'].split(nightly.MARKER)
        self.assertNotIn(first, visible)
        self.assertNotIn(second, visible)
        self.roll(3, 'desktop')
        self.assertEqual(self.roll(1, 'android'), '')
        self.assertEqual(self.files[first], original)
        self.assertEqual(self.roll(4, 'all'), 'all')
        self.assertNotIn(first, self.files)
        self.assertIn(second, self.files)
        self.assertEqual(sum(n.endswith('.apk') for n in self.files), 2)

    def test_failed_manifest_swap_restores_downloads_and_can_retry(self):
        self.roll(20, 'all')
        previous = self.files.copy()
        self.fail_swap = True
        with self.assertRaisesRegex(OSError, 'rename failed'):
            self.roll(21, 'android')
        self.assertEqual(self.files, previous)
        self.fail_swap = False
        self.assertEqual(self.roll(21, 'android'), 'android')
        self.assertNotEqual(self.files['latest.json'], previous['latest.json'])
        self.assertEqual(self.roll(21, 'android', run=22), '')

    def test_refuses_foreign_release_or_corrupt_retained_package(self):
        self.roll(30, 'all')
        before = self.files.copy()
        self.release['prerelease'] = False
        with self.assertRaises(ValueError):
            self.roll(31, 'desktop')
        self.assertEqual(self.files, before)
        self.release['prerelease'] = True
        self.files[next(n for n in self.files if n.endswith('.apk'))] = b'corrupt'
        with self.assertRaisesRegex(ValueError, 'corrupt'):
            self.roll(31, 'pages')
        self.assertEqual(self.files['latest.json'], before['latest.json'])
        with self.assertRaisesRegex(ValueError, 'corrupt'):
            self.roll(32, 'all')


if __name__ == '__main__':
    unittest.main()
