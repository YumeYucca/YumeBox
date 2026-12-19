#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-only
# Test a separate KWin instance without inheriting the active desktop session.
set -euo pipefail
cd "$(dirname "$0")/.."
export YUME_EXE="${1:-$PWD/dist/linux-amd64/yumebox-desktop}"
test -x "$YUME_EXE"
work=$(mktemp -d "$PWD/build/wayland-XXXXXXXX")
# D-Bus activated portal services may finish writing after the app exits.
cleanup() {
    for delay in 0.2 0.5 1; do
        sleep "$delay"
        if rm -rf -- "$work" 2>/dev/null; then
            return
        fi
    done
    rm -rf -- "$work"
}
trap cleanup EXIT
export XDG_RUNTIME_DIR="$work" XDG_CONFIG_HOME="$work/config" XDG_DATA_HOME="$work/data" XDG_CACHE_HOME="$work/cache"
export GIO_USE_VFS=local GTK_USE_PORTAL=0 XDG_SESSION_TYPE=wayland XDG_CURRENT_DESKTOP=KDE
export WAYLAND_DISPLAY=yumebox-test GDK_BACKEND=wayland LIBGL_ALWAYS_SOFTWARE=1
unset DISPLAY SESSION_MANAGER DBUS_SESSION_BUS_ADDRESS KDE_FULL_SESSION
export KWIN_COMPOSE=Q
dbus-run-session -- python3 -B - <<'PY'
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
                if 'set_title("YumeBox Desktop")' in log and '.ack_configure(' in log and '.attach(wl_buffer' in log:
                    print('KWin Wayland: YumeBox Desktop configured and attached a buffer')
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
PY
