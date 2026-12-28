"""Exercise the desktop helper build and cache paths without a Darwin guest."""
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import alpha
import idroid
import override_tools


class OverrideToolsTest(unittest.TestCase):
    def setUp(self):
        self.root = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.enterContext(patch.object(alpha, 'ROOT', self.root))
        self.enterContext(patch.dict(os.environ, IDROID_RUNNER='runner', YUME_IDROID_CARGO_OFFLINE='1',
                                     YUME_OVERRIDE_CACHE_HIT='false'))
        self.host = ('linux', 'arm64')
        self.destinations = {('darwin', arch): self.root / arch for arch in ('amd64', 'arm64')}

    def helpers(self, target, system):
        source = self.root / 'build/override-tools' / target / 'release'
        source.mkdir(parents=True)
        for name in override_tools.binary_names(system):
            (source / name).write_text(target)
        return source

    def test_one_offline_guest_build_then_exact_restore(self):
        intel = self.helpers('x86_64-apple-darwin', 'darwin')
        silicon = self.helpers('aarch64-apple-darwin', 'darwin')
        with patch.object(idroid, 'guest_script') as guest, patch.object(override_tools, 'compile_native') as native:
            result = override_tools.build_all(self.destinations, self.host)
            guest.assert_called_once()
            script = guest.call_args.args[0]
            self.assertIn('--target x86_64-apple-darwin --target aarch64-apple-darwin', script)
            self.assertIn('--locked --offline', script)
            self.assertLess(script.index('go list -mod=readonly'), script.index('cargo build'))
            self.assertIn('export GOPROXY=off', script)
            for arch, source in [('amd64', intel), ('arm64', silicon)]:
                for path in result['darwin', arch]:
                    self.assertEqual(path.read_text(), source.parent.name)
                    path.unlink()
            os.environ['YUME_OVERRIDE_CACHE_HIT'] = 'true'
            self.assertEqual(override_tools.build_all(self.destinations, self.host), result)
            (intel / 'profile-yaml').unlink()
            with self.assertRaisesRegex(ValueError, 'profile-yaml'):
                override_tools.build_all(self.destinations, self.host)
            guest.assert_called_once()
            native.assert_not_called()

    def test_native_targets_compile_on_miss_and_reject_empty_helpers(self):
        for system, target in [('windows', 'aarch64-pc-windows-msvc'), ('linux', 'aarch64-unknown-linux-gnu')]:
            host = (system, 'amd64')
            source = self.helpers(target, system)
            with self.subTest(system=system), patch.object(override_tools, 'compile_native') as compile_native:
                paths = override_tools.build(system, 'arm64', self.root / system, host)
                compile_native.assert_called_once_with(target, self.root / 'build/override-tools')
                self.assertEqual([p.read_text() for p in paths], [target, target])
                (source / paths[0].name).write_bytes(b'')
                with patch.dict(os.environ, YUME_OVERRIDE_CACHE_HIT='true'), self.assertRaises(ValueError):
                    override_tools.build(system, 'arm64', self.root / system, host)
                compile_native.assert_called_once()


if __name__ == '__main__':
    unittest.main()
