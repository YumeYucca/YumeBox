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
import time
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


def require_preflight(targets, host):
    problems = preflight(targets, host)
    if problems:
        print(f'Cannot build {", ".join(targets)} on {host[0]}/{host[1]}:', file=sys.stderr)
        for problem in problems:
            print('  - ' + problem, file=sys.stderr)
        raise SystemExit(2)


def preflight(targets, host):
    problems = []
    seen = set()
    for target in targets:
        for system, arch in expand(target):
            if (system, arch) in seen:
                continue
            seen.add((system, arch))
            problem = host_problem(system, arch, host)
            if problem:
                problems.append(f'{system}/{arch}: {problem}')
    return problems


def build_network_helper(arch):
    binary = ROOT / 'build' / f'darwin-{arch}' / 'yumebox-network'
    binary.parent.mkdir(parents=True, exist_ok=True)
    run('xcrun', '--sdk', 'macosx', 'swiftc', '-O', '-target', f'{arch}-apple-macos{MACOS_MIN}',
        'packaging/darwin/Network.swift', '-o', str(binary))
    return binary


def portable_zip(output, arch, config):
    folder = output / f'windows-{arch}'
    programs = [config['name'] + '.exe'] + [alpha.binary_name('windows', branch) for branch in alpha.BRANCHES]
    files = programs + ['LICENSE'] + ['geo/' + name for name in geo.ASSETS]
    files.extend('licenses/' + path.name for path in sorted((ROOT / 'resources/licenses').glob('*.txt')))
    for name in programs:
        with (folder / name).open('rb') as exe:
            if exe.read(2) != b'MZ':
                raise ValueError(f'Expected Windows executable: {name}')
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

    names = {'yumebox.exe'} | {alpha.binary_name('windows', branch) for branch in alpha.BRANCHES}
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
    geo.ensure(build / 'geo')
    cached = build / f'{system}-{arch}'
    alpha.ensure(system, arch, cached, host=host)
    output = ROOT / 'resources' / cached.name if watch else build
    output.mkdir(exist_ok=True)
    for branch in alpha.BRANCHES:
        name = alpha.binary_name(system, branch)
        destination = output / name
        shutil.copy2(cached / name, destination)
        destination.chmod(0o755)
    if system == 'darwin':
        helper = build_network_helper(arch)
        if watch:
            shutil.copy2(helper, output / helper.name)
    if watch:
        run('go', 'tool', 'mygo', 'dev', '-background')
        return
    ext = '.exe' if system == 'windows' else ''
    executable = build / ('yumebox' + ext)
    run('go', 'build', '-trimpath', '-o', str(executable), cwd=ROOT)
    print('Built:', executable)


def stage_app(stage, builds, config):
    # Keep Linux helpers out of native bundles and generated files out of the source tree.
    shutil.copytree(ROOT / 'internal', stage / 'internal')
    # Release staging supplies its own pinned platform binaries.
    resources = ROOT / 'resources'
    platforms = {f'{system}-{arch}' for system, arches in ARCHES.items() for arch in arches}
    shutil.copytree(resources, stage / 'resources',
                    ignore=lambda path, names: platforms if Path(path) == resources else ())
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
    dev = parser.add_mutually_exclusive_group()
    dev.add_argument('--dev', action='store_true',
                     help='build the host binaries in place under build/ without packaging')
    dev.add_argument('--watch', action='store_true',
                     help='prepare host resources and start MyGo live reload in the background')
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
    config = json.loads((ROOT / 'mygo.json').read_text(encoding='utf8'))
    arches = list(dict.fromkeys(pair for target in targets for pair in expand(target)))
    geo.ensure(ROOT / 'build/geo')
    builds = {}
    for system, arch in arches:
        alpha.ensure(system, arch, ROOT / 'build' / f'{system}-{arch}', host=host)
        entry = {}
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
