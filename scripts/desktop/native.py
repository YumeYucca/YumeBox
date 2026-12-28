"""Build and package YumeBox for desktop targets from one host.

Targets are mygo GOOS/GOARCH pairs:

  darwin/arm64, darwin/amd64
  linux/amd64, linux/arm64
  windows/amd64, windows/arm64

macOS targets need a macOS host or the ARM64 Linux iDroid CI toolchain.
Linux packages need squashfs-tools. Windows builds produce NSIS and a
portable ZIP; cross-building on Linux amd64 produces only the ZIP.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import time
import zipfile
from xml.etree import ElementTree

import alpha
import override_tools

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import geo
from version import current

ROOT = alpha.ROOT
DIST = ROOT / 'dist'

ARCHES = {
    'darwin': ('arm64', 'amd64'),
    'linux': ('amd64', 'arm64'),
    'windows': ('amd64', 'arm64'),
}
TARGETS = {f'{system}/{arch}': (system, arch) for system, arches in ARCHES.items() for arch in arches}
MACOS_MIN = '13.0'
PE_MACHINE = {'amd64': 0x8664, 'arm64': 0xAA64}


def run(*args, cwd=ROOT, env=None):
    subprocess.run(args, cwd=cwd, env=env, check=True)


def configure_build_env():
    """Keep native builds within the memory of desktop machines.

    A full Mihomo build with gVisor spawns many compiler processes; on Windows
    a 24 GiB machine can run out of commit memory before they finish. Packages
    still build in parallel and only the huge packages run their SSA backend
    single-threaded (the vendored mygo/ui package alone exhausted the commit
    limit, VirtualAlloc errno 1455, with the default 4-way backend). The
    environment variables remain overridable.
    """
    jobs = max(1, min(os.cpu_count() or 1, 4))
    flags = os.environ.get('GOFLAGS', '').split()
    if not any(flag == '-p' or flag.startswith('-p=') for flag in flags):
        flags.append(f'-p={jobs}')
    if not any(flag.startswith('-gcflags') for flag in flags):
        flags.append('-gcflags=github.com/egoist/mygo/...=-c=1')
        flags.append('-gcflags=modernc.org/...=-c=1')
    os.environ['GOFLAGS'] = ' '.join(flags)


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
        if host == ('linux', 'arm64') and os.environ.get('IDROID_RUNNER'):
            return None
        if hsystem != 'darwin':
            return 'macOS targets need macOS or the ARM64 Linux iDroid toolchain'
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


def require_preflight(targets, host):
    problems = preflight(targets, host)
    if problems:
        print(f'Cannot build {", ".join(targets)} on {host[0]}/{host[1]}:', file=sys.stderr)
        for problem in problems:
            print('  - ' + problem, file=sys.stderr)
        raise SystemExit(2)


def preflight(targets, host):
    problems = []
    for target in targets:
        system, arch = TARGETS[target]
        problem = host_problem(system, arch, host)
        if problem:
            problems.append(f'{target}: {problem}')
    return problems


def build_network_helper(arch):
    binary = ROOT / 'build' / f'darwin-{arch}' / 'yumebox-network'
    binary.parent.mkdir(parents=True, exist_ok=True)
    cpu = 'x86_64' if arch == 'amd64' else arch
    command = ('xcrun', '--sdk', 'macosx', 'swiftc', '-O', '-target', f'{cpu}-apple-macos{MACOS_MIN}',
               'packaging/darwin/Network.swift', '-o', str(binary.relative_to(ROOT)))
    if os.environ.get('IDROID_RUNNER'):
        from idroid import guest
        guest(*command)
    else:
        run(*command)
    return binary


def pin_pkg(package):
    """Always install to /Applications.

    productbuild marks the app as relocatable, so Installer would replace any other
    copy it finds, such as one in Downloads.
    """
    with tempfile.TemporaryDirectory(prefix='.pkg-', dir=package.parent) as tmp:
        expanded, output = Path(tmp) / 'expanded', Path(tmp) / package.name
        run('pkgutil', '--expand', package, expanded)
        info, = expanded.glob('*.pkg/PackageInfo')
        tree = ElementTree.parse(info)
        for relocate in tree.getroot().findall('relocate'):
            relocate.clear()
        tree.write(info, encoding='utf-8', xml_declaration=True)
        run('pkgutil', '--flatten', expanded, output)
        os.replace(output, package)


def windows_payload(output, arch, config):
    folder = output / f'windows-{arch}'
    programs = [config['name'] + '.exe', alpha.binary_name('windows'), *override_tools.binary_names('windows')]
    files = programs + ['LICENSE'] + ['geo/' + name for name in geo.ASSETS]
    files.extend('licenses/' + path.name for path in sorted((ROOT / 'resources/licenses').glob('*.txt')))
    for asset in builtin_overrides():
        name = f'overrides/builtin/{asset.name}'
        if (folder / name).read_bytes() != asset.read_bytes():
            raise ValueError(f'Unexpected Android built-in override: {name}')
        files.append(name)
    for name in programs:
        with (folder / name).open('rb') as exe:
            if exe.read(2) != b'MZ':
                raise ValueError(f'Expected Windows executable: {name}')
            exe.seek(0x3c)
            exe.seek(int.from_bytes(exe.read(4), 'little'))
            if exe.read(4) != b'PE\x00\x00' or int.from_bytes(exe.read(2), 'little') != PE_MACHINE[arch]:
                raise ValueError(f'Expected PE {arch}: {name}')
    for name, digest in geo.ASSETS.items():
        if hashlib.sha256((folder / 'geo' / name).read_bytes()).hexdigest() != digest:
            raise ValueError(f'Unexpected Geo resource: {name}')
    return files


def portable_zip(output, arch, config, files):
    folder = output / f'windows-{arch}'
    filename = f"{config['slug']}-{staged_version(config)}-windows-{arch}-portable.zip"
    archive = output / filename
    with zipfile.ZipFile(archive, 'w', compression=zipfile.ZIP_DEFLATED) as bundle:
        bundle.writestr('portable.txt', 'Keep this file beside YumeBox.exe to store settings and profiles in data/.\n')
        for name in files:
            bundle.write(folder / name, name)
    with archive.open('rb') as package:
        checksum = hashlib.file_digest(package, 'sha256').hexdigest()
    (output / (filename + '.sha256')).write_text(f'{checksum}  {filename}\n', encoding='ascii')
    print(archive)


def installer_archive(name, url, digest):
    inputs = os.getenv('YUME_INPUTS')
    path = (Path(inputs) if inputs else ROOT / 'build') / name
    if not inputs and not path.exists():
        with tempfile.TemporaryDirectory(dir=path.parent) as tmp:
            part = Path(tmp) / name
            run('curl', '-fsSL', '--retry', '2', '--max-time', '90', url, '-o', part)
            if hashlib.sha256(part.read_bytes()).hexdigest() != digest:
                raise ValueError(f'Unexpected checksum for {name}')
            os.replace(part, path)
    elif hashlib.sha256(path.read_bytes()).hexdigest() != digest:
        raise ValueError(f'Unexpected checksum for {name}')
    return zipfile.ZipFile(path)


def nsis_compiler(stage):
    # Keep plug-ins private to this build, including during NSIS preprocessing.
    tools = stage / 'nsis-3.13'
    compiler = tools / 'Bin/makensis.exe'
    if compiler.is_file():
        return compiler
    with installer_archive(
        'nsis-3.13.zip',
        'https://github.com/egoist/mygo/releases/download/nsis-3.13/nsis-3.13.zip',
        'ba63dffc4410ee89193e1cb5a41989991bd77c61068da17e3156d136b7b0b3d8',
    ) as archive:
        archive.extractall(stage)
    with installer_archive(
        'nsis_tauri_utils-0.6.1.zip',
        'https://github.com/tauri-apps/nsis-tauri-utils/releases/download/nsis_tauri_utils-v0.6.1/nsis_tauri_utils.zip',
        '83aede92017ac290a7f2bd606b01950cab2c0e88093d5f2dc9d2ae83bd94db96',
    ) as archive:
        archive.extract('Plugins/x86-unicode/nsis_tauri_utils.dll', tools)
        (stage / 'nsis-tauri-utils.txt').write_bytes(archive.read('LICENSE_MIT'))
    return compiler


def installer_command(output, arch, config, stage, files, signer=None):
    folder = output / f'windows-{arch}'
    # Only package the validated portable payload, never an old installer or other dist files.
    compiler = nsis_compiler(stage)

    # Generate both sides from one allowlist. Never remove an entire user-selected directory.
    sources = {Path(name): folder / name for name in files}
    sources[Path('licenses/nsis-tauri-utils.txt')] = stage / 'nsis-tauri-utils.txt'
    with (stage / 'payload.nsh').open('w', encoding='utf-8-sig') as manifest:
        if signer:
            # NSIS embeds the uninstaller in setup, so it must be signed during compilation.
            print(f"""!uninstfinalize '{" ".join(signer)} "%1" && signtool verify /pa /tw "%1"' = 0""",
                  file=manifest)
        print('!macro InstallPayload', file=manifest)
        for dest, source in sources.items():
            print(f'  SetOutPath "{Path("$INSTDIR") / dest.parent}"', file=manifest)
            print(f'  File "{str(source).replace("$", "$$")}"', file=manifest)
        print('!macroend\n!macro RemovePayload', file=manifest)
        for dest in sources:
            print(f'  Delete "$INSTDIR\\{dest}"', file=manifest)
        directories = {parent for dest in sources for parent in dest.parents if parent != Path(".")}
        for directory in sorted(directories, key=lambda path: (-len(path.parts), path)):
            print(f'  RMDir "$INSTDIR\\{directory}"', file=manifest)
        print('!macroend', file=manifest)

    filename = f"{config['slug']}-setup-{config['version']}-{arch}.exe"
    return [compiler, '/V2', f'/DSTAGE={stage}', f'/DOUTPUT={folder / filename}',
            f"/DPRODUCT={config['name']}", f"/DVERSION={config['version']}",
            f"/DVERSION_CODE={config['versionCode']}", f"/DIDENTIFIER={config['identifier']}", f'/DARCH={arch}',
            f'/DSIZE_KB={sum(path.stat().st_size for path in sources.values()) // 1024}',
            ROOT / 'packaging/windows/YumeBox.nsi']


def package_windows(arch, config, stage, installer, thumbprint=None):
    files = windows_payload(DIST, arch, config)
    folder = DIST / f'windows-{arch}'
    signer = None
    if thumbprint is not None:
        if not re.fullmatch('[0-9A-Fa-f]{40}', thumbprint) or not installer:
            raise ValueError('Expected a Windows code signing certificate thumbprint')
        signer = ['signtool', 'sign', '/sha1', thumbprint, '/fd', 'SHA256',
                  '/tr', 'http://timestamp.digicert.com', '/td', 'SHA256']
        for name in files:
            if name.endswith('.exe'):
                run(*signer, folder / name)
                run('signtool', 'verify', '/pa', '/tw', folder / name)
    portable_zip(DIST, arch, config, files)
    if installer:
        run(*installer_command(DIST, arch, config, stage, files, signer))
        if signer:
            setup = folder / f"{config['slug']}-setup-{config['version']}-{arch}.exe"
            run(*signer, setup)
            run('signtool', 'verify', '/pa', '/tw', setup)


def write_linux_checksums():
    entries = []
    for folder in sorted(DIST.glob('linux-*')):
        for path in sorted(folder.iterdir()):
            if path.is_file() and (path.name.endswith('.tar.gz') or path.suffix in ('.deb', '.rpm', '.AppImage')):
                with path.open('rb') as package:
                    digest = hashlib.file_digest(package, 'sha256').hexdigest()
                entries.append(f'{digest}  ./{path.relative_to(DIST).as_posix()}')
    (DIST / 'SHA256SUMS').write_text('\n'.join(entries) + '\n', encoding='ascii')


WINDOWS_SERVICE = 'YumeBoxService'


def windows_service_binary(service):
    """Return the executable path of an installed Windows service, if any."""
    try:
        qc = subprocess.run(['sc.exe', 'qc', service], capture_output=True, text=True,
                            encoding='mbcs', errors='replace')
    except OSError:
        return ''
    if qc.returncode != 0:
        return ''
    for line in qc.stdout.splitlines():
        key, sep, value = line.partition(':')
        if sep and key.strip() == 'BINARY_PATH_NAME':
            value = value.strip()
            if value.startswith('"'):
                return value[1:].partition('"')[0]
            return value.split(' ', 1)[0]
    return ''


def windows_service_running(service):
    try:
        query = subprocess.run(['sc.exe', 'query', service], capture_output=True, text=True,
                               encoding='mbcs', errors='replace')
    except OSError:
        return False
    return query.returncode == 0 and 'RUNNING' in query.stdout


def stop_dev_windows_service(build):
    """Stop the kernel service when it runs the dev build's yumebox.exe.

    The service runs as LocalSystem in session 0, so it cannot be opened or
    terminated as a normal process and its image path is not matched by the
    snapshot below. Because its binary is the same build/yumebox.exe, leaving
    it running locks the file during the copy.
    """
    exe = os.path.normcase(os.path.realpath(build / 'yumebox.exe'))
    binary = windows_service_binary(WINDOWS_SERVICE)
    if not binary or os.path.normcase(os.path.realpath(binary)) != exe:
        return
    if not windows_service_running(WINDOWS_SERVICE):
        return
    stop = subprocess.run(['sc.exe', 'stop', WINDOWS_SERVICE], capture_output=True, text=True,
                          encoding='mbcs', errors='replace')
    if stop.returncode != 0:
        detail = (stop.stderr or stop.stdout).strip().splitlines()
        detail = detail[-1] if detail else ''
        message = (
            f'{WINDOWS_SERVICE} (Windows service) is running {binary}; '
            f'open an elevated terminal and run `sc stop {WINDOWS_SERVICE}` '
            '(or uninstall the kernel service in Settings), then retry --dev'
        )
        if detail:
            message += f' [{detail}]'
        raise SystemExit(message)
    deadline = time.time() + 10
    while windows_service_running(WINDOWS_SERVICE) and time.time() < deadline:
        time.sleep(0.2)
    print(f'Stopped Windows service: {WINDOWS_SERVICE}')


def stop_running_dev_binaries(build):
    """Stop a previous dev app and its kernel whose files live in build/.

    On Windows a running executable cannot be overwritten. A previous
    YumeBox instance (possibly left in the tray with its Mihomo kernel) would
    otherwise make --dev fail with WinError 32 when copying build/mihomo-*.exe
    or build/yumebox.exe. Only processes running those exact build outputs
    are stopped.
    """
    if os.name != 'nt':
        return
    stop_dev_windows_service(build)
    import ctypes
    from ctypes import wintypes

    names = {'yumebox.exe', alpha.binary_name('windows')}
    targets = {os.path.normcase(os.path.realpath(build / name)) for name in names}
    kernel32 = ctypes.WinDLL('kernel32', use_last_error=True)
    kernel32.CreateToolhelp32Snapshot.argtypes = [wintypes.DWORD, wintypes.DWORD]
    kernel32.CreateToolhelp32Snapshot.restype = wintypes.HANDLE
    kernel32.Process32FirstW.argtypes = [wintypes.HANDLE, ctypes.c_void_p]
    kernel32.Process32FirstW.restype = wintypes.BOOL
    kernel32.Process32NextW.argtypes = [wintypes.HANDLE, ctypes.c_void_p]
    kernel32.Process32NextW.restype = wintypes.BOOL
    kernel32.OpenProcess.argtypes = [wintypes.DWORD, wintypes.BOOL, wintypes.DWORD]
    kernel32.OpenProcess.restype = wintypes.HANDLE
    kernel32.QueryFullProcessImageNameW.argtypes = [wintypes.HANDLE, wintypes.DWORD, wintypes.LPWSTR, ctypes.POINTER(wintypes.DWORD)]
    kernel32.QueryFullProcessImageNameW.restype = wintypes.BOOL
    kernel32.TerminateProcess.argtypes = [wintypes.HANDLE, wintypes.UINT]
    kernel32.TerminateProcess.restype = wintypes.BOOL
    kernel32.CloseHandle.argtypes = [wintypes.HANDLE]

    class PROCESSENTRY32W(ctypes.Structure):
        _fields_ = [
            ('dwSize', wintypes.DWORD),
            ('cntUsage', wintypes.DWORD),
            ('th32ProcessID', wintypes.DWORD),
            ('th32DefaultHeapID', ctypes.c_void_p),
            ('th32ModuleID', wintypes.DWORD),
            ('cntThreads', wintypes.DWORD),
            ('th32ParentProcessID', wintypes.DWORD),
            ('pcPriClassBase', wintypes.LONG),
            ('dwFlags', wintypes.DWORD),
            ('szExeFile', wintypes.WCHAR * 260),
        ]

    snapshot = kernel32.CreateToolhelp32Snapshot(0x2, 0)
    if snapshot in (None, 0, -1, wintypes.HANDLE(-1).value):
        return
    stopped = []
    try:
        entry = PROCESSENTRY32W()
        entry.dwSize = ctypes.sizeof(PROCESSENTRY32W)
        ok = kernel32.Process32FirstW(snapshot, ctypes.byref(entry))
        while ok:
            handle = kernel32.OpenProcess(0x1000 | 0x0001, False, entry.th32ProcessID)
            if handle:
                try:
                    size = wintypes.DWORD(32768)
                    image = ctypes.create_unicode_buffer(size.value)
                    if kernel32.QueryFullProcessImageNameW(handle, 0, image, ctypes.byref(size)):
                        if os.path.normcase(os.path.realpath(image.value)) in targets:
                            if kernel32.TerminateProcess(handle, 1):
                                stopped.append(os.path.basename(image.value))
                finally:
                    kernel32.CloseHandle(handle)
            ok = kernel32.Process32NextW(snapshot, ctypes.byref(entry))
    finally:
        kernel32.CloseHandle(snapshot)
    if stopped:
        print('Stopped running dev process:', ', '.join(sorted(set(stopped))))
    deadline = time.time() + 5
    for path in [build / name for name in names]:
        while path.exists():
            try:
                with path.open('ab'):
                    break
            except PermissionError:
                if time.time() > deadline:
                    raise SystemExit(f'{path} is still in use; close YumeBox and its kernel (or stop the {WINDOWS_SERVICE} Windows service), then retry')
                time.sleep(0.1)


def app_config():
    config = json.loads((ROOT / 'mygo.json').read_text(encoding='utf8'))
    version = current()
    config.update(version=version['base'], versionName=version['name'], versionCode=version['code'])
    if version.get('desktopUpdates'):
        config['updateChannel'] = version['channel']
        if key := version.get('updatePublicKey'):
            # Windows and macOS are signed after mygo build. Sign the final payloads at publication.
            config['updates'] = dict(publicKey=key, github='YumeYucca/YumeBox', deltas=0)
    return config


def builtin_overrides():
    source = ROOT.parent / 'android/data/assets/overrides/builtin'
    return sorted(path for path in source.iterdir() if path.is_file())


def stage_builtin_overrides(output):
    target = output / 'overrides/builtin'
    target.mkdir(parents=True, exist_ok=True)
    for asset in builtin_overrides():
        shutil.copy2(asset, target / asset.name)


def dev_build(host, watch):
    """Prepare host resources for a local build or MyGo live reload."""
    system, arch = host
    target = f'{system}/{arch}'
    if target not in TARGETS:
        raise SystemExit(f'Unsupported development host {target}')
    require_preflight([target], host)
    build = ROOT / 'build'
    build.mkdir(exist_ok=True)
    if not watch:
        stop_running_dev_binaries(build)
    config = app_config()
    manifest = ROOT / 'mygo.json'
    if json.loads(manifest.read_text(encoding='utf8')) != config:
        manifest.write_text(json.dumps(config, indent=2, ensure_ascii=False) + '\n', encoding='utf8')
    geo.ensure(build / 'geo')
    cached = build / f'{system}-{arch}'
    kernel = alpha.build(system, arch, cached, host=host)
    output = ROOT / 'resources' / cached.name if watch else build
    output.mkdir(exist_ok=True)
    destination = output / kernel.name
    shutil.copy2(kernel, destination)
    destination.chmod(0o755)
    override_tools.build(system, arch, output, host)
    stage_builtin_overrides(output)
    if system == 'darwin':
        helper = build_network_helper(arch)
        shutil.copy2(helper, output / helper.name)
    if watch:
        run('go', 'tool', 'mygo', 'dev', '-background')
        return
    ext = '.exe' if system == 'windows' else ''
    executable = build / ('yumebox' + ext)
    run('go', 'build', '-trimpath', '-o', str(executable), cwd=ROOT)
    print('Built:', executable)


def staged_version(config):
    return f"{config['version']}.{config['versionCode']}"


def stage_app(stage, builds, config):
    # Keep Linux helpers out of native bundles and generated files out of the source tree.
    shutil.copytree(ROOT / 'internal', stage / 'internal')
    # Release staging supplies its own pinned platform binaries.
    resources = ROOT / 'resources'
    platforms = {f'{system}-{arch}' for system, arch in TARGETS.values()}
    shutil.copytree(resources, stage / 'resources',
                    ignore=lambda path, names: platforms if Path(path) == resources else ())
    for name in ('main.go', 'go.mod', 'go.sum'):
        shutil.copy2(ROOT / name, stage / name)
    staged = config.copy()
    # PE file versions and Linux package revisions use the numeric identity, not a branch name.
    code = config['versionCode']
    if any(system == 'windows' for system, _ in builds) and code > 65535:
        raise ValueError('Version code does not fit the fourth Windows version field')
    staged['version'] = staged_version(config)
    staged['macos'] = {
        'formats': ['dmg', 'pkg'],
        'infoPlist': {'CFBundleVersion': str(code), 'CFBundleShortVersionString': config['version']},
    }
    staged['resources'] = []
    (stage / 'mygo.json').write_text(json.dumps(staged), encoding='utf8')
    for (system, arch), paths in builds.items():
        target = stage / 'resources' / f'{system}-{arch}'
        target.mkdir(parents=True)
        shutil.copy2(ROOT / 'LICENSE', target)
        (target / 'geo').mkdir()
        for name in geo.ASSETS:
            shutil.copy2(ROOT / 'build/geo' / name, target / 'geo' / name)
        kernel = paths['kernel']
        shutil.copy2(kernel, target / kernel.name)
        for helper in paths['override']:
            shutil.copy2(helper, target / helper.name)
        stage_builtin_overrides(target)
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
    parser.add_argument('--sign-windows', choices=ARCHES['windows'],
                        help='sign an existing Windows build and repack both distributions')
    dev = parser.add_mutually_exclusive_group()
    dev.add_argument('--dev', action='store_true',
                     help='build the host binaries in place under build/ without packaging')
    dev.add_argument('--watch', action='store_true',
                     help='prepare host resources and start MyGo live reload in the background')
    args = parser.parse_args()
    if args.sign_windows:
        with tempfile.TemporaryDirectory(dir=ROOT / 'build') as tmp:
            package_windows(args.sign_windows, app_config(), Path(tmp), True, os.environ['YUME_SIGNER'])
        return
    os.environ.update(GOWORK='off')
    values = json.loads(subprocess.check_output(['go', 'env', '-json', 'GOVERSION', 'GOHOSTOS', 'GOHOSTARCH']))
    host = values['GOHOSTOS'], values['GOHOSTARCH']
    if args.list:
        for target, pair in TARGETS.items():
            problem = host_problem(*pair, host)
            print(f'{target:20} {"available" if problem is None else problem}')
        return
    if values['GOVERSION'] != 'go1.27.5':
        parser.error('Requires Go 1.27.5')
    if args.dev or args.watch:
        if args.platforms or args.windows_portable:
            parser.error('development modes cannot be combined with --platforms or --windows-portable')
        dev_build(host, args.watch)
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
    config = app_config()
    arches = [TARGETS[target] for target in targets]
    geo.ensure(ROOT / 'build/geo')
    destinations = {(system, arch): ROOT / 'build' / f'{system}-{arch}' for system, arch in arches}
    helpers = override_tools.build_all(destinations, host)
    builds = {}
    for (system, arch), cached in destinations.items():
        entry = {
            'kernel': alpha.build(system, arch, cached, host=host),
            'override': helpers[(system, arch)],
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
        flags = ['-skip-installer'] if any(system == 'windows' for system, _ in arches) else []
        run('go', 'tool', 'mygo', 'build', '-platform', ','.join(targets), *flags, '-o', DIST, cwd=stage)
        for system, arch in arches:
            folder = DIST / f'{system}-{arch}'
            if system == 'windows':
                package_windows(arch, config, stage, host[0] == 'windows')
            elif system == 'linux':
                from appimage import package
                package(folder, arch, staged_version(config))
            elif system == 'darwin':
                app = folder / f"{config['name']}.app"
                if host[0] == 'linux':
                    from idroid import package_macos
                    package_macos(app, arch, config, staged_version(config))
                    continue
                pin_pkg(folder / f"{config['slug']}-{staged_version(config)}-{arch}.pkg")
                archive = folder / f"{config['slug']}-{staged_version(config)}-macos-{arch}.zip"
                run('ditto', '-c', '-k', '--keepParent', app, archive)
    if any(system == 'linux' for system, _ in arches):
        write_linux_checksums()
    print('Built:', ', '.join(targets))


if __name__ == '__main__':
    main()
