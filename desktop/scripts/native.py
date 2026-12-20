"""Build and package YumeBox for desktop targets from one host.

Targets are mygo GOOS/GOARCH pairs:

  darwin/arm64, darwin/amd64, darwin/universal
  linux/amd64, linux/arm64
  windows/amd64, windows/arm64

macOS targets need a macOS host (Swift helper, signing, disk image). Linux
targets need a Linux host. Windows targets need a Windows host; Linux amd64
also cross-builds windows/amd64 with MinGW-w64, skipping the NSIS installer
and writing a portable ZIP instead.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import zipfile

import alpha
import geo

ROOT = Path(__file__).resolve().parents[1]
DIST = ROOT / 'dist'

TARGETS = (
    'darwin/arm64', 'darwin/amd64', 'darwin/universal',
    'linux/amd64', 'linux/arm64',
    'windows/amd64', 'windows/arm64',
)
ARCHES = {
    'darwin': ('arm64', 'amd64'),
    'linux': ('amd64', 'arm64'),
    'windows': ('amd64', 'arm64'),
}
MACOS_MIN = '13.0'
PE_MACHINE = {'amd64': b'\x64\x86', 'arm64': b'\xaa\x64'}


def run(*args, cwd=ROOT, env=None):
    subprocess.run(args, cwd=cwd, env=env, check=True)


def configure_build_env():
    """Keep native builds within the memory of desktop machines.

    A full Mihomo build with gVisor and a release override build with Boa
    each spawn many compiler processes; on Windows a 24 GiB machine can run
    out of commit memory before they finish. Serializing the compilers keeps
    the peak bounded. The environment variables remain overridable.
    """
    os.environ.setdefault('CARGO_BUILD_JOBS', '1')
    flags = os.environ.get('GOFLAGS', '').split()
    if not any(flag == '-p' or flag.startswith('-p=') for flag in flags):
        flags.append('-p=1')
        os.environ['GOFLAGS'] = ' '.join(flags)


def expand(target):
    system, arch = target.split('/')
    if system == 'darwin' and arch == 'universal':
        return [('darwin', 'arm64'), ('darwin', 'amd64')]
    return [(system, arch)]


def parse_targets(raw):
    targets = [item.strip() for item in raw.split(',') if item.strip()]
    if not targets:
        raise ValueError('at least one target is required')
    for target in targets:
        if target not in TARGETS:
            raise ValueError(f'unsupported target {target!r}; choose from {", ".join(TARGETS)}')
    return list(dict.fromkeys(targets))


def host_problem(system, arch, host):
    hsystem = host[0]
    if system == 'darwin':
        if hsystem != 'darwin':
            return 'macOS targets need a macOS host (Swift helper, signing, DMG)'
        if shutil.which('xcrun') is None:
            return 'macOS targets need xcrun (Xcode Command Line Tools)'
        return None
    if system == 'linux':
        if hsystem != 'linux':
            return 'Linux targets need a Linux host'
        return None
    if hsystem == 'windows':
        return None
    if hsystem == 'linux' and arch == 'amd64':
        if shutil.which('x86_64-w64-mingw32-gcc') is None:
            return 'cross-building Windows needs MinGW-w64 (x86_64-w64-mingw32-gcc)'
        return None
    return 'Windows targets need a Windows host, or Linux amd64 with MinGW-w64 for amd64'


def host_rust_triple():
    output = subprocess.check_output(['rustc', '-vV'], text=True)
    for line in output.splitlines():
        if line.startswith('host: '):
            return line.split(': ', 1)[1].strip()
    raise RuntimeError('rustc did not report a host triple')


def rust_target(system, arch, host, host_triple):
    if (system, arch) == host:
        return host_triple
    if system == 'darwin':
        return {'arm64': 'aarch64-apple-darwin', 'amd64': 'x86_64-apple-darwin'}[arch]
    if system == 'linux':
        return {'amd64': 'x86_64-unknown-linux-gnu', 'arm64': 'aarch64-unknown-linux-gnu'}[arch]
    if host[0] == 'windows':
        return {'amd64': 'x86_64-pc-windows-msvc', 'arm64': 'aarch64-pc-windows-msvc'}[arch]
    if host == ('linux', 'amd64') and arch == 'amd64':
        return 'x86_64-pc-windows-gnu'
    raise ValueError(f'no Rust target for {system}/{arch} on {"".join(host)}')


def require_preflight(targets, host):
    problems = preflight(targets, host)
    if problems:
        print(f'Cannot build {", ".join(targets)} on {host[0]}/{host[1]}:', file=sys.stderr)
        for problem in problems:
            print('  - ' + problem, file=sys.stderr)
        raise SystemExit(2)


def preflight(targets, host):
    problems = []
    if shutil.which('cargo') is None or shutil.which('rustc') is None:
        problems.append('Rust toolchain (cargo and rustc) is required for the override library')
        return problems
    host_triple = host_rust_triple()
    sysroot = Path(subprocess.check_output(['rustc', '--print', 'sysroot'], text=True).strip())
    seen = set()
    for target in targets:
        for system, arch in expand(target):
            if (system, arch) in seen:
                continue
            seen.add((system, arch))
            problem = host_problem(system, arch, host)
            if problem:
                problems.append(f'{system}/{arch}: {problem}')
                continue
            triple = rust_target(system, arch, host, host_triple)
            if not (sysroot / 'lib' / 'rustlib' / triple).is_dir():
                problems.append(f'{system}/{arch}: Rust target {triple} is not installed (rustup target add {triple})')
    return problems


def cross_linker_env(system, arch, triple, host):
    if system != 'linux' or host[0] != 'linux' or host[1] == arch:
        return {}
    name = 'CARGO_TARGET_' + triple.upper().replace('-', '_').replace('.', '_') + '_LINKER'
    if os.environ.get(name):
        return {}
    linker = {'arm64': 'aarch64-linux-gnu-gcc', 'amd64': 'x86_64-linux-gnu-gcc'}.get(arch)
    if linker and shutil.which(linker):
        return {name: linker}
    return {}


def override_library_name(system):
    if system == 'windows':
        return 'override.dll'
    if system == 'darwin':
        return 'liboverride.dylib'
    return 'liboverride.so'


def cargo_build(manifest, system, arch, triple, host):
    target_dir = ROOT / 'build' / f'rust-{system}-{arch}'
    env = dict(os.environ, **cross_linker_env(system, arch, triple, host))
    args = ['cargo', 'build', '--manifest-path', str(ROOT / manifest), '--locked',
            '--release', '--target', triple, '--target-dir', str(target_dir), '--lib']
    run(*args, env=env)
    name = override_library_name(system)
    binary = target_dir / triple / 'release' / name
    if not binary.is_file():
        raise FileNotFoundError(f'cargo did not produce {binary}')
    return binary


def build_network_helper(arch):
    binary = ROOT / 'build' / f'darwin-{arch}' / 'yumebox-network'
    binary.parent.mkdir(parents=True, exist_ok=True)
    run('xcrun', '--sdk', 'macosx', 'swiftc', '-O', '-target', f'{arch}-apple-macos{MACOS_MIN}',
        'packaging/darwin/Network.swift', '-o', str(binary))
    return binary


def portable_zip(output, arch, config):
    folder = output / f'windows-{arch}'
    programs = [config['name'] + '.exe'] + [alpha.binary_name('windows', branch) for branch in alpha.BRANCHES]
    libraries = [override_library_name('windows')]
    files = programs + libraries + ['LICENSE'] + ['geo/' + name for name in geo.ASSETS]
    files.extend('licenses/' + path.name for path in sorted((ROOT / 'resources/licenses').glob('*.txt')))
    for name in programs + libraries:
        with (folder / name).open('rb') as exe:
            if exe.read(2) != b'MZ':
                raise ValueError(f'Expected Windows executable or library: {name}')
            exe.seek(0x3c)
            exe.seek(int.from_bytes(exe.read(4), 'little'))
            if exe.read(6) != b'PE\x00\x00' + PE_MACHINE[arch]:
                raise ValueError(f'Expected PE {arch}: {name}')
    for name, digest in geo.ASSETS.items():
        if hashlib.sha256((folder / 'geo' / name).read_bytes()).hexdigest() != digest:
            raise ValueError(f'Unexpected Geo resource: {name}')
    filename = f"{config['slug']}-{config['version']}-windows-{arch}.zip"
    archive = output / filename
    with zipfile.ZipFile(archive, 'w', compression=zipfile.ZIP_DEFLATED) as bundle:
        for name in files:
            bundle.write(folder / name, name)
    checksum = hashlib.sha256(archive.read_bytes()).hexdigest()
    manifest = output / (filename + '.sha256')
    manifest.write_text(f'{checksum}  {filename}\n', encoding='ascii')
    DIST.mkdir(exist_ok=True)
    os.replace(archive, DIST / filename)
    os.replace(manifest, DIST / manifest.name)
    print(DIST / filename)


def write_linux_checksums():
    entries = []
    for folder in sorted(DIST.glob('linux-*')):
        for path in sorted(folder.iterdir()):
            if path.is_file() and (path.name.endswith('.tar.gz') or path.suffix in ('.deb', '.rpm')):
                digest = hashlib.sha256(path.read_bytes()).hexdigest()
                entries.append(f'{digest}  ./{path.relative_to(DIST).as_posix()}')
    (DIST / 'SHA256SUMS').write_text('\n'.join(entries) + '\n', encoding='ascii')


def dev_build(host, host_triple):
    """Build host binaries in place under build/ for a quick local run."""
    system, arch = host
    target = f'{system}/{arch}'
    if target not in TARGETS:
        raise SystemExit(f'--dev does not support host {target}')
    require_preflight([target], host)
    build = ROOT / 'build'
    build.mkdir(exist_ok=True)
    geo.ensure(build / 'geo')
    cached = build / f'{system}-{arch}'
    alpha.ensure(system, arch, cached, host=host)
    for branch in alpha.BRANCHES:
        name = alpha.binary_name(system, branch)
        destination = build / name
        shutil.copy2(cached / name, destination)
        destination.chmod(0o755)
    triple = rust_target(system, arch, host, host_triple)
    override = cargo_build('native/override/Cargo.toml', system, arch, triple, host)
    ext = '.exe' if system == 'windows' else ''
    destination = build / override_library_name(system)
    shutil.copy2(override, destination)
    destination.chmod(0o755)
    if system == 'darwin':
        build_network_helper(arch)
    executable = build / ('yumebox' + ext)
    run('go', 'build', '-trimpath', '-o', str(executable), cwd=ROOT)
    print('Built:', executable)


def stage_app(stage, builds, config):
    # Keep Linux helpers out of native bundles and generated files out of the source tree.
    for name in ('internal', 'resources'):
        shutil.copytree(ROOT / name, stage / name)
    for name in ('main.go', 'go.mod', 'go.sum'):
        shutil.copy2(ROOT / name, stage / name)
    staged = json.loads(json.dumps(config))
    staged['resources'] = []
    (stage / 'mygo.json').write_text(json.dumps(staged), encoding='utf8')
    for (system, arch), paths in builds.items():
        target = stage / 'resources' / f'{system}-{arch}'
        target.mkdir(parents=True)
        shutil.copy2(ROOT / 'LICENSE', target)
        (target / 'geo').mkdir()
        for name in geo.ASSETS:
            shutil.copy2(ROOT / 'build/geo' / name, target / 'geo' / name)
        for branch in alpha.BRANCHES:
            name = alpha.binary_name(system, branch)
            shutil.copy2(ROOT / 'build' / f'{system}-{arch}' / name, target / name)
        shutil.copy2(paths['override'], target / override_library_name(system))
        if system == 'darwin':
            shutil.copy2(paths['network'], target / 'yumebox-network')


def main():
    configure_build_env()
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument('--platforms', help='comma separated GOOS/GOARCH targets: ' + ', '.join(TARGETS)
                        + ' (default: the host target)')
    parser.add_argument('--windows-portable', action='store_true',
                        help='build the windows/amd64 portable ZIP on a Linux amd64 host')
    parser.add_argument('--list', action='store_true', help='show every target and whether this host can build it')
    parser.add_argument('--dev', action='store_true',
                        help='build the host binaries in place under build/ without packaging')
    args = parser.parse_args()
    os.environ.update(GOWORK='off')
    values = json.loads(subprocess.check_output(['go', 'env', '-json', 'GOVERSION', 'GOHOSTOS', 'GOHOSTARCH']))
    host = values['GOHOSTOS'], values['GOHOSTARCH']
    if args.list:
        for target in TARGETS:
            pair = expand(target)[0]
            problem = host_problem(*pair, host)
            print(f'{target:20} {"available" if problem is None else problem}')
        return
    if values['GOVERSION'] != 'go1.27.5':
        parser.error('Requires Go 1.27.5')
    if args.dev:
        if args.platforms or args.windows_portable:
            parser.error('--dev cannot be combined with --platforms or --windows-portable')
        dev_build(host, host_rust_triple())
        return
    if args.windows_portable and args.platforms:
        parser.error('--windows-portable cannot be combined with --platforms')
    if args.windows_portable:
        if host != ('linux', 'amd64'):
            parser.error('--windows-portable requires Linux amd64')
        raw = 'windows/amd64'
    else:
        raw = args.platforms or f'{host[0]}/{host[1]}'
    try:
        targets = parse_targets(raw)
    except ValueError as error:
        parser.error(str(error))
    require_preflight(targets, host)
    host_triple = host_rust_triple()
    config = json.loads((ROOT / 'mygo.json').read_text(encoding='utf8'))
    arches = list(dict.fromkeys(pair for target in targets for pair in expand(target)))
    geo.ensure(ROOT / 'build/geo')
    builds = {}
    for system, arch in arches:
        alpha.ensure(system, arch, ROOT / 'build' / f'{system}-{arch}', host=host)
        triple = rust_target(system, arch, host, host_triple)
        entry = {
            'override': cargo_build('native/override/Cargo.toml', system, arch, triple, host),
        }
        if system == 'darwin':
            entry['network'] = build_network_helper(arch)
        builds[(system, arch)] = entry
    with tempfile.TemporaryDirectory(prefix='.stage-', dir=ROOT / 'build') as tmp:
        stage = Path(tmp)
        stage_app(stage, builds, config)
        for system, arch in arches:
            env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED='0')
            run('go', 'vet', './...', cwd=stage, env=env)
        flags = ['-skip-installer'] if host[0] != 'windows' and any(system == 'windows' for system, _ in arches) else []
        run('go', 'tool', 'mygo', 'build', '-platform', ','.join(targets), *flags, '-o', DIST, cwd=stage)
    for system, arch in arches:
        if system == 'windows' and host[0] != 'windows':
            portable_zip(DIST, arch, config)
    if any(system == 'linux' for system, _ in arches):
        write_linux_checksums()
    print('Built:', ', '.join(targets))


if __name__ == '__main__':
    main()
