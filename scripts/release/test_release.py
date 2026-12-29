"""Exercise the release and updater contracts without credentials or platform builds."""
import base64
from contextlib import chdir
import hashlib
import io
import json
import lzma
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import tempfile
import unittest
import zipfile
from unittest.mock import patch

import nightly
import openwrt_dispatch
from assets import (ASSETS, DOWNLOAD_MANIFEST, GEO, SIGNATURE_FILES, android_manifest, apk_name,
                    checksums, digest, download_catalog, download_targets, release_files,
                    release_tag, verification_files, verify_apk)
from release.desktop_updates import DESKTOP_MANIFEST, Ed25519PrivateKey, desktop_manifest, update_archives
from manifests import render
from plan import check_stable_upgrade, report, verify_draft
from version import ROOT, ci_version, resolve
from yumebot import main as notify
from ci.build_scope import build_scope, classify


EXPECTED_NIGHTLY_NOTES = (
    '![YumeBox Nightly](https://yumebox.yumeyuka.moe/images/brand/project-preview.webp)\n\n'
    '## Description\n'
    "**Don't waste time digging through release assets. The "
    '[Nightly download page](https://yumebox.yumeyuka.moe/en/download?channel=nightly) '
    'automatically recommends the right installer for your device.**'
    '\n\n_Nightly builds may be unstable. Use with caution._'
    '\n\n[Code signing policy](https://github.com/YumeYucca/YumeBox/blob/Moe/CODE_SIGNING.md)'
)
NIGHTLY_DATE = '261227'


def nightly_stamp(count):
    return f"{NIGHTLY_DATE}.{resolve()['code'] + 3 * count}"


