"""Exercise the complete OpenWrt archive/installer contract without any secrets."""
from contextlib import chdir
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / 'scripts'))
from ci.openwrt_targets import CORES, PACKAGES, bundle, targets
from openwrt import MACHINES, archive, assemble, check_core, installer, inventory
from release.assets import release_files

VERSION = dict(base='1.2.3', name='1.2.3', code=42)
ROWS = list(targets())
SHELL = shutil.which('sh')
if not SHELL and sys.platform == 'win32' and shutil.which('git'):
    git_sh = Path(shutil.which('git')).parents[1] / 'bin/sh.exe'
    if git_sh.exists():
        SHELL = str(git_sh)


class FeedTest(unittest.TestCase):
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
                'id': 'echo 0', 'fw4': ':', 'usign': 'echo abc', 'gzip': 'echo data',
                'wget': 'echo test > "$3"',
                'opkg': 'echo "$@" >> calls; [ "$1" != update ] || exit "$FAIL"',
                'apk': 'echo "$@" >> calls; [ "$1" != update ] || exit "$FAIL"',
            }
            for name, content in commands.items():
                path = Path('bin') / name
                path.write_text('#!/bin/sh\n' + content + '\n', newline='\n')
                path.chmod(0o755)

            def run(mode, failure=0):
                env = dict(os.environ, FAIL=str(failure))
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
                self.assertEqual(conf.read_text().count(arch), 1)
                self.assertIn(' '.join(PACKAGES), Path('calls').read_text().splitlines()[-1])
            Path('etc/openwrt_release').write_bytes(b'DISTRIB_RELEASE=SNAPSHOT\nDISTRIB_ARCH=mips_4kec\n')
            self.assertIn('Unsupported target', run('--check').stderr)

    def test_matrix(self):
        pairs = {(r['series'], r['arch']) for r in ROWS}
        self.assertEqual(len(pairs), len(ROWS))
        self.assertEqual(len(ROWS), 91)
        self.assertEqual(len(list(targets(False))), 10)
        self.assertIn(('25.12', 'aarch64_cortex-a53'), pairs)
        self.assertNotIn(('25.12', 'mips_4kec'), pairs)
        self.assertNotIn(('24.10', 'riscv64_generic'), pairs)
        self.assertEqual({r['core'] for r in ROWS}, set(CORES))
        self.assertEqual({goarch for goarch, _, _ in CORES.values()}, set(MACHINES))
        self.assertEqual({bundle(r, VERSION) for r in ROWS},
                         {name for name in release_files(VERSION) if '-openwrt-' in name})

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
                index = dict(architecture=row['arch'], packages=dict.fromkeys(PACKAGES, '1.2.3-r42'))
                (sdk / 'index.json').write_text(json.dumps(index))
                archive(sdk, row, VERSION)
                name = bundle(row, VERSION)
                Path(name).rename(bundles / name)
            with self.assertRaises(ValueError):
                archive(sdk, ROWS[0], VERSION)
            public = Path('public')
            assemble(bundles, public, VERSION)
            self.assertEqual(len(list(public.glob('*/*/yumebox/index.json'))), len(ROWS))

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
            with self.assertRaises(ValueError):
                check_core(root / 'install.sh', 'amd64')


if __name__ == '__main__':
    unittest.main()
