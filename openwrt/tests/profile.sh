#!/bin/sh
# Exercise the service's staging path with a native Mihomo, without starting it.
set -eu

extra_command() { :; }
. "$(dirname "$0")/../yumebox/files/yumebox.init"
CORE=${1:?Pass the path to a native Mihomo binary}
root=$(cd "${TMPDIR:-/tmp}" && pwd -P)
work=$(mktemp -d "$root/yumebox.XXXXXXXX")
test "$(cd "$work" && pwd -P)" = "$root/${work##*/}"
trap 'rm -rf "$work"' EXIT
DATA="$work/data"
RUN="$work/run"
mkdir -p "$DATA" "$RUN/home"
rc_procd() { :; }
logger() { :; }

# This valid config has no proxies, providers, rules or TUN section.
printf '\357\273\277# keep this comment\r\nmixed-port: 7890\r\n' > "$work/original"
enabled=0
cp "$work/original" "$DATA/upload.yaml"
replace_profile "$DATA/upload.yaml"
cmp "$work/original" "$DATA/profile.yaml"
test ! -e "$RUN/config.yaml"

enabled=1
load_settings() { :; }
reload_service
cmp "$work/original" "$RUN/config.yaml"

# A subscription must preserve anchors, explicit booleans and the final byte.
printf 'tun: &tun\n  enable: true\n  auto-route: false\ndns: {enable: false}' > "$work/original"
cp "$work/original" "$RUN/download.yaml"
replace_profile "$RUN/download.yaml"
cmp "$work/original" "$DATA/profile.yaml"
cmp "$work/original" "$RUN/config.yaml"

printf 'rules: [' > "$DATA/upload.yaml"
if replace_profile "$DATA/upload.yaml" 2>/dev/null; then
	echo 'Accepted invalid YAML' >&2
	exit 1
fi
test ! -e "$RUN/next.yaml"
cmp "$work/original" "$DATA/profile.yaml"
cmp "$work/original" "$RUN/config.yaml"
