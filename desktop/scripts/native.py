"""Build the native installer, or cross-build the Windows portable ZIP on Linux."""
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
WIN_TARGET = 'x86_64-pc-windows-gnu'


def run(*args, cwd=ROOT, env=None):
    subprocess.run(args, cwd=cwd, env=env, check=True)


def portable_zip(output, config):
    folder = output / 'windows-amd64'
    programs = [config['name'] + '.exe', 'mihomo.exe', 'override.exe']
    files = programs + ['LICENSE'] + ['geo/' + name for name in geo.ASSETS]
    files.extend('licenses/' + name + '.txt' for name in ('Lucide', 'MyGo', 'Mihomo'))
    for name in programs:
        with (folder / name).open('rb') as exe:
            if exe.read(2) != b'MZ':
                raise ValueError(f'Expected Windows executable: {name}')
            exe.seek(0x3c)
            exe.seek(int.from_bytes(exe.read(4), 'little'))
            if exe.read(6) != b'PE\x00\x00\x64\x86':
                raise ValueError(f'Expected PE amd64: {name}')
    for name, digest in geo.ASSETS.items():
        if hashlib.sha256((folder / 'geo' / name).read_bytes()).hexdigest() != digest:
            raise ValueError(f'Unexpected Geo resource: {name}')
    filename = f"{config['slug']}-{config['version']}-windows-amd64.zip"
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


def stage_app(stage, system, arch, rust_target, cross):
    # Keep Linux helpers out of native bundles and generated files out of the source tree.
    for name in ('internal', 'resources'):
        shutil.copytree(ROOT / name, stage / name)
    for name in ('main.go', 'go.mod', 'go.sum'):
        shutil.copy2(ROOT / name, stage)
    config = json.loads((ROOT / 'mygo.json').read_text(encoding='utf8'))
    config['resources'] = []
    (stage / 'mygo.json').write_text(json.dumps(config), encoding='utf8')
    resources = stage / 'resources' / f'{system}-{arch}'
    resources.mkdir(parents=True)
    ext = '.exe' if system == 'windows' else ''
    shutil.copy2(ROOT / 'LICENSE', resources)
    (resources / 'geo').mkdir()
    for name in geo.ASSETS:
        shutil.copy2(ROOT / 'build/geo' / name, resources / 'geo')
    shutil.copy2(ROOT / 'build' / ('mihomo' + ext), resources)
    shutil.copy2(rust_target / 'release' / ('override' + ext), resources)
    if system == 'darwin':
        run('xcrun', 'swiftc', '-O', 'packaging/darwin/Network.swift', '-o', resources / 'yumebox-network')
    vet_env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED='0') if cross else None
    run('go', 'vet', './...', cwd=stage, env=vet_env)
    if not cross:
        run('go', 'test', './...', cwd=stage)
    output = stage / 'out' if cross else DIST
    flags = ['-skip-installer'] if cross else []
    run('go', 'tool', 'mygo', 'build', '-platform', f'{system}/{arch}', *flags, '-o', output, cwd=stage)
    if cross:
        portable_zip(output, config)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--windows-portable', action='store_true', help='build the x64 ZIP using MinGW-w64')
    cross = parser.parse_args().windows_portable
    os.environ.update(GOTOOLCHAIN='local', GOWORK='off')
    values = json.loads(subprocess.check_output(['go', 'env', '-json', 'GOVERSION', 'GOHOSTOS', 'GOHOSTARCH']))
    host = values['GOHOSTOS'], values['GOHOSTARCH']
    if values['GOVERSION'] != 'go1.27.5':
        parser.error('Requires Go 1.27.5')
    if cross and host != ('linux', 'amd64'):
        parser.error('--windows-portable requires Linux amd64')
    if not cross and host not in [('windows', 'amd64'), ('darwin', 'arm64')]:
        parser.error('Requires native Windows x64 or macOS arm64')
    system, arch = ('windows', 'amd64') if cross else host
    alpha.build(system, arch)
    run(sys.executable, '-B', 'scripts/geo.py')
    rust_target = ROOT / 'build' / f'rust-{system}-{arch}'
    flags = ['--target', WIN_TARGET] if cross else []
    run('cargo', 'build', '--manifest-path', 'native/override/Cargo.toml', '--locked',
        '--release', '--target-dir', rust_target, '--bin', 'override', *flags)
    if cross:
        rust_target = rust_target / WIN_TARGET
    with tempfile.TemporaryDirectory(prefix='.stage-', dir=ROOT / 'build') as tmp:
        stage_app(Path(tmp), system, arch, rust_target, cross)


if __name__ == '__main__':
    main()
