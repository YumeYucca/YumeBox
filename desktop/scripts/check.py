"""Smoke-test packaged YumeBox builds on Linux.

  python3 scripts/check.py package   verify the Linux tarball and launch it under Xvfb
  python3 scripts/check.py wayland   launch a binary under a private KWin Wayland compositor
"""
import argparse
import hashlib
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import tempfile
import time

import alpha
import geo

ROOT = Path(__file__).resolve().parents[1]

X11_WINDOW_CHECK = r'''
import os
import subprocess
import time

with subprocess.Popen([os.environ['YUME_EXE']]) as proc:
    try:
        for _ in range(80):
            if proc.poll() is not None:
                raise RuntimeError(f'Early exit {proc.returncode}')
            windows = subprocess.check_output(['xwininfo', '-root', '-tree'], text=True)
            for line in windows.splitlines():
                if 'YumeBox' not in line:
                    continue
                detail = subprocess.check_output(['xwininfo', '-id', line.split()[0]], text=True)
                fields = dict(s.strip().split(': ', 1) for s in detail.splitlines() if ': ' in s)
                if fields.get('Map State') == 'IsViewable' and int(fields['Width']) >= 650 and int(fields['Height']) >= 540:
                    print(fields['Width'], fields['Height'], fields['Map State'])
                    raise SystemExit(0)
            time.sleep(0.15)
        raise RuntimeError('No mapped app')
    finally:
        proc.terminate()
'''

WAYLAND_CHECK = r'''
import os
import subprocess
import time
from pathlib import Path

root = Path(os.environ['XDG_RUNTIME_DIR'])
compositor = subprocess.Popen(['kwin_wayland', '--virtual', '--no-lockscreen',
                               '--no-global-shortcuts', '--width', '1440', '--height', '900',
                               '--socket', os.environ['WAYLAND_DISPLAY']])
try:
    for _ in range(100):
        if compositor.poll() is not None:
            raise RuntimeError('KWin failed to start')
        if (root / os.environ['WAYLAND_DISPLAY']).is_socket():
            break
        time.sleep(0.1)
    trace = root / 'wayland.log'
    with trace.open('w') as stream, subprocess.Popen([os.environ['YUME_EXE']],
            env=dict(os.environ, WAYLAND_DEBUG='client'), stderr=stream) as app:
        try:
            for _ in range(120):
                log = trace.read_text(errors='replace')
                if app.poll() is not None:
                    raise RuntimeError(log[-1200:])
                if 'set_title("YumeBox")' in log and '.ack_configure(' in log and '.attach(wl_buffer' in log:
                    print('KWin Wayland: YumeBox configured and attached a buffer')
                    break
                time.sleep(0.1)
            else:
                raise RuntimeError(log[-1200:])
        finally:
            app.terminate()
finally:
    compositor.terminate()
    try:
        compositor.wait(timeout=3)
    except subprocess.TimeoutExpired:
        compositor.kill()
        compositor.wait()
'''


def go_env(name):
    return subprocess.check_output(['go', 'env', name], text=True).strip()


def make_workdir(prefix):
    root = ROOT / 'build'
    root.mkdir(exist_ok=True)
    return Path(tempfile.mkdtemp(prefix=prefix + '-', dir=root))


def remove_workdir(work):
    # D-Bus activated portal services may finish writing after the app exits.
    for delay in (0.2, 0.5, 1):
        time.sleep(delay)
        try:
            shutil.rmtree(work)
            return
        except OSError:
            pass
    shutil.rmtree(work)


def require_same(expected, actual):
    if not actual.is_file() or expected.read_bytes() != actual.read_bytes():
        raise SystemExit(f'Packaged file differs from source: {actual}')


def verify_checksums():
    dist = ROOT / 'dist'
    lines = (dist / 'SHA256SUMS').read_text(encoding='ascii').splitlines()
    if not lines:
        raise SystemExit('dist/SHA256SUMS is empty')
    for line in lines:
        digest, relative = line.split('  ', 1)
        path = dist / relative.removeprefix('./')
        if hashlib.sha256(path.read_bytes()).hexdigest() != digest:
            raise SystemExit(f'Checksum mismatch: {relative}')


