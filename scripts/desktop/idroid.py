"""Build Apple-only components in iDroid and package MyGo bundles on ARM64 Linux."""
import os
from pathlib import Path
import plistlib
import shutil
import struct
import subprocess
import tempfile
from xml.etree import ElementTree

from alpha import ROOT

GUEST_PATH = '/opt/yumebox/rust/bin:/opt/yumebox/go/bin:/usr/bin:/bin:/usr/sbin:/sbin'


def guest(*command, timeout=600):
    subprocess.run([
        os.environ['IDROID_RUNNER'], '--root', os.environ['IDROID_ROOT'],
        '--ikernel', os.environ['IDROID_IKERNEL'], '--timeout', str(timeout), '--',
        '/bin/bash', '-c', 'cd /work/workspace/desktop && exec "$@"', 'idroid', *command,
    ], check=True)


def guest_script(script, timeout=600):
    subprocess.run([
        os.environ['IDROID_RUNNER'], '--root', os.environ['IDROID_ROOT'],
        '--ikernel', os.environ['IDROID_IKERNEL'], '--timeout', str(timeout), '--',
        '/bin/bash', '-lc', script,
    ], check=True)


def build_overrides(arches):
    # A single Cargo process shares the host build scripts and limits concurrent
    # compilation across both targets without starting competing iDroid guests.
    cpus = {'amd64': 'x86_64', 'arm64': 'aarch64'}
    targets = ' '.join(f'--target {cpus[arch]}-apple-darwin' for arch in arches)
    cargo_home = os.environ.get('YUME_IDROID_CARGO_HOME', '/work/workspace/desktop/build/idroid-cargo')
    offline = '--offline' if os.environ.get('YUME_IDROID_CARGO_OFFLINE') == '1' else ''
    guest_script(f'''
set -euo pipefail
export PATH="{GUEST_PATH}"
export CARGO_HOME="{cargo_home}"
export GOMODCACHE="/work/workspace/desktop/build/idroid-gomod"
export CARGO_BUILD_JOBS="${{CARGO_BUILD_JOBS:-2}}"
export MACOSX_DEPLOYMENT_TARGET="13.0"
export SDKROOT="$(/usr/bin/xcrun --sdk macosx --show-sdk-path)"
command -v cargo >/dev/null
command -v go >/dev/null
if [[ '{offline}' == '--offline' ]]; then
  export GOPROXY=off
  for arch in {' '.join(arches)}; do
    (cd /work/workspace/override/yaml && GOOS=darwin GOARCH="$arch" CGO_ENABLED=0 go list -mod=readonly -deps ./cmd/yaml >/dev/null)
  done
fi
cargo build --release --locked {offline} --bin override \\
  --manifest-path /work/workspace/override/rust/Cargo.toml \\
  {targets} \\
  --target-dir /work/workspace/desktop/build/override-tools
''', timeout=1800 * len(arches))


def verify_bundle(app, arch, config):
    contents = app / 'Contents'
    with (contents / 'Info.plist').open('rb') as stream:
        info = plistlib.load(stream)
    if (info['CFBundleVersion'] != str(config['versionCode']) or
            info['CFBundleShortVersionString'] != config['version']):
        raise ValueError(f'Incorrect bundle version: {app}')
    cpu = {'amd64': 0x01000007, 'arm64': 0x0100000c}[arch]
    for path in ('MacOS/YumeBox', 'Resources/mihomo-alpha', 'Resources/yumebox-network',
                 'Resources/override', 'Resources/profile-yaml'):
        binary = contents / path
        with binary.open('rb') as stream:
            if stream.read(8) != struct.pack('<II', 0xfeedfacf, cpu) or not os.access(binary, os.X_OK):
                raise ValueError(f'Expected executable Mach-O for {arch}: {binary}')
    guest('/usr/bin/codesign', '--verify', '--strict', '--deep', str(app.relative_to(ROOT)))


def package_macos(app: Path, arch, config, revision):
    folder = app.parent
    stem = f"{config['slug']}-{revision}"
    for helper in ('mihomo-alpha', 'yumebox-network', 'override', 'profile-yaml'):
        subprocess.run(['rcodesign', 'sign', app / 'Contents/Resources' / helper], check=True)
    subprocess.run(['rcodesign', 'sign', app], check=True)
    verify_bundle(app, arch, config)

    # A headless guest cannot attach a writable disk image. Generate HFS+ and UDIF on Linux.
    subprocess.run(['mkdmg', '-app', app, '-output', folder / f'{stem}-{arch}.dmg'], check=True)
    package = folder / f'{stem}-{arch}.pkg'
    subprocess.run(['macospkg', 'product', package, '--component', f'{app}:/Applications'], check=True)
    with tempfile.TemporaryDirectory(dir=folder) as temp:
        expanded = Path(temp) / 'expanded'
        subprocess.run(['macospkg', 'expand', package, expanded], check=True)
        info, = expanded.glob('*.pkg/PackageInfo')
        root = ElementTree.parse(info).getroot()
        if root.get('install-location') != '/Applications' or root.findall('relocate/*'):
            raise ValueError(f'Installer must target /Applications without relocation: {package}')
    shutil.make_archive(str(folder / f'{stem}-macos-{arch}'), 'zip', folder, app.name)
