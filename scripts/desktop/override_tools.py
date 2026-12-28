"""Build the relocatable Rust override CLI and its Go YAML helper."""
import argparse
import os
from pathlib import Path
import shutil
import subprocess

import alpha
import idroid


def binary_names(system):
    suffix = '.exe' if system == 'windows' else ''
    return tuple(name + suffix for name in ('override', 'profile-yaml'))


def cargo_target(system, arch, host):
    cpu = {'amd64': 'x86_64', 'arm64': 'aarch64'}[arch]
    platform = {'linux': 'unknown-linux-gnu', 'darwin': 'apple-darwin'}.get(system)
    if system == 'windows':
        platform = 'pc-windows-msvc' if host[0] == 'windows' else 'pc-windows-gnu'
    return f'{cpu}-{platform}'


def build_all(destinations, host):
    cached = os.environ.get('YUME_OVERRIDE_CACHE_HIT') == 'true'
    guest_arches = [arch for system, arch in destinations if system == 'darwin' and host[0] != 'darwin']
    if guest_arches and not cached:
        if not os.environ.get('IDROID_RUNNER'):
            raise RuntimeError('Darwin override tools need a macOS host or the ARM64 Linux iDroid toolchain')
        idroid.build_overrides(guest_arches)
    target_dir = alpha.ROOT / 'build/override-tools'
    results = {}
    for (system, arch), output in destinations.items():
        target = cargo_target(system, arch, host)
        if not cached and not (system == 'darwin' and arch in guest_arches):
            compile_native(target, target_dir)
        results[system, arch] = stage(target_dir / target / 'release', output, binary_names(system))
    return results


def compile_native(target, target_dir):
    env = dict(os.environ)
    env.setdefault('CARGO_BUILD_JOBS', '2')
    subprocess.run(['rustup', 'target', 'add', target], env=env, check=True)
    subprocess.run(['cargo', 'build', '--release', '--locked', '--bin', 'override',
                    '--manifest-path', alpha.ROOT.parent / 'override/rust/Cargo.toml',
                    '--target', target, '--target-dir', target_dir], env=env, check=True)


def stage(source, output, names):
    output = Path(output)
    output.mkdir(parents=True, exist_ok=True)
    for name in names:
        binary = source / name
        if binary.is_symlink() or not binary.is_file() or not binary.stat().st_size:
            raise ValueError(f'Invalid override helper: {binary}')
        path = output / name
        shutil.copy2(binary, path)
        path.chmod(0o755)
    return tuple(output / name for name in names)


def build(system, arch, output, host):
    return build_all({(system, arch): output}, host)[system, arch]


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('system', choices=['windows', 'linux', 'darwin'])
    parser.add_argument('arch', choices=['amd64', 'arm64'])
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    build(args.system, args.arch, args.output, alpha.host_platform())