def check_package(args):
    verify_checksums()
    arch = go_env('GOARCH')
    archives = sorted((ROOT / 'dist' / f'linux-{arch}').glob('*.tar.gz'))
    if not archives:
        raise SystemExit(f'No Linux tarball under dist/linux-{arch}')
    work = make_workdir('package')
    try:
        with tarfile.open(archives[0]) as archive:
            archive.extractall(work, filter='data')
        for program in ('yumebox', *(alpha.binary_name('linux', b) for b in alpha.BRANCHES)):
            path = work / program
            if not path.is_file() or not os.access(path, os.X_OK):
                raise SystemExit(f'Expected executable {program}')
        if not (work / 'liboverride.so').is_file():
            raise SystemExit('Expected library liboverride.so')
        require_same(ROOT / 'LICENSE', work / 'LICENSE')
        for license in sorted((ROOT / 'resources/licenses').glob('*.txt')):
            require_same(license, work / 'licenses' / license.name)
        for name in geo.ASSETS:
            require_same(ROOT / 'build/geo' / name, work / 'geo' / name)
        runtime = work / 'runtime'
        runtime.mkdir()
        runtime.chmod(0o700)
        env = dict(os.environ,
                   YUME_EXE=str(work / 'yumebox'),
                   XDG_RUNTIME_DIR=str(runtime),
                   XDG_DATA_HOME=str(work / 'data'),
                   XDG_CONFIG_HOME=str(work / 'config'),
                   XDG_CACHE_HOME=str(work / 'cache'),
                   GDK_BACKEND='x11', GIO_USE_VFS='local', GTK_USE_PORTAL='0')
        subprocess.run(['dbus-run-session', '--', 'xvfb-run', '-a', '-s', '-screen 0 1380x900x24',
                        sys.executable, '-B', '-c', X11_WINDOW_CHECK], env=env, check=True)
    finally:
        remove_workdir(work)


def check_wayland(args):
    exe = Path(args.executable).resolve() if args.executable else (
        ROOT / 'dist' / f'linux-{go_env("GOARCH")}' / 'yumebox')
    if not exe.is_file() or not os.access(exe, os.X_OK):
        raise SystemExit(f'Not executable: {exe}')
    work = make_workdir('wayland')
    try:
        env = dict(os.environ,
                   YUME_EXE=str(exe),
                   XDG_RUNTIME_DIR=str(work),
                   XDG_CONFIG_HOME=str(work / 'config'),
                   XDG_DATA_HOME=str(work / 'data'),
                   XDG_CACHE_HOME=str(work / 'cache'),
                   GIO_USE_VFS='local', GTK_USE_PORTAL='0',
                   XDG_SESSION_TYPE='wayland', XDG_CURRENT_DESKTOP='KDE',
                   WAYLAND_DISPLAY='yumebox-test', GDK_BACKEND='wayland',
                   LIBGL_ALWAYS_SOFTWARE='1', KWIN_COMPOSE='Q')
        for name in ('DISPLAY', 'SESSION_MANAGER', 'DBUS_SESSION_BUS_ADDRESS', 'KDE_FULL_SESSION'):
            env.pop(name, None)
        subprocess.run(['dbus-run-session', '--', sys.executable, '-B', '-c', WAYLAND_CHECK],
                       env=env, check=True)
    finally:
        remove_workdir(work)


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    commands = parser.add_subparsers(dest='command', required=True)
    commands.add_parser('package', help='verify dist/ and launch the Linux build under Xvfb')
    wayland = commands.add_parser('wayland', help='launch under a private KWin Wayland compositor')
    wayland.add_argument('executable', nargs='?', help='binary to test (default: dist/linux-<arch>/yumebox)')
    args = parser.parse_args()
    if args.command == 'package':
        check_package(args)
    else:
        check_wayland(args)


if __name__ == '__main__':
    main()
