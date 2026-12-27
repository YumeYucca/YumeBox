"""Exercise the release and updater contracts without credentials or platform builds."""
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from assets import SIGNATURE_FILES, check_files, checksums, digest, groups, release_files
from manifests import render
from plan import report, verify_draft
from publish_r2 import prepare
from version import ROOT, ci_version, resolve
from yumebot import albums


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
        for channel, feed, total in [('prerelease', 'false', 34), ('prerelease', 'true', 34),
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

    @patch.dict(os.environ, GITHUB_REPOSITORY='YumeYucca/YumeBox')
    def test_delivery(self):
        for channel in ('nightly', 'stable'):
            v = ci_version(channel, 123, '12345678')
            with tempfile.TemporaryDirectory() as tmp:
                folder = Path(tmp)
                external = f"YumeBox-external-v{v['name']}.apk"
                (folder / external).write_bytes(b'external')
                manifest = prepare(folder, channel, v, 'https://example.org', '12345678', '', None)
                self.assertEqual(manifest['packages'][0]['fileName'], external)
                for names in groups(v).values():
                    for name in names:
                        if name.endswith(('.apk', '.exe', '.AppImage', '.dmg')):
                            (folder / name).write_bytes(b'fixture')
                delivery = albums(folder, v, 'all')
                self.assertEqual([len(item['media']) for item in delivery.values()], [2, 6])


if __name__ == '__main__':
    unittest.main()