class ReleaseTest(unittest.TestCase):
    def test_versions(self):
        local = resolve()
        desktop = json.loads((ROOT / 'desktop/mygo.json').read_text(encoding='utf8'))
        self.assertEqual((desktop['version'], desktop['versionName'], desktop['versionCode']),
                         (local['base'], local['name'], local['code']))
        versions = [ci_version(channel, 123, '0123456789', build_date=NIGHTLY_DATE if channel == 'nightly' else '')
                    for channel in ('nightly', 'stable')]
        self.assertEqual([v['name'] for v in versions], [local['base'] + '-n.01234567', local['base']])
        self.assertEqual(apk_name(versions[0]), f"YumeBox-android-arm64-{nightly_stamp(123)}.apk")
        self.assertEqual(apk_name(ci_version('pr', 123, '0123456789')),
                         f"YumeBox-android-arm64-v{local['base']}-pr.01234567.apk")
        self.assertEqual([v['code'] for v in versions], [local['code'] + 369, local['code'] + 371])
        self.assertLess(versions[-1]['code'], ci_version('nightly', 124, 'abcdef01', build_date=NIGHTLY_DATE)['code'])
        self.assertNotEqual(apk_name(versions[0]),
                            apk_name(ci_version('nightly', 124, 'abcdef01', build_date=NIGHTLY_DATE)))
        for invalid in ('', '20261227', '260229', '261332'):
            with self.subTest(invalid=invalid), self.assertRaises(ValueError):
                ci_version('nightly', 123, '0123456789', build_date=invalid)
        with self.assertRaises(ValueError):
            ci_version('stable', 65535)

    def test_every_download_uses_the_channel_suffix_and_target_order(self):
        stable = ci_version('stable', 123)
        rolling = ci_version('nightly', 123, '01234567', build_date=NIGHTLY_DATE)
        for version, stamp in [(stable, 'v' + stable['base']), (rolling, nightly_stamp(123))]:
            downloads = download_targets(version)
            self.assertEqual(len(downloads), 87)
            for name, target in downloads.items():
                parts = ['YumeBox', target['platform']]
                if target['platform'] != 'web':
                    parts.append(target['arch'])
                if target['platform'] == 'openwrt':
                    parts.append(target['firmware'])
                self.assertEqual(name, '-'.join([*parts, stamp]) + '.' + target['format'])
                self.assertEqual(bool(nightly.PACKAGE.fullmatch(name)), version == rolling)
        pr = ci_version('pr', 123, '01234567')
        self.assertFalse(nightly.PACKAGE.fullmatch(apk_name(pr)))
        with self.assertRaises(ValueError):
            release_tag(pr)

    def test_stable_upgrade_requires_a_newer_package_version(self):
        version = dict(base='1.10.0', code=7000)
        check_stable_upgrade(version, 'v1.9.9')
        check_stable_upgrade(version, 'v1.9.9', 6999)
        for tag, code in [('v1.10.0', 6999), ('v1.11.0', 6999), ('v1.11.0', None),
                          ('v1.9.9', 7000), ('v1.9.9', 7001), ('pre-release', None)]:
            with self.subTest(tag=tag, code=code), self.assertRaises(ValueError):
                check_stable_upgrade(version, tag, code)

    def test_catalog_keeps_only_current_stable_and_nightly(self):
        bash = shutil.which('bash')
        if not bash and os.name == 'nt':
            bash = Path(shutil.which('git')).parents[1] / 'bin/bash.exe'
        if not bash or not Path(bash).is_file() or not shutil.which('jq'):
            self.skipTest('Catalog publication requires bash and jq')
        script = ROOT / '.github/actions/publish-download-catalog/publish.sh'
        with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
            def git(*args):
                subprocess.run(['git', *args], check=True, capture_output=True)

            git('init', '--bare', 'origin')
            git('init', '-b', 'main', 'gateway')
            git('-C', 'gateway', 'remote', 'add', 'origin', '../origin')
            git('-C', 'gateway', '-c', 'user.name=test', '-c', 'user.email=test@example.org',
                'commit', '--allow-empty', '-m', 'initial')

            def publish(tag, number):
                manifest = dict(tag=tag, packages={'android': [dict(size=number)]}, assets={})
                Path('input.json').write_text(json.dumps(manifest))
                subprocess.run([bash, script.as_posix(), 'input.json', 'gateway'], check=True, capture_output=True)
                return manifest

            publish('v1.8.0', 8)
            publish('pre-release', 9)
            latest = publish('v1.10.0', 10)
            publish('v1.9.0', 9)
            rolling = publish('pre-release', 13)
            self.assertEqual({p.stem: json.loads(p.read_text()) for p in Path('gateway/catalogs').glob('*.json')},
                             {'latest': latest, 'pre-release': rolling})

    def test_component_release_urls_and_upload_routing(self):
        repo = 'YumeYucca/YumeBox'
        for tag in ('v1.1.0', 'pre-release'):
            stamp = '261228.9230' if tag == 'pre-release' else tag
            name = f'YumeBox-openwrt-x86_64-25.12-{stamp}.tar.gz'
            targets = {name: dict(platform='openwrt', firmware='25.12', arch='x86_64', format='tar.gz')}
            sizes = dict.fromkeys([name, 'latest.json', 'SHA256SUMS'], 1)
            if tag != 'pre-release':
                sizes['feed.json'] = 1
            catalog = download_catalog(repo, tag, targets, sizes, dict.fromkeys(sizes, 'a' * 64))
            self.assertEqual(catalog['packages']['openwrt'][0]['href'],
                             f'https://github.com/{repo}/releases/download/{tag}/{name}')
            self.assertEqual(catalog['assets']['latest.json']['href'],
                             f'https://github.com/{repo}/releases/download/{tag}/latest.json')
            if 'feed.json' in sizes:
                self.assertEqual(catalog['assets']['feed.json']['href'],
                                 f'https://github.com/YumeYucca/OpenWrt/releases/download/feed-{tag}/feed.json')
        with patch.dict(os.environ, GITHUB_REPOSITORY=repo), patch.object(subprocess, 'run') as upload:
            package = Path(name)
            web = Path(f'YumeBox-web-{stamp}.zip')
            nightly.upload([package, web])
            upload.assert_called_once_with(['gh', 'release', 'upload', 'pre-release', package, web], check=True)

    def test_stable_dispatch_excludes_only_feed_assets_from_main_release(self):
        version = ci_version('stable', 123)
        for enabled in ('true', 'false'):
            with (self.subTest(enabled=enabled), tempfile.TemporaryDirectory() as tmp, chdir(tmp),
                  patch.dict(os.environ, GITHUB_REPOSITORY='YumeYucca/YumeBox', OPENWRT_FEED=enabled),
                  patch.object(openwrt_dispatch, 'dispatch') as dispatch,
                  patch.object(openwrt_dispatch, 'remote_assets') as remote):
                preview = report(version)
                self.assertIn(f'`YumeYucca/YumeBox` · `v{version["name"]}` · 93 assets', preview)
                self.assertEqual(f'`YumeYucca/OpenWrt` · `feed-v{version["name"]}` · 126' in preview, enabled == 'true')
                folder = Path('publish')
                folder.mkdir()
                for name in release_files(version):
                    (folder / name).write_bytes(name.encode())
                with patch.dict(os.environ, OPENWRT_FEED='false'):
                    main = set(release_files(version))
                feed = {p.name: digest(p) for p in folder.iterdir() if p.name not in main}
                remote.return_value = {n: {'digest': 'sha256:' + sha} for n, sha in feed.items()}
                openwrt_dispatch.publish_stable(version)
                self.assertEqual({Path(p).name for p in Path('app-release-files.txt').read_text().splitlines()}, main)
                self.assertEqual(sum(n.startswith('YumeBox-openwrt-') for n in main), 67)
                if enabled == 'true':
                    dispatch.assert_called_once_with('stable', dict(tag='feed-v' + version['name'], files=feed))
                else:
                    dispatch.assert_not_called()

    def test_public_inventory(self):
        for feed, total in [('false', 93), ('true', 219)]:
            with self.subTest(feed=feed), patch.dict(os.environ, OPENWRT_FEED=feed):
                v = ci_version('stable', 123)
                names = release_files(v)
                self.assertEqual(len(set(names + SIGNATURE_FILES)), total)
                preview = report(v)
                self.assertIn(f'{total} assets', preview)
                notes = report(v, links=True)
                self.assertTrue(notes.startswith(
                    '## Description\n'
                    "**Don't waste time digging through release assets. The "
                    '[Stable download page](https://yumebox.yumeyuka.moe/en/download?channel=stable) '
                    'automatically recommends the right installer for your device.**\n\n'
                ))
                self.assertNotIn('Nightly', notes)
                self.assertNotIn('channel=nightly', notes)
                self.assertIn('(https://yumebox.yumeyuka.moe/download?channel=stable)', notes)
                self.assertEqual(notes.count('/en/download?channel=stable'), 1)
                self.assertNotIn('tag=', notes)
                self.assertIn(f'For {release_tag(v)}, expand Assets', notes)
                self.assertIn('(https://yumebox.yumeyuka.moe/introduction)', notes)
                self.assertIn('(https://yumebox.yumeyuka.moe/en/introduction)', notes)
                self.assertEqual(notes.count('[Code signing policy](https://github.com/YumeYucca/YumeBox/blob/Moe/CODE_SIGNING.md)'), 1)
                self.assertNotIn(' · Build ', notes)
                for name in names + SIGNATURE_FILES:
                    self.assertIn(f'\n{name}\n', preview)
                    if name.startswith('YumeBox-'):
                        self.assertIn('-v' + v['name'] + '.', name)
                    self.assertNotIn(name, notes)
                with tempfile.TemporaryDirectory() as tmp:
                    directory = Path(tmp) / 'publish'
                    directory.mkdir()
                    for name in names:
                        if name not in ('latest.json', DESKTOP_MANIFEST, DOWNLOAD_MANIFEST):
                            (directory / name).write_bytes(name.encode())
                    (directory.parent / 'CHANGELOG.md').write_text('- Stable changes\n', encoding='utf8')
                    env = dict(os.environ, YUME_VERSION=json.dumps(v), GITHUB_REPOSITORY='test/YumeBox',
                               GITHUB_SHA='a' * 40, BUILD_SCOPE='all')
                    subprocess.run([sys.executable, '-B', ROOT / 'scripts/release/assets.py', 'release'],
                                   env=env, cwd=tmp, check=True)
                    sums = directory / 'SHA256SUMS'
                    manifest_path = directory / DOWNLOAD_MANIFEST
                    manifest = json.loads(manifest_path.read_text(encoding='utf8'))
                    desktop = json.loads((directory / DESKTOP_MANIFEST).read_text(encoding='utf8'))
                    self.assertEqual(desktop['notes'], '- Stable changes')
                    self.assertEqual(desktop['versionCode'], v['code'])
                    records = {record['name']: record['size'] for group in manifest['packages'].values()
                               for record in group}
                    self.assertEqual(records, {name: len(name.encode()) for name in names
                                               if name.startswith('YumeBox-')})
                    self.assertIn(f'{digest(manifest_path)}  {DOWNLOAD_MANIFEST}',
                                  sums.read_text(encoding='ascii').splitlines())
                    for name in SIGNATURE_FILES[1:]:
                        (directory / name).write_bytes(b'fixture')
                    draft = [dict(name=n, digest='sha256:' + digest(directory / n)) for n in names + SIGNATURE_FILES]
                    self.assertEqual(verify_draft(directory, v, draft), sum(p.stat().st_size for p in directory.iterdir()))
                    for invalid in (draft[:-1], draft + draft[:1], [*draft[:-1], dict(draft[-1], digest='bad')]):
                        with self.assertRaises(ValueError):
                            verify_draft(directory, v, invalid)
                    catalog_path = directory.parent / 'download-catalog.json'
                    subprocess.run([sys.executable, '-B', ROOT / 'scripts/release/plan.py',
                                    '--export-catalog', catalog_path], env=env, cwd=tmp, check=True,
                                   text=True, input=''.join(json.dumps(asset) + '\n' for asset in draft))
                    catalog = json.loads(catalog_path.read_text(encoding='utf8'))
                    self.assertTrue(catalog['checksums'])
                    self.assertEqual(catalog['tag'], manifest['tag'])
                    self.assertEqual(sum(map(len, catalog['packages'].values())), 87)
                    base = f'https://github.com/test/YumeBox/releases/download/{release_tag(v)}'
                    self.assertEqual(catalog['assets'], {
                        name: dict(href=f'{base}/{name}', sha256=digest(directory / name),
                                   size=(directory / name).stat().st_size)
                        for name in names + SIGNATURE_FILES if name not in records
                    })
                    self.assertEqual(catalog['packages'], {
                        platform: [dict(row, sha256=digest(directory / row['name'])) for row in rows]
                        for platform, rows in manifest['packages'].items()
                    })
                    expected_formats = {
                        'android': {'apk'}, 'windows': {'exe', 'zip'}, 'macos': {'dmg', 'pkg', 'zip'},
                        'linux': {'deb', 'rpm', 'AppImage', 'tar.gz'}, 'web': {'zip'}, 'openwrt': {'tar.gz'},
                    }
                    self.assertEqual({platform: {row['format'] for row in rows}
                                      for platform, rows in catalog['packages'].items()}, expected_formats)
                    for platform in ('windows', 'macos', 'linux'):
                        self.assertEqual({(row['arch'], row['format']) for row in catalog['packages'][platform]},
                                         {(arch, fmt) for arch in ('amd64', 'arm64')
                                          for fmt in expected_formats[platform]})
                    self.assertIn((f"YumeBox-openwrt-aarch64_generic-SNAPSHOT-v{v['name']}.tar.gz",
                                   'SNAPSHOT', 'aarch64_generic'),
                                  {(row['name'], row['firmware'], row['arch'])
                                   for row in catalog['packages']['openwrt']})
                    self.assertEqual(catalog['packages']['android'], [
                        dict(name=apk_name(v), href=f'{base}/{apk_name(v)}', size=len(apk_name(v)),
                             arch='arm64', format='apk', sha256=digest(directory / apk_name(v))),
                    ])
                    self.assertEqual(digest(manifest_path), catalog['assets'][DOWNLOAD_MANIFEST]['sha256'])
                    self.assertEqual(json.loads(manifest_path.read_text(encoding='utf8')), manifest)
                    output = directory / 'distribution'
                    render(v, sums, output, build_aur=True)
                    scoop = json.loads((output / 'yumebox.json').read_text())
                    self.assertTrue(scoop['architecture']['64bit']['url'].endswith(
                        f"/YumeBox-windows-amd64-v{v['name']}.zip"))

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

    def test_build_scopes(self):
        cases = [
            (['download', 'Download', '.gitmodules', 'Kernel-Builder', 'Wrt',
              '.github/workflows/components.yml', 'docs/install.md'], 'none', 'none'),
            (['scripts/release/openwrt_feed.py', 'openwrt/tests/feed.py'], 'checks', 'checks'),
            (['scripts/desktop/idroid.py', 'openwrt/tests/router.mjs'], 'desktop-only', 'macos'),
            (['desktop/packaging/darwin/Network.swift'], 'desktop-only', 'macos'),
            (['scripts/desktop/appimage.py', 'scripts/desktop/idroid.py'], 'desktop-only', 'desktop-only'),
            (['scripts/desktop/alpha.py'], 'desktop', 'desktop'),
            (['scripts/desktop/idroid.py', 'webpage/main.go'], 'desktop', 'desktop'),
            (['android/kernel.properties', 'scripts/desktop/native.py'], 'all', 'all'),
            (['openwrt/tests/profile.sh'], 'pages', 'pages'),
            (['android/data/assets/overrides/builtin/example.js'], 'all', 'all'),
            (['scripts/build.py'], 'all', 'all'),
        ]
        for paths, push, pr in cases:
            with self.subTest(paths=paths):
                self.assertEqual(classify(paths), push)
                self.assertEqual(classify(paths, pr=True), pr)

    @unittest.skipUnless(Ed25519PrivateKey, 'python3-cryptography not installed')
    def test_signed_desktop_archives(self):
        key = Ed25519PrivateKey.generate()
        public = key.public_key().public_bytes_raw()
        private = base64.b64encode(key.private_bytes_raw() + public).decode()
        sha = '1' * 40
        version = ci_version('nightly', 42, sha, build_date=NIGHTLY_DATE)
        version['updatePublicKey'] = base64.b64encode(public).decode()
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, MYGO_UPDATER_PRIVATE_KEY=private,
                                                               GITHUB_RUN_ID='42'):
            folder = Path(tmp)
            for name in release_files(version):
                if name in update_archives(version) or name == DESKTOP_MANIFEST:
                    continue
                if name.endswith('.zip') and not name.startswith('YumeBox-web-'):
                    with zipfile.ZipFile(folder / name, 'w') as z:
                        if 'windows' in name:
                            z.writestr('YumeBox.exe', b'signed')
                            z.writestr('portable.txt', b'portable')
                        else:
                            exe = zipfile.ZipInfo('YumeBox.app/Contents/MacOS/YumeBox')
                            exe.external_attr = 0o100755 << 16
                            z.writestr(exe, b'signed')
                else:
                    (folder / name).write_bytes(b'fixture')
            manifest = desktop_manifest(folder, version, 'owner/repo', 'pre-release', sha, 'notes')
            self.assertEqual(len(manifest['archives']), 6)
            for target, archive in manifest['archives'].items():
                path = folder / archive['url'].split('/')[-1]
                self.assertEqual(archive['size'], path.stat().st_size)
                statement = ('mygo-update-file-2\napp com.github.yumeyucca.yumebox\nkind archive\n'
                             f"target {target}\nversion {version['base']}.{version['code']}\nfrom \nsha256 {digest(path)}\n")
                key.public_key().verify(base64.b64decode(archive['signature2']), statement.encode())
                if not target.startswith('linux'):
                    with tarfile.open(path) as files:
                        exe, = files.getmembers()
                        self.assertEqual(files.extractfile(exe).read(), b'signed')
                        if target.startswith('darwin'):
                            self.assertEqual(exe.mode, 0o755)
            (folder / DESKTOP_MANIFEST).write_text(json.dumps(manifest))
            hashes = {p.name: digest(p) for p in folder.iterdir()}
            builds = nightly.select({}, version, 'all', sha, hashes, openwrt_full=True)
            self.assertTrue(nightly.complete(builds))
            self.assertFalse(set(update_archives(version)) & nightly.catalog_targets(builds).keys())
            self.assertEqual(set(builds['desktop']['files']) - builds['desktop']['downloads'].keys(),
                             {DESKTOP_MANIFEST, *update_archives(version)})
            with patch.dict(os.environ, MYGO_UPDATER_PRIVATE_KEY=base64.b64encode(bytes(64)).decode()):
                with self.assertRaisesRegex(ValueError, 'keys do not match'):
                    desktop_manifest(folder, version, 'owner/repo', 'pre-release', sha, 'notes')

    def test_nightly_scopes(self):
        sha = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, env=os.environ.copy(), text=True).strip()
        v = ci_version('nightly', 123, sha, build_date=NIGHTLY_DATE)
        for scope, total in [('android', 3), ('desktop-only', 20), ('desktop', 88), ('pages', 69), ('all', 90)]:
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
                self.assertEqual(notes, EXPECTED_NIGHTLY_NOTES + '\n')
                self.assertEqual('latest.json' in names, scope in ('android', 'all'))
                self.assertEqual(DESKTOP_MANIFEST in names, scope in ('desktop', 'desktop-only', 'all'))
                self.assertNotIn(DOWNLOAD_MANIFEST, names)
                for name in names:
                    if name not in nightly.POINTERS:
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

    @patch.dict(os.environ, GITHUB_SERVER_URL='https://github.com', GITHUB_REPOSITORY='YumeYucca/YumeBox',
                BOT_TOKEN='test', CHAT_ID='test', MESSAGE_THREAD_ID='42')
    def test_delivery(self):
        def response(result):
            return io.BytesIO(json.dumps(dict(ok=True, result=result)).encode())

        for channel in ('nightly', 'stable'):
            v = ci_version(channel, 123, '12345678', build_date=NIGHTLY_DATE if channel == 'nightly' else '')
            with tempfile.TemporaryDirectory() as tmp:
                folder = Path(tmp) / 'publish'
                folder.mkdir()
                stamp = nightly_stamp(123) if channel == 'nightly' else 'v' + v['base']
                name = f'YumeBox-android-arm64-{stamp}.apk'
                (folder / name).write_bytes(b'fixture')
                manifest = android_manifest(folder, v, 'all', 'test/YumeBox', '12345678', 'notes')
                package, = manifest['packages']
                self.assertEqual(package['fileName'], name)
                self.assertNotIn('geoBundled', package)
                tag = release_tag(v)
                self.assertEqual(manifest['channel'], channel)
                self.assertEqual(manifest['versionName'], v['name'])
                self.assertEqual(package['downloadUrl'], f'https://github.com/test/YumeBox/releases/download/{tag}/{name}')
                desktop = [f'YumeBox-{platform}-{arch}-{stamp}.{ext}'
                           for platform, arch, ext in [('windows', 'amd64', 'exe'),
                                                       ('linux', 'amd64', 'AppImage'),
                                                       ('macos', 'arm64', 'dmg')]]
                for scope in ('android', 'desktop', 'all'):
                    work = Path(tmp) / scope
                    publish = work / 'publish'
                    publish.mkdir(parents=True)
                    wanted = ([name] if scope != 'desktop' else []) + (desktop if scope != 'android' else [])
                    single = scope == 'android'
                    ids = [dict(message_id=i + 2) for i in range(len(wanted))]
                    replies = [response(dict(message_id=1)), response(ids[0] if single else ids)]
                    with (self.subTest(channel=channel, scope=scope), chdir(work),
                          patch.dict(os.environ, YUME_VERSION=json.dumps(v), BUILD_SCOPE=scope, GITHUB_RUN_ID='1'),
                          patch('yumebot.urllib.request.urlopen', side_effect=replies) as post,
                          patch('yumebot.time.sleep')):
                        with self.assertRaisesRegex(ValueError, 'Missing'):
                            notify()
                        post.assert_not_called()
                        for filename in wanted:
                            (publish / filename).write_bytes(b'fixture')
                        notify()
                        # Restored receipts suppress both messages on a rerun.
                        notify()
                        photo, files = [call.args[0] for call in post.call_args_list]
                        self.assertTrue(photo.full_url.endswith('/sendPhoto'))
                        preview = json.loads(photo.data)
                        self.assertEqual(preview['photo'], (ROOT / 'website/images/brand/project-preview.webp').as_uri())
                        self.assertEqual(preview['parse_mode'], 'HTML')
                        caption = preview['caption']
                        title = 'YumeBox Nightly' if channel == 'nightly' else f"YumeBox {v['name']} ({v['code']})"
                        self.assertIn(f'<b>{title}</b>', caption)
                        self.assertEqual('may be unstable' in caption, channel == 'nightly')
                        self.assertIn(f'href="https://github.com/YumeYucca/YumeBox/releases/tag/{tag}"', caption)
                        self.assertEqual('includes Geo data' in caption, scope != 'desktop')
                        self.assertTrue(files.full_url.endswith('/sendDocument' if single else '/sendMediaGroup'))
                        uris = [(publish / f).resolve().as_uri() for f in wanted]
                        payload = dict(document=uris[0]) if single else dict(
                            media=[dict(type='document', media=uri) for uri in uris])
                        self.assertEqual(json.loads(files.data), dict(chat_id='test', message_thread_id=42, **payload))
                        pattern = subprocess.check_output(
                            [sys.executable, ROOT / 'scripts/release/yumebot.py', '--artifact-pattern'], text=True).strip()
                        self.assertEqual(pattern, wanted[0] if len(wanted) == 1 else '{' + ','.join(wanted) + '}')


