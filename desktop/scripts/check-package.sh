#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-only
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=local GOWORK=off
(cd dist && sha256sum -c SHA256SUMS)
work=$(mktemp -d "$PWD/build/package-XXXXXXXX")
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
archive=(dist/linux-amd64/*.tar.gz)
tar -xf "${archive[0]}" -C "$work"
for program in mihomo override yumebox-desktop yumebox-service; do
    test -x "$work/$program"
done
cmp LICENSE "$work/LICENSE"
for license in resources/licenses/*.txt; do
    cmp "$license" "$work/licenses/$(basename "$license")"
done
for geo in geoip.metadb geosite.dat country.mmdb GeoLite2-ASN.mmdb; do
    cmp "build/geo/$geo" "$work/geo/$geo"
done
YUME_TEST_ASSETS="$work" go test -count=1 -timeout=60s ./...
export YUME_EXE="$work/yumebox-desktop"
mkdir -m 700 "$work/runtime"
export XDG_RUNTIME_DIR="$work/runtime" XDG_DATA_HOME="$work/data" XDG_CONFIG_HOME="$work/config" XDG_CACHE_HOME="$work/cache"
export GDK_BACKEND=x11 GIO_USE_VFS=local GTK_USE_PORTAL=0
dbus-run-session -- xvfb-run -a -s '-screen 0 1380x900x24' python3 -B - <<'PY'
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
                if 'YumeBox Desktop' not in line:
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
PY
