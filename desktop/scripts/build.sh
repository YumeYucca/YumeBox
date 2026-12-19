#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-only
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=local GOWORK=off
if [[ $(go env GOVERSION) != go1.27.5 || $(go env GOOS)/$(go env GOARCH) != linux/amd64 ]]; then
    echo 'This bundle requires Go 1.27.5 for Linux amd64.' >&2
    exit 1
fi
umask 022
mkdir -p build
export CARGO_TARGET_DIR="$PWD/build/rust"
case "${1:-build}" in
    build|package|test) ;;
    *) echo 'Usage: scripts/build.sh [build|test|package]' >&2; exit 2 ;;
esac
if [[ ! -x build/mihomo ]] || ! build/mihomo -v | grep -q 'alpha-148bb6b3'; then
    python3 -B scripts/alpha.py
fi
chmod 755 build/mihomo
python3 -B scripts/geo.py
cargo build --locked --manifest-path native/override/Cargo.toml --release --bin override
install -m755 build/rust/release/override build/override.new
mv build/override.new build/override
go build -trimpath -o build/yumebox-service ./cmd/service
chmod 755 build/yumebox-service
go build -trimpath -o build/yumebox-desktop .
if [[ ${1:-build} != build ]]; then
    packages=(. ./cmd/... ./internal/... ./resources)
    go vet "${packages[@]}"
    YUME_TEST_ASSETS="$PWD/build" go test -count=1 -timeout=60s "${packages[@]}"
fi
if [[ ${1:-build} == package ]]; then
    go tool mygo build -platform linux/amd64 -o dist
    (cd dist && find ./linux-amd64 -type f \( -name '*.deb' -o -name '*.rpm' -o -name '*.tar.gz' \) -print0 | sort -z | xargs -0 -r sha256sum > SHA256SUMS)
fi
