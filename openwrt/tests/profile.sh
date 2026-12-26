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
rc_procd() { registered=1; }
running() { [ "${service_running:-0}" = 1 ]; }
stop() { stopped=1; rm -f "$RUN/config.yaml"; }
routing_ready() { [ "${healthy:-1}" = 1 ]; }
logger() { :; }
lan_device() { printf '%s\n' "${test_device-br-home.20}"; }
config_get() {
	case "$3" in
		tun_enabled) tun_enabled=${test_tun:-$4} ;;
		allow_lan) allow_lan=${test_lan:-$4} ;;
		mixed_port) mixed_port=${test_port:-$4} ;;
		*) return 1 ;;
	esac
}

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

# Enabling TUN must also work when the key is absent.
test_tun=1
reload_service
"$CORE" yq -e '
	.tun.enable == true and .tun.auto-route == true and .tun.auto-redirect == true and
	.tun.auto-detect-interface == true and (.tun.include-interface | join(",")) == "lo,br-home.20" and
	(has("dns") | not) and (has("ipv6") | not) and (has("rule-providers") | not) and
	(.tun | has("dns-mode") | not) and (.tun | has("route-exclude-address-set") | not) and
	.mixed-port == 7890 and (has("allow-lan") | not)
' "$RUN/config.yaml" >/dev/null
cmp "$work/original" "$DATA/profile.yaml"

# Do not accidentally redirect every interface if netifd has no LAN device.
cp "$RUN/config.yaml" "$work/previous"
service_running=1
stopped=0
if test_device='' reload_service 2>/dev/null; then
	echo 'Accepted an empty LAN device' >&2
	exit 1
fi
cmp "$work/previous" "$RUN/config.yaml"
test "$stopped" = 0

# Reapplying unchanged YAML restarts a damaged firewall, but leaves a
# healthy instance alone. A failed validation above must never stop it.
reload_service
test "$stopped" = 0
registered=0
healthy=0 reload_service
test "$stopped" = 1
test "$registered" = 1
cmp "$work/previous" "$RUN/config.yaml"
service_running=0

# Override desktop routing options on the runtime copy only. Keep the
# subscription's resolver, stack, bypasses and proxy port access policy.
cat > "$work/original" <<'EOF'
tun:
  enable: true
  auto-route: false
  auto-redirect: false
  auto-detect-interface: false
  exclude-interface: [br-lan]
  stack: system
  dns-mode: disabled
  dns-hijack: ["tcp://any:53"]
  route-exclude-address: [10.0.0.0/8]
dns: {enable: true, enhanced-mode: fake-ip, nameserver: [192.168.1.1]}
ipv6: false
rule-providers:
  local: {type: inline, behavior: ipcidr, payload: [10.1.0.0/16]}
rules: ["RULE-SET,local,DIRECT", "MATCH,REJECT"]
allow-lan: false
EOF
test_device=br-lan
cp "$work/original" "$RUN/download.yaml"
replace_profile "$RUN/download.yaml"
cmp "$work/original" "$DATA/profile.yaml"
"$CORE" yq -e '
	.tun.auto-route and .tun.auto-redirect and .tun.auto-detect-interface and
	(.tun.include-interface | join(",")) == "lo,br-lan" and .tun.exclude-interface == null and
	.tun.stack == "system" and .tun.route-exclude-address[0] == "10.0.0.0/8" and
	.tun.dns-mode == "disabled" and .tun.dns-hijack[0] == "tcp://any:53" and
	.dns.enhanced-mode == "fake-ip" and .dns.nameserver[0] == "192.168.1.1" and
	.ipv6 == false and .allow-lan == false and (.rule-providers | length) == 1 and
	.rule-providers.local.payload[0] == "10.1.0.0/16" and .rules[0] == "RULE-SET,local,DIRECT"
' "$RUN/config.yaml" >/dev/null

# Disabling the resolver in the original profile must also survive explicit TUN.
printf 'dns: {enable: false}\n' > "$work/custom"
prepare_profile "$work/custom"
"$CORE" yq -e '.dns.enable == false and (.tun | has("dns-mode") | not)' "$RUN/next.yaml" >/dev/null
test_tun=auto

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

# Override only the chosen fields, including on subsequent subscriptions.
test_tun=0
test_lan=1
test_port=7891
printf 'base: &base {enable: true, auto-route: false}\ntun: *base\ndns: {enable: false}\nallow-lan: false\nbind-address: 192.168.1.1\n' > "$work/original"
cp "$work/original" "$RUN/download.yaml"
replace_profile "$RUN/download.yaml"
cmp "$work/original" "$DATA/profile.yaml"
"$CORE" yq -e '
	.tun.enable == false and .base.enable == true and .tun.auto-route == false and
	(.tun | has("auto-redirect") | not) and (.tun | has("include-interface") | not) and
	.dns.enable == false and .allow-lan == true and .mixed-port == 7891 and
	.bind-address == "192.168.1.1"
' "$RUN/config.yaml" >/dev/null

cp "$RUN/config.yaml" "$work/previous"
for test_port in 0 65536 -1 abc; do
	if reload_service 2>/dev/null; then
		echo "Accepted invalid port $test_port" >&2
		exit 1
	fi
	cmp "$work/previous" "$RUN/config.yaml"
done
test_tun=auto
test_lan=auto
test_port=
reload_service
cmp "$work/original" "$RUN/config.yaml"
