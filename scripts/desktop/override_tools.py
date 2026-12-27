"""Build the relocatable Rust override CLI and its Go YAML helper."""
import argparse
import os
from pathlib import Path
import shutil
import subprocess

import alpha


def binary_names(system):
    suffix = '.exe' if system == 'windows' else ''
    return tuple(name + suffix for name in ('override', 'profile-yaml'))


def build(system, arch, output, host):
    names = binary_names(system)
    output = Path(output)
    if system == 'darwin' and host[0] != 'darwin':
        prebuilt = os.environ.get('YUME_DESKTOP_OVERRIDES')
        if not prebuilt:
            raise RuntimeError('Set YUME_DESKTOP_OVERRIDES to the directory of native macOS override builds')
        source = Path(prebuilt) / f'darwin-{arch}'
    else:
        cpu = {'amd64': 'x86_64', 'arm64': 'aarch64'}[arch]
        platform = {'linux': 'unknown-linux-gnu', 'darwin': 'apple-darwin'}.get(system)
        if system == 'windows':
            platform = 'pc-windows-msvc' if host[0] == 'windows' else 'pc-windows-gnu'
        target = f'{cpu}-{platform}'
        target_dir = alpha.ROOT / 'build/override-tools'
        env = dict(os.environ)
        env.setdefault('CARGO_BUILD_JOBS', '2')
        subprocess.run(['rustup', 'target', 'add', target], env=env, check=True)
        subprocess.run(['cargo', 'build', '--release', '--locked', '--bin', 'override',
                        '--manifest-path', alpha.ROOT.parent / 'override/rust/Cargo.toml',
                        '--target', target, '--target-dir', target_dir], env=env, check=True)
        source = target_dir / target / 'release'
    output.mkdir(parents=True, exist_ok=True)
    for name in names:
        path = output / name
        shutil.copy2(source / name, path)
        path.chmod(0o755)
    return tuple(output / name for name in names)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('system', choices=['windows', 'linux', 'darwin'])
    parser.add_argument('arch', choices=['amd64', 'arm64'])
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    build(args.system, args.arch, args.output, alpha.host_platform())