class RollingNightlyTest(unittest.TestCase):
    """Exercise publishing, including failed swaps, without access to a GitHub repository."""

    def setUp(self):
        self.release = dict(id=7, tag_name='pre-release', draft=True, prerelease=True, body=EXPECTED_NIGHTLY_NOTES)
        self.files = {}
        self.tag = ''
        self.fail_swap = False
        self.workflow_trees = {}
        self.enterContext(patch.object(nightly, 'find_release', lambda: self.release.copy()))
        self.enterContext(patch.object(nightly, 'api', self.api))
        self.enterContext(patch.object(nightly, 'upload', self.upload))
        self.enterContext(patch.object(nightly, 'assets', self.assets))
        self.enterContext(patch.object(subprocess, 'check_output', lambda args: self.files[args[-1].split('/')[-1]]))

    def legacy_inventory(self, builds):
        self.files.pop(nightly.INVENTORY, None)
        self.release['body'] = EXPECTED_NIGHTLY_NOTES + '\n\n<!-- yumebox-nightly ' + json.dumps(builds) + ' -->'

    def assets(self, release_id):
        return {name: dict(id=name, size=len(data), digest='sha256:' + hashlib.sha256(data).hexdigest())
                for name, data in self.files.items()}

    def upload(self, paths):
        for path in paths:
            self.assertNotIn(path.name, self.files)
            self.files[path.name] = path.read_bytes()

    def api(self, path, method='GET', **fields):
        if path == 'contents/.github' or path.startswith('contents/.github?ref='):
            self.assertEqual(method, 'GET')
            ref = path.partition('?ref=')[2]
            return [dict(name='workflows', type='dir', sha=self.workflow_trees.get(ref, 'current'))]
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

    def roll(self, count, scope, run=None, website_catalog=None, *, openwrt_full=True):
        commit = f'{count:08x}' + '0' * 32
        v = ci_version('nightly', count, commit, build_date=NIGHTLY_DATE)
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, GITHUB_RUN_ID=str(run or count),
                                                             GITHUB_STEP_SUMMARY=os.devnull):
            folder = Path(tmp)
            names = release_files(v, scope, openwrt_full=openwrt_full)
            for name in names:
                if name not in nightly.POINTERS:
                    (folder / name).write_bytes(name.encode())
            if 'latest.json' in names:
                manifest = android_manifest(folder, v, scope, 'owner/repo', commit, '')
                (folder / 'latest.json').write_text(json.dumps(manifest))
            if DESKTOP_MANIFEST in names:
                manifest = desktop_manifest(folder, v, 'owner/repo', release_tag(v), commit, f'- {commit}')
                (folder / DESKTOP_MANIFEST).write_text(json.dumps(manifest))
            checksums(folder, names, folder / 'SHA256SUMS')
            notify = nightly.publish(folder, v, scope, commit, 'owner/repo', openwrt_full=openwrt_full,
                                     website_catalog=website_catalog)
        if notify is None:
            return None
        pending = nightly.managed_builds(self.release).get('pending_cleanup', {}).get('remove', {})
        expected = {name: hashlib.sha256(data).hexdigest() for name, data in self.files.items()
                    if name not in ('SHA256SUMS', nightly.INVENTORY) and name not in pending}
        self.assertEqual({name: sha for sha, name in (line.split('  ') for line in
                          self.files['SHA256SUMS'].decode().splitlines())}, expected)
        self.assertFalse(self.release['draft'])
        self.assertTrue(self.release['prerelease'])
        self.assertEqual(self.release['make_latest'], 'false')
        self.assertEqual(self.release['body'], EXPECTED_NIGHTLY_NOTES)
        self.assertIn(nightly.INVENTORY, self.files)
        builds = nightly.managed_builds(self.release)
        self.assertEqual({name: sha for build in builds.values() for name, sha in build['files'].items()}, expected)
        if 'latest.json' in self.files:
            package, = json.loads(self.files['latest.json'])['packages']
            self.assertEqual(expected[package['fileName']], package['sha256'])
        return notify

    def test_stale_workflows_skip_before_any_release_mutations(self):
        self.roll(1, 'all')
        previous = self.release.copy(), self.files.copy(), self.tag
        self.workflow_trees['00000002' + '0' * 32] = 'old'
        with tempfile.TemporaryDirectory() as tmp, patch.object(nightly, 'reconcile') as reconcile, \
                patch.object(nightly, 'upload') as upload:
            catalog = Path(tmp) / 'catalog.json'
            self.assertIsNone(self.roll(2, 'all', website_catalog=catalog))
            self.assertFalse(catalog.exists())
            reconcile.assert_not_called()
            upload.assert_not_called()
        self.assertEqual((self.release, self.files, self.tag), previous)
        self.assertEqual(self.roll(3, 'all'), 'all')
        self.assertEqual(self.tag, '00000003' + '0' * 32)
        self.assertEqual(self.release['target_commitish'], self.tag)

    def test_check_workflows_of_actual_tag_target_for_late_builds(self):
        self.roll(1, 'all')
        self.roll(3, 'android')
        current = self.tag
        self.workflow_trees['00000002' + '0' * 32] = 'old'
        self.assertEqual(self.roll(2, 'desktop-only'), 'desktop')
        self.assertEqual(self.tag, current)
        self.workflow_trees[current] = 'old'
        self.assertIsNone(self.roll(2, 'pages'))
        self.assertEqual(nightly.managed_builds(self.release)['pages']['sha'][:8], '00000001')

    def test_workflow_change_during_upload_discards_staged_assets(self):
        self.roll(1, 'all')
        previous = self.release.copy(), self.files.copy(), self.tag
        with patch.object(nightly, 'workflows_current', side_effect=[True, False]), \
                patch.object(nightly, 'rename') as rename:
            self.assertIsNone(self.roll(2, 'android'))
            rename.assert_not_called()
        self.assertEqual((self.release, self.files, self.tag), previous)

    def test_stale_workflows_do_not_create_a_first_draft(self):
        self.workflow_trees['00000001' + '0' * 32] = 'old'
        with patch.object(nightly, 'find_release', return_value=None), \
                patch.object(nightly, 'assets') as assets:
            self.assertIsNone(self.roll(1, 'all'))
            assets.assert_not_called()

    def test_workflow_metadata_errors_are_not_skipped(self):
        with patch.object(nightly, 'api', return_value=[]):
            with self.assertRaisesRegex(ValueError, 'Cannot verify'):
                self.roll(1, 'all')
        with patch.object(nightly, 'api', side_effect=subprocess.CalledProcessError(1, 'gh')):
            with self.assertRaises(subprocess.CalledProcessError):
                self.roll(1, 'all')
        self.assertFalse(self.files)

    @patch.dict(os.environ, GITHUB_REPOSITORY='YumeYucca/YumeBox')
    def test_nightly_scope_requires_complete_downloads(self):
        push = dict(before='a' * 40, after='b' * 40)
        pr = dict(pull_request=dict(base=dict(sha=push['before']), head=dict(sha=push['after'])))

        def scope(path, event='push'):
            diff = subprocess.CompletedProcess([], 0, path.encode() + b'\0')
            with patch.object(subprocess, 'run', return_value=diff):
                return build_scope(event, pr if event == 'pull_request' else push)

        with patch.object(nightly, 'find_release', return_value=None) as find:
            self.assertEqual(scope('scripts/release/openwrt_feed.py'), 'checks')
            self.assertEqual(scope('scripts/desktop/idroid.py', 'pull_request'), 'macos')
            find.assert_not_called()
            self.assertEqual(scope('scripts/desktop/idroid.py'), 'all')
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

    def test_desktop_only_keeps_pages_feed_and_android(self):
        self.roll(1, 'all')
        before = nightly.managed_builds(self.release)
        self.assertEqual(self.roll(2, 'desktop-only', openwrt_full=False), 'desktop')
        after = nightly.managed_builds(self.release)
        for group in ('pages', nightly.OPENWRT_EXTRA, 'android'):
            self.assertEqual(after[group], before[group])
        self.assertNotEqual(after['desktop'], before['desktop'])
        self.assertTrue(nightly.ready_for_increment())
        with self.assertRaises(ValueError):
            release_files(ci_version('stable', 123), 'desktop-only')

    def test_fill_partial_nightly_and_repair_missing_assets(self):
        self.roll(1, 'all')
        # A legacy pages-only publication has a valid checksum but no installers.
        pages = {'pages': nightly.managed_builds(self.release)['pages']}
        self.legacy_inventory(pages)
        expected, sums = nightly.inventory(pages)
        self.files = {n: self.files[n] for n in expected}
        self.files['SHA256SUMS'] = sums
        self.assertFalse(nightly.ready_for_increment())
        self.assertEqual(self.roll(2, 'all'), 'all')
        self.assertTrue(nightly.ready_for_increment())
        self.assertEqual(len(self.files), 91)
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
        self.assertEqual(len(self.files), 91)
        self.assertEqual(self.files['latest.json'], android)
        self.assertEqual(json.loads(self.files[DESKTOP_MANIFEST])['versionCode'], resolve()['code'] + 3 * 15)
        self.assertIn(f'-{nightly_stamp(16)}.zip', next(n for n in self.files if n.startswith('YumeBox-web-')))
        self.assertIn(f'-{nightly_stamp(15)}.exe', next(n for n in self.files if n.endswith('.exe')))
        builds = nightly.managed_builds(self.release)
        self.assertEqual(builds['android']['sha'][:8], '0000000e')
        self.assertEqual(builds['desktop']['sha'][:8], '0000000f')
        self.assertEqual(builds['pages']['sha'][:8], '00000010')
        for group, count, scope in [('android', 14, 'android'), ('desktop', 15, 'desktop'), ('pages', 16, 'pages')]:
            build = builds[group]
            targets = download_targets(ci_version('nightly', count, build['sha'], build_date=NIGHTLY_DATE), scope)
            actual = build['downloads']
            if group == 'desktop':
                targets = {name: target for name, target in targets.items()
                           if target['platform'] in ('windows', 'linux', 'macos')}
            elif group == 'pages':
                actual = actual | builds[nightly.OPENWRT_EXTRA]['downloads']
            self.assertEqual(actual, targets)
        self.assertIn(json.loads(android)['packages'][0]['fileName'], builds['android']['files'])
        self.assertIn(f"YumeBox-openwrt-aarch64_cortex-a53-25.12-{nightly_stamp(16)}.tar.gz",
                      builds['pages']['files'])
        previous = self.files.copy()
        self.assertEqual(self.roll(11, 'all', run=17), '')
        self.assertEqual(self.roll(16, 'pages', run=18), '')
        self.assertEqual(self.files, previous)

    def test_legacy_package_names_remain_until_their_group_rolls(self):
        self.roll(1, 'all')
        builds = nightly.managed_builds(self.release)
        extra = builds.pop(nightly.OPENWRT_EXTRA)
        for key in ('files', 'downloads'):
            builds['pages'][key].update(extra[key])
        legacy_by_group = {}
        for group, platform in [('desktop', 'windows'), ('pages', 'openwrt'), ('android', 'android')]:
            downloads = builds[group].pop('downloads')
            files = builds[group]['files']
            renamed = {}
            for name, target in downloads.items():
                if target['platform'] != platform:
                    continue
                arch = target['arch']
                if platform == 'windows':
                    old = f"YumeBox-win-{arch}-v1.0.9-g00000001.{target['format']}"
                elif platform == 'openwrt':
                    prefix = 'wrt' if arch == 'x86_64' else 'openwrt'
                    suffix = 'n.00000001' if prefix == 'wrt' else nightly_stamp(1)
                    old = f"YumeBox-{prefix}-{target['firmware']}-{arch}-v1.0.9-{suffix}.tar.gz"
                else:
                    old = f'YumeBox-android-v1.0.9-{nightly_stamp(1)}.apk'
                    manifest = json.loads(self.files['latest.json'])
                    manifest['packages'][0]['fileName'] = old
                    self.files['latest.json'] = json.dumps(manifest).encode()
                    files['latest.json'] = hashlib.sha256(self.files['latest.json']).hexdigest()
                renamed[name] = old
            legacy_by_group[group] = set(renamed.values())
            for name, old in renamed.items():
                files[old] = files.pop(name)
                self.files[old] = self.files.pop(name)
        self.legacy_inventory(builds)
        _, self.files['SHA256SUMS'] = nightly.inventory(builds)

        self.assertTrue(nightly.ready_for_increment())
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / 'catalog.json'
            self.roll(2, 'pages', website_catalog=path, openwrt_full=False)
            result = json.loads(path.read_text(encoding='utf8'))
        self.assertEqual({row['format'] for row in result['packages']['windows']}, {'exe', 'zip'})
        self.assertEqual({row['name'] for row in result['packages']['windows']}, legacy_by_group['desktop'])
        self.assertEqual(len(result['packages']['openwrt']), 67)
        self.assertEqual(len({row['name'] for row in result['packages']['openwrt']} & legacy_by_group['pages']), 57)
        self.assertTrue(legacy_by_group['desktop'] <= self.files.keys())
        self.assertTrue(legacy_by_group['pages'] <= self.files.keys())
        self.roll(3, 'desktop')
        self.assertFalse(legacy_by_group['desktop'] & self.files.keys())
        self.assertTrue(nightly.ready_for_increment())

    def test_website_catalog_uses_all_active_build_groups_after_an_incremental_release(self):
        self.roll(1, 'all')
        before = nightly.managed_builds(self.release)
        previous, = before['android']['downloads']
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / 'catalog.json'
            self.roll(2, 'android', website_catalog=path)
            manifest = json.loads(path.read_text(encoding='utf8'))

        self.assertEqual(manifest['tag'], 'pre-release')
        self.assertIn(previous, self.files)
        expected = (set(before['desktop']['downloads']) | set(before['pages']['downloads'])
                    | set(before[nightly.OPENWRT_EXTRA]['downloads']))
        android, = manifest['packages']['android']
        checked = f'YumeBox-android-arm64-{nightly_stamp(2)}.apk'
        expected.add(checked)
        self.assertEqual(android['href'], f'https://github.com/owner/repo/releases/download/pre-release/{checked}')
        self.assertEqual({item['name']: (item['size'], item['sha256'])
                          for files in manifest['packages'].values() for item in files}, {
            name: (len(self.files[name]), hashlib.sha256(self.files[name]).hexdigest()) for name in expected
        })
        self.assertTrue(manifest['checksums'])
        self.assertEqual(manifest['assets'], {
            name: dict(href=f'https://github.com/owner/repo/releases/download/pre-release/{name}',
                       size=len(self.files[name]), sha256=hashlib.sha256(self.files[name]).hexdigest())
            for name in ('latest.json', DESKTOP_MANIFEST, 'SHA256SUMS')
        })

    def test_failed_openwrt_migration_forces_full_matrix_until_repaired(self):
        with patch.object(nightly, 'find_release', return_value=None):
            self.assertFalse(nightly.needs_full_openwrt())
        self.roll(1, 'all')
        self.assertFalse(nightly.needs_full_openwrt())
        builds = nightly.managed_builds(self.release)
        extra = builds[nightly.OPENWRT_EXTRA]
        current = next(name for name in extra['files'] if 'mips64_octeonplus-24.10' in name)
        # An obsolete architecture replaced a required one, with no change in file count.
        obsolete = current.replace('mips64_octeonplus', 'arm_arm926ej-s')
        extra['files'][obsolete] = extra['files'].pop(current)
        extra['downloads'][obsolete] = dict(extra['downloads'].pop(current), arch='arm_arm926ej-s')
        self.files[obsolete] = self.files.pop(current)
        self.files['SHA256SUMS'] = nightly.inventory(builds)[1]
        self.legacy_inventory(builds)
        self.assertFalse(nightly.ready_for_increment())
        self.assertTrue(nightly.needs_full_openwrt())
        self.roll(2, 'all', openwrt_full=nightly.needs_full_openwrt())
        self.assertNotIn(obsolete, self.files)
        self.assertTrue(nightly.ready_for_increment())
        self.assertFalse(nightly.needs_full_openwrt())
        missing = next(iter(nightly.managed_builds(self.release)[nightly.OPENWRT_EXTRA]['files']))
        del self.files[missing]
        self.assertTrue(nightly.needs_full_openwrt())

    def test_quick_builds_keep_long_tail_and_late_full_build_fills_it(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / 'catalog.json'

            def packages():
                return {(row['firmware'], row['arch']): row['name']
                        for row in json.loads(path.read_text())['packages']['openwrt']}

            self.roll(1, 'all', website_catalog=path, openwrt_full=False)
            self.assertEqual(len(packages()), 10)
            self.assertFalse(nightly.needs_full_openwrt())
            self.assertTrue(nightly.ready_for_increment())
            self.roll(3, 'all', website_catalog=path, openwrt_full=False)
            common = packages()

            # A full run started earlier than the latest push. It must still add
            # all missing targets without replacing its newer common packages.
            self.assertEqual(self.roll(2, 'all', website_catalog=path), '')
            full = packages()
            self.assertEqual(len(full), 67)
            self.assertEqual({pair: full[pair] for pair in common}, common)
            extra = {pair: name for pair, name in full.items() if pair not in common}
            self.assertTrue(all(f'-{nightly_stamp(2)}.' in name for name in extra.values()))

            self.roll(4, 'pages', website_catalog=path, openwrt_full=False)
            updated = packages()
            self.assertTrue(all(f'-{nightly_stamp(4)}.' in updated[pair] for pair in common))
            self.assertEqual({pair: updated[pair] for pair in extra}, extra)
            self.assertTrue(set(extra.values()) <= self.files.keys())
            self.assertTrue(nightly.ready_for_increment())
            self.roll(5, 'all', website_catalog=path)
            self.assertEqual(packages().keys(), full.keys())
            self.assertTrue(all(f'-{nightly_stamp(5)}.' in name for name in packages().values()))

    def test_previous_downloads_retire_only_after_catalog_verification(self):
        self.roll(1, 'all')
        builds = nightly.managed_builds(self.release)
        old = (builds['desktop']['downloads'].keys() | builds['pages']['files'].keys()
               | builds[nightly.OPENWRT_EXTRA]['files'].keys())
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / 'catalog.json'
            self.roll(2, 'desktop', website_catalog=path)
            self.assertTrue(old <= self.files.keys())
            exposed = {file['name'] for files in json.loads(path.read_text())['packages'].values() for file in files}
            self.assertFalse(old & exposed)
            catalog = json.loads(path.read_text())
            with patch.object(nightly, 'wait_for_catalog', side_effect=ValueError('stale')):
                with self.assertRaisesRegex(ValueError, 'stale'):
                    nightly.cleanup('owner/repo', catalog)
            self.assertTrue(old <= self.files.keys())
            self.roll(2, 'desktop', website_catalog=path)
            with patch.object(nightly, 'wait_for_catalog'):
                with self.assertRaisesRegex(ValueError, 'changed'):
                    nightly.cleanup('owner/repo', {})
                self.assertTrue(old <= self.files.keys())
                del self.files[next(iter(old))]
                nightly.cleanup('owner/repo', catalog)
                nightly.cleanup('owner/repo', catalog)
        self.assertFalse(old & self.files.keys())
        self.assertTrue(exposed <= self.files.keys())
        self.assertTrue(nightly.ready_for_increment())
        self.assertNotIn('pending_cleanup', nightly.managed_builds(self.release))

    def test_full_releases_retire_every_superseded_package_after_a_missed_cleanup(self):
        with tempfile.TemporaryDirectory() as tmp, patch.object(nightly, 'wait_for_catalog'):
            path = Path(tmp) / 'catalog.json'
            self.roll(1, 'all', website_catalog=path)
            self.roll(2, 'all', website_catalog=path)
            self.roll(3, 'all', website_catalog=path)
            catalog = json.loads(path.read_text())
            nightly.cleanup('owner/repo', catalog)
            active = {entry['name'] for group in catalog['packages'].values() for entry in group}
            self.assertEqual(self.files.keys(), active | catalog['assets'].keys() | {nightly.INVENTORY})
            self.assertTrue(all(f'-{nightly_stamp(3)}.' in name for name in active))
            self.assertNotIn('pending_cleanup', json.loads(self.files[nightly.INVENTORY]))
            self.assertEqual(self.release['body'], EXPECTED_NIGHTLY_NOTES)

    def test_cleanup_without_a_queue_removes_only_orphaned_nightly_assets(self):
        self.roll(1, 'all')
        self.files['YumeBox-android-arm64-v1.0.0.apk'] = b'stable'
        self.files['OpenWrt-25.12-x86_64-9131.adb'] = b'feed'
        original = self.files.copy()
        catalog = nightly.public_catalog('owner/repo', nightly.managed_builds(self.release), self.assets(7))
        self.files['YumeBox-android-arm64-261225.123.apk'] = b'orphan'
        self.files['latest.json.previous'] = b'previous'
        with patch.object(nightly, 'wait_for_catalog') as wait:
            nightly.cleanup('owner/repo', catalog)
            wait.assert_called_once_with(catalog)
        self.assertEqual(self.files, original)
        self.assertEqual(self.release['body'], EXPECTED_NIGHTLY_NOTES)

    def test_inventory_change_blocks_cleanup_even_with_identical_release_text(self):
        self.roll(1, 'all')
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / 'catalog.json'
            self.roll(2, 'android', website_catalog=path)
            previous = self.files.copy()

            def replace_inventory(_):
                self.files[nightly.INVENTORY] += b'\n'

            with patch.object(nightly, 'wait_for_catalog', side_effect=replace_inventory):
                with self.assertRaisesRegex(ValueError, 'changed during cleanup'):
                    nightly.cleanup('owner/repo', json.loads(path.read_text()))
            self.assertEqual(self.files.keys(), previous.keys())

    def test_legacy_body_migrates_even_without_a_new_build(self):
        self.roll(1, 'all')
        original = self.files.copy()
        self.legacy_inventory(nightly.managed_builds(self.release))
        self.roll(1, 'all', run=2)
        self.assertEqual(self.files, original)
        self.assertEqual(self.release['body'], EXPECTED_NIGHTLY_NOTES)

    def test_interrupted_inventory_swap_keeps_last_committed_files(self):
        self.roll(1, 'all')
        original = self.files.copy()
        rename = nightly.rename

        def fail_activation(asset, name):
            if name == nightly.INVENTORY and asset['id'].endswith('.next'):
                raise OSError('inventory swap failed')
            rename(asset, name)

        with patch.object(nightly, 'rename', side_effect=fail_activation):
            with self.assertRaisesRegex(OSError, 'inventory swap failed'):
                self.roll(2, 'android')
        self.assertEqual(self.files, original)
        self.files[nightly.INVENTORY + '.previous'] = self.files.pop(nightly.INVENTORY)
        self.files[nightly.INVENTORY + '.next'] = b'uncommitted'
        self.assertTrue(nightly.ready_for_increment())
        self.assertEqual(self.roll(2, 'android'), 'android')
        self.assertFalse(any(n.endswith(('.previous', '.next')) for n in self.files))

    def test_cleanup_migrates_legacy_checksums_without_removing_feed_or_current_apk(self):
        self.roll(1, 'all')
        self.roll(2, 'android')
        original = self.files.copy()
        builds = nightly.managed_builds(self.release)
        old = 'YumeBox-web-v1.1.0-n.01381336.zip'
        self.files[old] = b'old'
        builds['retired_downloads'] = dict(files={old: hashlib.sha256(b'old').hexdigest()}, expires={old: 9999999999})
        self.files['SHA256SUMS'] = nightly.inventory(builds)[1]
        self.legacy_inventory(builds)
        feed = 'OpenWrt-25.12-x86_64-9131.adb'
        self.files[feed] = b'signed index'
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, GITHUB_STEP_SUMMARY=os.devnull):
            path = Path(tmp) / 'catalog.json'
            nightly.refresh_catalog('owner/repo', path)
            self.assertIn(old, self.files)
            self.assertEqual(original['SHA256SUMS'], self.files['SHA256SUMS'])
            with patch.object(nightly, 'wait_for_catalog'):
                nightly.cleanup('owner/repo', json.loads(path.read_text()))
        self.assertEqual(self.files, {**original, feed: b'signed index'})
        self.assertTrue(nightly.ready_for_increment())

    def test_refresh_removes_legacy_previous_apk_after_catalog_switch(self):
        self.roll(1, 'all')
        original = self.files.copy()
        tag = self.tag
        builds = nightly.managed_builds(self.release)
        old = 'YumeBox-android-v1.1.0-261228.9230.apk'
        self.files[old] = b'previous'
        builds['previous_android'] = dict(files={old: hashlib.sha256(self.files[old]).hexdigest()})
        self.files['SHA256SUMS'] = nightly.inventory(builds)[1]
        self.legacy_inventory(builds)
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, GITHUB_STEP_SUMMARY=os.devnull):
            path = Path(tmp) / 'catalog.json'
            nightly.refresh_catalog('owner/repo', path)
            catalog = json.loads(path.read_text())
            self.assertNotIn('previous_android', nightly.managed_builds(self.release))
            self.assertEqual(self.files['SHA256SUMS'], original['SHA256SUMS'])
            with patch.object(nightly, 'wait_for_catalog', side_effect=ValueError('stale')):
                with self.assertRaisesRegex(ValueError, 'stale'):
                    nightly.cleanup('owner/repo', catalog)
            self.assertIn(old, self.files)
            with patch.object(nightly, 'wait_for_catalog'):
                nightly.cleanup('owner/repo', catalog)
                nightly.cleanup('owner/repo', catalog)
        self.assertEqual(self.files, original)
        self.assertEqual(self.tag, tag)

    def test_android_roll_keeps_only_current_apk(self):
        self.roll(1, 'all')
        first = json.loads(self.files['latest.json'])['packages'][0]['fileName']
        self.assertEqual(self.roll(2, 'android'), 'android')
        second = json.loads(self.files['latest.json'])['packages'][0]['fileName']
        builds = nightly.managed_builds(self.release)
        self.assertEqual(set(builds['android']['files']), {second, 'latest.json'})
        self.assertEqual(builds['android']['downloads'], {
            second: dict(platform='android', arch='arm64', format='apk'),
        })
        self.assertNotIn('previous_android', builds)
        self.assertNotIn(first, self.files)
        self.assertNotIn(first, self.release['body'])
        self.assertNotIn(second, self.release['body'])
        self.roll(3, 'desktop')
        self.assertEqual(self.roll(1, 'android'), '')
        self.assertIn(second, self.files)
        self.assertEqual(self.roll(4, 'all'), 'all')
        self.assertNotIn(second, self.files)
        current = json.loads(self.files['latest.json'])['packages'][0]['fileName']
        self.assertEqual([n for n in self.files if n.endswith('.apk')], [current])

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
