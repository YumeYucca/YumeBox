"""Exercise the complete OpenWrt archive/installer contract without any secrets."""
from collections import Counter
from contextlib import chdir
import gzip
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / 'scripts'))
from ci.openwrt_targets import CORES, PACKAGES, build_matrix, bundle, feed_files, targets
from openwrt import MACHINES, archive, assemble, check_core, installer, inventory
from release.assets import release_files
sys.path.insert(0, str(Path(__file__).resolve().parents[2] / 'scripts/release'))
import openwrt_feed
from openwrt_feed import asset_name, check_update, merge_catalog, snapshot_files, source_version

VERSION = dict(base='1.2.3', name='1.2.3', code=42)
ROWS = list(targets())
SHELL = shutil.which('sh')
if not SHELL and sys.platform == 'win32' and shutil.which('git'):
    git_sh = Path(shutil.which('git')).parents[1] / 'bin/sh.exe'
    if git_sh.exists():
        SHELL = str(git_sh)


class FeedTest(unittest.TestCase):
    def test_feed_asset_names(self):
        self.assertEqual(asset_name('openwrt-25.12-aarch64_cortex-a53.adb', 9131),
                         'OpenWrt-25.12-aarch64_cortex-a53-9131.adb')
        self.assertEqual(asset_name('SNAPSHOT-x86_64.adb', 9131), 'OpenWrt-SNAPSHOT-x86_64-9131.adb')
        self.assertEqual(asset_name('Packages.gz', 9131), 'OpenWrt-9131-Packages.gz')
        names = snapshot_files(dict(version='1.2.3', code=42, kernel='yumebox-kernel'))
        self.assertEqual(len(names), len(list(feed_files(VERSION))))
        self.assertTrue(all(name in names for name in feed_files(VERSION) if name.endswith(('.ipk', '.apk'))))
        self.assertTrue(names.isdisjoint(snapshot_files(dict(version='1.2.3', code=43, kernel='yumebox-kernel'))))

    def test_kernel_rename_retains_original_asset_names(self):
        old = dict(version='1.2.3', code=41, keys={}, targets=['a'])
        current = merge_catalog(old, dict(old, code=42, kernel='yumebox-kernel'))
        following = merge_catalog(current, dict(current, code=43))
        for catalog, package, code in [(current, 'yumebox-mihomo-alpha', 41), (following, 'yumebox-kernel', 42)]:
            retained, = catalog['retained']
            names = snapshot_files(retained)
            self.assertIn(f'{package}_1.2.3-r{code}_mips_24kc.ipk', names)
            self.assertIn(f'{package}-1.2.3-r{code}-openwrt-25.12-aarch64_generic.apk', names)

    @patch.object(subprocess, 'check_output', return_value='project.version.name=1.0.9\n')
    def test_nightly_source(self, fetch):
        repo = dict(full_name='YumeYucca/YumeBox')
        run = dict(id=12, head_repository=repo, repository=repo, head_branch='Moe', head_sha='b' * 40,
                   path='.github/workflows/ci-channel.yml', event='schedule',
                   conclusion='success', created_at='2026-12-27T21:57:15Z')
        version = dict(channel='nightly', base='1.0.9', build_date='261228', code=9131)
        digest = 'sha256:' + 'a' * 64
        files = {bundle(row, version): digest for row in ROWS}
        self.assertEqual(source_version(run, files, '13'), version)
        self.assertTrue(fetch.call_args.args[0][-1].endswith('product.properties?ref=' + run['head_sha']))
        quick = {bundle(row, version): digest for row in targets(full=False)}
        self.assertTrue(source_version(run, quick, '13')['quick'])
        old = {f"YumeBox-openwrt-{r['series']}-{r['arch']}-v1.0.9-261228.9131.tar.gz": digest
               for r in targets(full=False)}
        legacy = source_version(run, old, '13')
        self.assertEqual(set(openwrt_feed.source_names(legacy).values()), set(quick))
        for malformed in [old | quick, {n.replace('1.0.9', '1.1.0'): digest for n in old},
                          {n.replace('261228', '261227'): digest for n in quick},
                          {n.replace('261228.9131', 'v1.0.9'): digest for n in quick}]:
            with self.assertRaises(ValueError):
                source_version(run, malformed, '13')
        quick.popitem()
        with self.assertRaises(ValueError):
            source_version(run, quick, '13')
        for change in [dict(head_branch='Dev'), dict(event='pull_request'), dict(conclusion='failure'),
                       dict(head_repository=dict(full_name='another/YumeBox'))]:
            with self.assertRaises(ValueError):
                source_version({**run, **change}, files, '13')
        files.popitem()
        with self.assertRaises(ValueError):
            source_version(run, files, '13')

    def test_nightly_rollover(self):
        old = dict(code=1, keys={'apk': 'pinned'}, targets=['a', 'b'])
        check_update(old, dict(old, code=2, targets=['a', 'b', 'c']))
        for change in [dict(code=0), dict(keys={}), dict(targets=['a'])]:
            with self.assertRaises(ValueError):
                check_update(old, dict(old, **change))

    def test_nikki_matrix_migration(self):
        old = dict(version='1.1.0', code=1, keys={'apk': 'pinned'},
                   targets=sorted(openwrt_feed.target_paths(openwrt_feed.legacy_targets())))
        current = dict(old, code=2, targets=sorted(openwrt_feed.target_paths(ROWS)))
        self.assertEqual(len(old['targets']), 82)
        for change in [dict(updated=['openwrt-24.10/x86_64']), dict(keys={}), dict(code=0),
                       dict(targets=current['targets'][:-1])]:
            with self.assertRaises(ValueError):
                merge_catalog(old, dict(current, **change))
        live = merge_catalog(old, current)
        self.assertEqual(live['targets'], current['targets'])
        retained, = live['retained']
        files = snapshot_files(retained)
        self.assertEqual(len(files), 151)
        self.assertIn('OpenWrt-25.12-arm_xscale-1.adb', files)
        self.assertNotIn('OpenWrt-25.12-mips64_octeonplus-1.adb', files)

    def test_repeat_nightly_verifies_published_feed_without_replacing_it(self):
        nightly = openwrt_feed.nightly
        remote = {}
        builds = {}
        release = dict(id=7, tag_name='pre-release', prerelease=True, draft=False, body=nightly.NIGHTLY_NOTES)

        def upload(request):
            for name, source in request['sources'].items():
                remote[name] = dict(digest='sha256:' + nightly.digest(Path('public') / source))
            nightly.verify(remote, request['files'])

        with (tempfile.TemporaryDirectory() as tmp, chdir(tmp),
              patch.object(nightly, 'api', side_effect=AssertionError('Unexpected GitHub API call')),
              patch.object(nightly, 'find_release', return_value=release),
              patch.object(nightly, 'managed_builds', return_value=builds),
              patch.object(openwrt_feed, 'feed_assets', return_value=remote),
              patch.object(openwrt_feed, 'request_upload', side_effect=upload) as uploads,
              patch.object(openwrt_feed, 'commit_catalog') as commits):
            openwrt_feed.CATALOG.parent.mkdir(parents=True)
            for quick, code, group in [(False, 42, nightly.OPENWRT_EXTRA), (True, 43, 'pages')]:
                version = dict(VERSION, channel='nightly', code=code, quick=quick)
                builds[group] = dict(code=code, run='123', files={})
                public = Path('public')
                public.mkdir()
                for name in feed_files(version):
                    (public / name).write_bytes(b'fixture')
                installer(public, 'https://example.org/openwrt/nightly', version)
                with self.assertRaisesRegex(ValueError, 'selected matrix'):
                    openwrt_feed.publish(version, '456')
                openwrt_feed.publish(version, '123')
                commits.assert_called_once()
                catalog = commits.call_args.args[0]
                self.assertEqual(catalog.get('common', catalog)['code'], code)
                openwrt_feed.CATALOG.write_text(json.dumps(catalog))
                uploads.reset_mock()
                commits.reset_mock()
                openwrt_feed.publish(version, '456')
                name = asset_name('Packages.gz', code, quick)
                saved = remote.pop(name)
                with self.assertRaisesRegex(ValueError, 'Missing or corrupt'):
                    openwrt_feed.publish(version, '456')
                remote[name] = saved
                uploads.assert_not_called()
                commits.assert_not_called()
                public.rename(f'public-{code}')
                self.assertTrue(all(entry['href'].startswith(
                    'https://github.com/YumeYucca/OpenWrt/releases/download/pre-release/')
                    for entry in catalog.get('common', catalog)['assets'].values()))

    def test_quick_and_late_full_publish_independently(self):
        full = dict(version='1.1.0', code=1, keys={'apk': 'pinned'}, targets=['a', 'b'])
        quick = dict(full, code=3, updated=['a'])
        with self.assertRaises(ValueError):
            merge_catalog(None, quick)
        live = merge_catalog(full, quick)
        self.assertEqual(live['code'], 1)
        with self.assertRaises(ValueError):
            merge_catalog(live, dict(quick, code=2))
        live = merge_catalog(live, dict(full, code=2))
        self.assertEqual(live['common'], quick)
        self.assertEqual(live['code'], 2)
        live = merge_catalog(live, dict(full, code=4))
        self.assertNotIn('common', live)
        self.assertEqual([r['code'] for r in live['retained']], [2, 3])

    @unittest.skipUnless(SHELL, 'Requires a POSIX shell')
    def test_feed_refresh_and_rollback(self):
        with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
            root = Path(tmp)
            for folder in ['etc/opkg/keys', 'etc/apk/keys', 'etc/apk/repositories.d', 'bin']:
                Path(folder).mkdir(parents=True)
            Path('etc/opkg.conf').write_bytes(b'option check_signature\n')
            for name in ('key-build.pub', 'public-key.pem'):
                Path(name).write_bytes(b'test\n')
            installer(root, 'https://example.org/openwrt', VERSION)
            script = Path('install.sh').read_text().replace('/etc/', './etc/').replace('/usr/libexec/', './libexec/')
            Path('install.sh').write_text(script, newline='\n')
            commands = {
                'id': 'echo 0', 'fw4': ':', 'usign': 'echo abc', 'gzip': 'echo "Package: $KERNEL"',
                'wget': 'echo test > "$3"',
                'opkg': 'echo "$@" >> calls; [ "$1" != update ] || exit "$FAIL"',
                'apk': 'echo "$@" >> calls; [ "$1" != update ] || exit "$FAIL"; '
                       'if [ "$1" = search ] && [ "$3" = "$KERNEL" ]; then echo "$KERNEL-1.2.3-r42"; fi',
            }
            for name, content in commands.items():
                path = Path('bin') / name
                path.write_text('#!/bin/sh\n' + content + '\n', newline='\n')
                path.chmod(0o755)

            def run(mode, failure=0, kernel='yumebox-kernel'):
                env = dict(os.environ, FAIL=str(failure), KERNEL=kernel)
                return subprocess.run([SHELL, '-c', 'PATH=./bin:/usr/bin:/bin sh install.sh "$1"', 'test', mode],
                                      env=env, capture_output=True, text=True)

            for release, arch, config, key in [
                ('24.10.8', 'mips_4kec', 'etc/opkg/yumebox.conf', 'etc/opkg/keys/abc'),
                ('25.12.0', 'aarch64_cortex-a53', 'etc/apk/repositories.d/yumebox.list', 'etc/apk/keys/yumebox.pem'),
            ]:
                Path('etc/openwrt_release').write_text(f'DISTRIB_RELEASE={release}\nDISTRIB_ARCH={arch}\n', newline='\n')
                conf = Path(config)
                self.assertEqual(run('--check').returncode, 0)
                self.assertFalse(conf.exists())
                conf.write_text('old\n')
                self.assertNotEqual(run('--feed-only', 1).returncode, 0)
                self.assertEqual(conf.read_text(), 'old\n')
                self.assertFalse(Path(key).exists())
                self.assertEqual(run('--feed-only').returncode, 0)
                self.assertEqual(run('--install').returncode, 0)
                expected = ('src/gz yumebox https://example.org/openwrt' if release.startswith('24.')
                            else f'https://example.org/openwrt/openwrt-25.12-{arch}.adb')
                self.assertEqual(conf.read_text(), expected + '\n')
                self.assertIn(' '.join(PACKAGES), Path('calls').read_text().splitlines()[-1])
            installer(root, 'https://example.org/openwrt/nightly', dict(VERSION, channel='nightly', quick=True))
            script = Path('install.sh').read_text().replace('/etc/', './etc/').replace('/usr/libexec/', './libexec/')
            Path('install.sh').write_text(script, newline='\n')
            for release in ['24.10', '25.12']:
                Path('etc/openwrt_release').write_text(f'DISTRIB_RELEASE={release}\nDISTRIB_ARCH=mips_24kc\n', newline='\n')
                for kernel in ['yumebox-mihomo-alpha', 'yumebox-kernel']:
                    self.assertEqual(run('--install', kernel=kernel).returncode, 0)
                    call = Path('calls').read_text().splitlines()[-1].split()
                    self.assertIn('yumebox', call)
                    self.assertEqual('yumebox-kernel' in call, kernel == 'yumebox-kernel')
            Path('etc/openwrt_release').write_bytes(b'DISTRIB_RELEASE=SNAPSHOT\nDISTRIB_ARCH=mips_4kec\n')
            self.assertIn('Unsupported target', run('--check').stderr)

    def test_luci_build_includes_every_feed_package(self):
        # The SDK builds the LuCI target once, following its required dependencies.
        root = Path(__file__).resolve().parents[1]
        pending = ['luci-app-yumebox']
        built = set()
        while pending:
            name = pending.pop()
            built.add(name)
            lines = (root / name / 'Makefile').read_text(encoding='utf8').splitlines()
            for line in lines:
                if line.strip().startswith(('DEPENDS:=', 'LUCI_DEPENDS:=')):
                    deps = line.split(':=', 1)[1].split()
                    pending.extend(pkg for pkg in PACKAGES if pkg not in built and '+' + pkg in deps)
        self.assertEqual(built, set(PACKAGES))

    def test_matrix(self):
        pairs = {(r['series'], r['arch']) for r in ROWS}
        self.assertEqual(len(pairs), len(ROWS))
        self.assertEqual(Counter(series for series, _ in pairs), {'24.10': 23, '25.12': 22, 'SNAPSHOT': 22})
        self.assertEqual(len({arch for _, arch in pairs}), 24)
        self.assertEqual(CORES['mips64'], ('mips64', 'GOMIPS64=softfloat', ['mips64_octeonplus']))
        self.assertEqual(MACHINES['mips64'], (2, 2, 8))
        self.assertEqual({s for s, a in pairs if a == 'mips64_octeonplus'}, {'24.10', '25.12', 'SNAPSHOT'})
        self.assertIn(('25.12', 'aarch64_cortex-a53'), pairs)
        self.assertNotIn(('25.12', 'mips_4kec'), pairs)
        self.assertNotIn(('24.10', 'riscv64_generic'), pairs)
        self.assertEqual({r['core'] for r in ROWS}, set(CORES))
        self.assertEqual({goarch for goarch, _, _ in CORES.values()}, set(MACHINES))
        nightly = dict(VERSION, channel='nightly', build_date='261227')
        for version, stamp in ((VERSION, 'v1.2.3'), (nightly, '261227.42')):
            expected = {f"YumeBox-openwrt-{row['arch']}-{row['series']}-{stamp}.tar.gz" for row in ROWS}
            actual = {name for name in release_files(version) if name.startswith('YumeBox-openwrt-')}
            self.assertEqual(expected, actual)
        quick = {(series, arch) for series in ('24.10', '25.12') for arch in
                 ('x86_64', 'aarch64_generic', 'aarch64_cortex-a53', 'aarch64_cortex-a72', 'aarch64_cortex-a76')}
        for pr in (False, True):
            self.assertEqual(build_matrix(full=True, pull_request=pr), ROWS)
        sample = build_matrix(full=False, pull_request=True)
        self.assertEqual(len(sample), 4)
        self.assertEqual({(r['series'], r['core']) for r in sample},
                         {(series, core) for series in ('24.10', '25.12') for core in ('amd64', 'arm64')})
        rows = build_matrix(full=False, pull_request=False)
        self.assertEqual({(r['series'], r['arch']) for r in rows}, quick)
        self.assertEqual({r['core'] for r in rows}, {'amd64', 'arm64'})
        self.assertEqual({name for name in release_files(nightly, openwrt_full=False)
                          if name.startswith('YumeBox-openwrt-')},
                         {bundle(row, nightly) for row in rows})
        with patch.dict(os.environ, OPENWRT_FEED='false'):
            base = set(release_files(VERSION))
        with patch.dict(os.environ, OPENWRT_FEED='true'):
            assets = release_files(VERSION)
        self.assertEqual(len(assets), len(set(assets)))
        self.assertEqual(set(assets) - base, set(feed_files(VERSION)))
        self.assertLessEqual(len(assets), 1000)

    @unittest.skipUnless(SHELL, 'Requires a POSIX shell')
    def test_update_only_installed_components(self):
        src = Path(__file__).resolve().parents[1] / 'yumebox/files/yumebox-update'
        with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
            Path('bin').mkdir()
            Path('update').write_text(src.read_text().replace('/etc/', './etc/'), newline='\n')
            for pm, conf, line, apply in [
                ('opkg', 'etc/opkg/yumebox.conf', 'yumebox - 1.0.0-r1 - 1.0.0-r2', 'upgrade yumebox'),
                ('apk', 'etc/apk/repositories.d/yumebox.list', 'yumebox-kernel-1.0.0-r2 x86_64',
                 'add --upgrade yumebox-kernel'),
            ]:
                Path(conf).parent.mkdir(parents=True)
                Path(conf).write_bytes(b'feed')
                tool = Path('bin') / pm
                tool.write_text("""#!/bin/sh
case "$1" in
    update) exit "$FAIL" ;;
    list*) cat pending ;;
    *) echo "$@" >> applied ;;
esac
""", newline='\n')
                tool.chmod(0o755)

                def run(*args, fail=0):
                    return subprocess.run([SHELL, '-c', 'PATH=./bin:/usr/bin:/bin sh update "$@"', 'test', *args],
                                          env=dict(os.environ, FAIL=str(fail)), capture_output=True, text=True)

                Path('pending').write_bytes(b'kernel - 1 - 2\nyumebox-extra-1.0\n')
                self.assertIn('No YumeBox updates', run('--apply').stdout)
                Path('pending').write_text(line + '\nother-package - 1 - 2\n', newline='\n')
                self.assertNotEqual(run('--apply', fail=1).returncode, 0)
                self.assertIn(line, run().stdout)
                self.assertFalse(Path('applied').exists())
                self.assertEqual(run('--apply').returncode, 0)
                self.assertEqual(Path('applied').read_text().strip(), apply)
                Path('applied').unlink()
                Path(conf).unlink()

    def test_archive_and_assembly(self):
        with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
            sdk = Path('sdk')
            sdk.mkdir()
            with self.assertRaises(ValueError):
                assemble(Path('.'), Path('public'), VERSION)
            bundles = Path('bundles')
            bundles.mkdir()
            for row in ROWS:
                for name in inventory(row, VERSION):
                    (sdk / name).write_bytes(b'fixture')
                if row['series'] == '24.10':
                    digest = hashlib.sha256(b'fixture').hexdigest()
                    records = [f'Filename: {n}\nSHA256sum: {digest}\n\n'
                               for n in inventory(row, VERSION) if n.endswith('.ipk')]
                    (sdk / 'Packages').write_text(''.join(records))
                index = dict(architecture=row['arch'], packages=dict.fromkeys(PACKAGES, '1.2.3-r42'))
                (sdk / 'index.json').write_text(json.dumps(index))
                archive(sdk, row, VERSION)
                name = bundle(row, VERSION)
                Path(name).rename(bundles / name)
            with self.assertRaises(ValueError):
                archive(sdk, ROWS[0], VERSION)
            public = Path('public')
            assemble(bundles, public, VERSION)
            self.assertEqual({p.name for p in public.iterdir()},
                             {n for n in feed_files(VERSION) if n.endswith(('.apk', '.ipk', '.gz'))})
            records = gzip.decompress((public / 'Packages.gz').read_bytes()).decode()
            self.assertEqual(records.count('Filename: '), 26)
            self.assertEqual(records.count('_all.ipk'), 3)
            self.assertEqual(len(list(public.glob('*.apk'))), 50)

    def test_installer(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for name in ('key-build.pub', 'public-key.pem'):
                (root / name).write_bytes(b'test')
            with self.assertRaises(ValueError):
                installer(root, 'http://example.org', VERSION)
            installer(root, 'https://example.org/openwrt', VERSION)
            script = (root / 'install.sh').read_text()
            self.assertNotIn('--allow-untrusted', script)
            self.assertNotIn('@TARGETS@', script)
            for row in ROWS:
                self.assertIn(f"{row['branch']}/{row['arch']}", script)
            if SHELL:
                subprocess.run([SHELL, '-n', 'install.sh'], cwd=root, check=True)
            installer(root, 'https://example.org/openwrt/nightly', dict(VERSION, channel='nightly'))
            self.assertIn('/etc/apk/keys/yumebox-nightly.pem', (root / 'install.sh').read_text())
            self.assertEqual(json.loads((root / 'feed.json').read_text())['channel'], 'nightly')
            with self.assertRaises(ValueError):
                check_core(root / 'install.sh', 'amd64')


if __name__ == '__main__':
    unittest.main()
