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
lan_device() {
	case "$1" in
		lan|alias) printf '%s\n' "${test_device-br-home.20}" ;;
		iot) echo br-iot ;;
		*) return 1 ;;
	esac
}
config_get_bool() { config_get "$@"; }
config_get() {
	case "$3" in
		enabled) enabled=${test_enabled:-1} ;;
		restart_at) restart_at=${test_restart:-} ;;
		tun_enabled) tun_enabled=${test_tun:-$4} ;;
		router_proxy) router_proxy=${test_router:-$4} ;;
		lan_proxy) lan_proxy=${test_lan_proxy:-$4} ;;
		lan_inbound_interface) networks=${test_networks:-$4} ;;
		include_mac) include_mac=${test_include:-$4} ;;
		exclude_mac) exclude_mac=${test_exclude:-$4} ;;
		ipv6_proxy) ipv6_proxy=${test_ipv6:-$4} ;;
		allow_lan) allow_lan=${test_lan:-$4} ;;
		mixed_port) mixed_port=${test_port:-$4} ;;
		*) return 1 ;;
	esac
}

# This valid config has no proxies, providers, rules or TUN section.
test_tun=auto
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
unset test_tun
reload_service
"$CORE" yq -e '
	.tun.enable == true and .tun.auto-route == true and .tun.auto-redirect == true and
	.tun.auto-detect-interface == true and (.tun.include-interface | join(",")) == "lo,br-home.20" and
	.dns.enable == true and .tun.dns-mode == "hijack" and
	.tun.route-exclude-address-set[0] == "YumeBox-LAN" and
	.rule-providers.YumeBox-LAN.behavior == "ipcidr" and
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

test_router=0 test_networks="lan alias offline iot" test_ipv6=0 test_exclude=02:00:00:00:00:01 prepare_profile "$work/original"
"$CORE" yq -e '
	(.tun.include-interface | join(",")) == "br-home.20,br-iot" and
	.tun.exclude-mac-address[0] == "02:00:00:00:00:01" and .ipv6 == false
' "$RUN/next.yaml" >/dev/null
test_lan_proxy=0 prepare_profile "$work/original"
"$CORE" yq -e '(.tun.include-interface | join(",")) == "lo"' "$RUN/next.yaml" >/dev/null
for test_networks in wan wan6 loopback offline 'lan *'; do
	if prepare_profile "$work/original" 2>/dev/null; then exit 1; fi
done
unset test_networks
if test_include=broken prepare_profile "$work/original" 2>/dev/null; then exit 1; fi
if test_router=0 test_lan_proxy=0 prepare_profile "$work/original" 2>/dev/null; then exit 1; fi
test_tun=1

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
  route-exclude-address: [10.0.0.0/8]
dns: {enable: true, enhanced-mode: fake-ip}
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
	.tun.dns-mode == "hijack" and .dns.enhanced-mode == "fake-ip" and .allow-lan == false
' "$RUN/config.yaml" >/dev/null

# A nonzero routing mark conflicts with Mihomo's automatic mark mode.
# A private fake IP pool must not accidentally be sent to the real LAN.
for custom in 'routing-mark: 123' 'dns: {enable: true, fake-ip-range: 10.1.0.1/16}'; do
	printf '%s\n' "$custom" > "$work/custom"
	prepare_profile "$work/custom"
	"$CORE" yq -e '.tun.route-exclude-address-set == null and .tun.auto-redirect' "$RUN/next.yaml" >/dev/null
	if test_exclude=02:00:00:00:00:01 prepare_profile "$work/custom" 2>/dev/null; then
		echo 'Accepted a MAC bypass without mark-based UDP routing' >&2
		exit 1
	fi
done
printf 'dns: {enable: false}\n' > "$work/custom"
prepare_profile "$work/custom"
"$CORE" yq -e '.dns.enable == false and .tun.dns-mode == "disabled"' "$RUN/next.yaml" >/dev/null
printf 'dns: {listen: "0.0.0.0:1053"}\n' > "$work/custom"
prepare_profile "$work/custom"
"$CORE" yq -e '.dns.enable == null and .tun.dns-mode == "disabled"' "$RUN/next.yaml" >/dev/null

# A user's inline set with the same name belongs to the profile.
cat > "$work/custom" <<'EOF'
rule-providers:
  YumeBox-LAN: {type: inline, behavior: ipcidr, payload: [10.1.0.0/16]}
EOF
prepare_profile "$work/custom"
"$CORE" yq -e '
	.rule-providers.YumeBox-LAN.payload[0] == "10.1.0.0/16" and .tun.route-exclude-address-set == null
' "$RUN/next.yaml" >/dev/null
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

# A transient fw4 reload must not trigger a restart. Permanent faults are
# rate limited, and the daily schedule must only fire once in its minute.
config_load() { :; }
procd_running() { test "$*" = 'yumebox core'; }
procd_send_signal() { test "$*" = 'yumebox core TERM'; restarts=$((restarts + 1)); }
restarts=0
test_tun=1
healthy=0 check_routing
test "$restarts" = 0
test -s "$RUN/retry_after"
check_routing
test ! -e "$RUN/retry_after"
echo 0 > "$RUN/retry_after"
healthy=0 check_routing
healthy=0 check_routing
test "$restarts" = 1
date() { printf '2026-12-27T04:00\n'; }
test_restart=04:00
test_enabled=0 check_routing
test "$restarts" = 1
check_routing
check_routing
test "$restarts" = 2
