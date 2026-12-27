"""Exercise the release and updater contracts without credentials or platform builds."""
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

from assets import (ASSETS, GEO, SIGNATURE_FILES, android_manifest, apk_name, check_files, checksums,
                    digest, groups, release_files, release_tag, verification_files, verify_apk)
from manifests import render
from plan import report, verify_draft
from version import ROOT, ci_version, resolve
from yumebot import deliveries, send


class ReleaseTest(unittest.TestCase):
    def test_versions(self):
        local = resolve()
        desktop = json.loads((ROOT / 'desktop/mygo.json').read_text(encoding='utf8'))
        self.assertEqual((desktop['version'], desktop['versionName'], desktop['versionCode']),
                         (local['base'], local['name'], local['code']))
        versions = [ci_version(channel, 123, '0123456789') for channel in ('nightly', 'prerelease', 'stable')]
        self.assertEqual([v['name'] for v in versions],
                         [local['base'] + suffix for suffix in ('-n.01234567', '-rc.123', '')])
        self.assertEqual([v['code'] for v in versions], [local['code'] + 369 + i for i in range(3)])
        self.assertLess(versions[-1]['code'], ci_version('nightly', 124, 'abcdef01')['code'])
        with self.assertRaises(ValueError):
            ci_version('stable', 65535)

    def test_public_inventory(self):
        for channel, feed, total in [('prerelease', 'false', 33), ('prerelease', 'true', 33),
                                     ('stable', 'false', 106), ('stable', 'true', 257)]:
            with self.subTest(channel=channel, feed=feed), patch.dict(os.environ, OPENWRT_FEED=feed):
                v = ci_version(channel, 123)
                names = release_files(v)
                self.assertEqual(len(set(names + SIGNATURE_FILES)), total)
                self.assertIn(f'{total} assets', report(v))
                notes = report(v, links=True)
                for name in names:
                    if name.startswith('YumeBox-'):
                        self.assertIn('-v' + v['name'] + '.', name)
                        self.assertIn(f"/download/v{v['name']}/{name})", notes)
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
                    if channel == 'stable':
                        output = directory / 'distribution'
                        render(v, sums, output, build_aur=True)
                        scoop = json.loads((output / 'yumebox.json').read_text())
                        self.assertTrue(scoop['architecture']['64bit']['url'].endswith(f"/YumeBox-win-amd64-v{v['name']}.zip"))
                    else:
                        self.assertNotIn('install.sh', names)
                        with self.assertRaises(ValueError):
                            render(v, sums, directory)

    def test_geo_payload(self):
        v = ci_version('prerelease', 123)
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
                tag = release_tag(v, scope)
                self.assertEqual(tag, f"nightly-{v['code']}-{sha[:8]}-{scope}")
                self.assertIn(f'{total} assets', report(v, scope=scope))
                self.assertIn(f'/download/{tag}/', report(v, scope=scope, links=True))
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
                for names in groups(v).values():
                    for name in names:
                        if name.endswith(('.apk', '.exe', '.AppImage', '.dmg')):
                            (folder / name).write_bytes(b'fixture')
                delivery = deliveries(folder, v, 'all')
                self.assertEqual(delivery['Android'], android['Android'])
                self.assertEqual(len(delivery['Desktop']['media']), 6)


if __name__ == '__main__':
    unittest.main()
