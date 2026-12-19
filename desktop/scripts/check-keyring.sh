#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-only
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p build
work=$(mktemp -d "$PWD/build/keyring-XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
go test -c -o "$work/verify-keyring" ./internal/ui
mkdir -m 700 "$work/runtime" "$work/data" "$work/config" "$work/cache"
env -i PATH=/usr/bin:/bin XDG_CONFIG_HOME="$work/config" XDG_RUNTIME_DIR="$work/runtime" XDG_DATA_HOME="$work/data" XDG_CACHE_HOME="$work/cache" YUME_TEST_KEYRING=private dbus-run-session -- bash -eu -c '
  head -c 36 /dev/urandom | base64 | gnome-keyring-daemon --unlock --components=secrets --control-directory="$XDG_RUNTIME_DIR/keyring" >/dev/null
  gnome-keyring-daemon --start --components=secrets --control-directory="$XDG_RUNTIME_DIR/keyring" >/dev/null
  "$1" -test.run=^TestIsolatedSecretService$ -test.timeout=15s -test.v
' _ "$work/verify-keyring"
