#!/bin/sh
# Exercise the service's staging path with a native Mihomo, without starting it.
set -eu

extra_command() { :; }
. "$(dirname "$0")/../yumebox/files/yumebox.init"
CORE=${1:?Pass the path to a native Mihomo binary}
OVERRIDE=${2:-$OVERRIDE}
root=$(cd "${TMPDIR:-/tmp}" && pwd -P)
work=$(mktemp -d "$root/yumebox.XXXXXXXX")
test "$(cd "$work" && pwd -P)" = "$root/${work##*/}"
trap 'rm -rf "$work"' EXIT
DATA="$work/data"
RUN="$work/run"
export YUMEBOX_JS_CACHE="$RUN/js-engine"
mkdir -p "$DATA" "$RUN/home"
procd_open_instance() { :; }
procd_close_instance() { :; }
procd_set_param() {
	if [ "$1" = command ]; then shift; command_line="$*"; fi
}
procd_append_param() {
	if [ "$1" = command ]; then shift; command_line="$command_line $*"; fi
}
rc_procd() {
	"$@"
	registered=1
}
running() { [ "${service_running:-0}" = 1 ]; }
stop() { stopped=1; rm -f "$RUN/config.yaml"; }
routing_ready() { [ "${healthy:-1}" = 1 ]; }
logger() { :; }
migrate_network() { :; }
# Do not inspect the build host's real sockets.
netstat() {
	case "$1" in
		-lxnp) echo "unix 2 [ ACC ] STREAM LISTENING 1 123/mihomo-alpha $RUN/api.sock" ;;
		-lnptu) printf '%s\n' "${sockets:-}" ;;
	esac
}
lan_device() { printf '%s\n' "${test_device-br-home.20}"; }
config_get() {
	case "$3" in
		tun_enabled) tun_enabled=${test_tun:-$4} ;;
		tun_auto_route) route=${test_route:-$4} ;;
		tun_auto_redirect) redirect=${test_redirect:-$4} ;;
		tun_auto_detect) detect=${test_detect:-$4} ;;
		tun_include_interface) include=${test_include:-$4} ;;
		tun_exclude_interface) omit=${test_omit:-$4} ;;
		bind_address) bind=${test_bind:-$4} ;;
		tcp_mode) tcp=${test_tcp:-$4} ;;
		udp_mode) udp=${test_udp:-$4} ;;
		proxy_enabled) intercept=${test_enabled:-$4} ;;
		router_proxy) router=${test_router:-$4} ;;
		lan_proxy) lan=${test_proxy_lan:-$4} ;;
		ipv4_proxy) echo "Unexpected legacy IPv4 switch" >&2; exit 1 ;;
		ipv6_proxy) v6=${test_v6:-$4} ;;
		http_port) http=${test_http:-$4} ;;
		socks_port) socks=${test_socks:-$4} ;;
		redir_port) redir=${test_redir:-$4} ;;
		tproxy_port) tproxy=${test_tproxy:-$4} ;;
		tun_stack) stack=${test_stack:-$4} ;;
		tun_device) name=${test_name:-$4} ;;
		tun_mtu) mtu=${test_mtu:-$4} ;;
		tun_strict_route) strict=${test_strict:-$4} ;;
		tun_dns_hijack) hijack=${test_hijack:-$4} ;;
		tun_route_exclude) exclude=${test_exclude:-$4} ;;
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
start_service
cmp "$work/original" "$RUN/config.yaml"
core_command="$CORE -d $RUN/home -f $RUN/config.yaml -ext-ctl-unix $RUN/api.sock"
test "$command_line" = "$core_command"

if [ -x "$OVERRIDE" ]; then
	# Use a valid rule that must be inserted before the source catch-all.
	printf 'mixed-port: 17890\nrules-end: ["DOMAIN,example.com,DIRECT"]\n' > "$DATA/default-override.yaml"
	printf 'mixed-port: 7890\nrules: ["MATCH,DIRECT"]\n' > "$work/with-rules"
	prepare_profile "$work/with-rules"
	"$CORE" yq -e '.["mixed-port"] == 17890 and .rules[0] == "DOMAIN,example.com,DIRECT" and .rules[1] == "MATCH,DIRECT"' "$RUN/next.yaml" >/dev/null
	cmp "$work/original" "$DATA/profile.yaml"
	printf 'rules: [\n' > "$DATA/default-override.yaml"
	if reload_service 2>/dev/null; then
		echo 'Accepted an invalid default override' >&2
		exit 1
	fi
	cmp "$work/original" "$RUN/config.yaml"
	rm -f "$DATA/default-override.yaml"
	reload_service
	cmp "$work/original" "$RUN/config.yaml"
fi

# Enabling TUN must also work when the key is absent.
test_tun=1
reload_service
"$CORE" yq -e '.tun.enable == true and (.tun | length) == 1' "$RUN/config.yaml" >/dev/null
test_route=1 test_redirect=1 test_detect=1 test_include=lo,br-home.20 test_omit='[]'
reload_service
"$CORE" yq -e '
	.tun.enable == true and .tun.auto-route == true and .tun.auto-redirect == true and
	.tun.stack == null and .tun.strict-route == null and .tun.mtu == null and .tun.device == null and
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
if test_include='br lan' reload_service 2>/dev/null; then
	echo 'Accepted an invalid interface' >&2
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
  device: profile0
  mtu: 1492
  strict-route: true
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
test_include=lo,br-lan
cp "$work/original" "$RUN/download.yaml"
replace_profile "$RUN/download.yaml"
cmp "$work/original" "$DATA/profile.yaml"
"$CORE" yq -e '
	.tun.auto-route and .tun.auto-redirect and .tun.auto-detect-interface and
	(.tun.include-interface | join(",")) == "lo,br-lan" and (.tun.exclude-interface | length) == 0 and
	.tun.stack == "system" and .tun.route-exclude-address[0] == "10.0.0.0/8" and
	.tun.strict-route == true and .tun.device == "profile0" and .tun.mtu == 1492 and
	.tun.dns-mode == "disabled" and .tun.dns-hijack[0] == "tcp://any:53" and
	.dns.enhanced-mode == "fake-ip" and .dns.nameserver[0] == "192.168.1.1" and
	.ipv6 == false and .allow-lan == false and (.rule-providers | length) == 1 and
	.rule-providers.local.payload[0] == "10.1.0.0/16" and .rules[0] == "RULE-SET,local,DIRECT"
' "$RUN/config.yaml" >/dev/null

# Explicit parameters apply only to the running TUN copy.
test_stack=mixed test_name=yb0 test_mtu=1400 test_strict=0 \
	test_hijack='any:53,tcp://any:53' test_exclude='192.168.0.0/16,fc00::/7' reload_service
"$CORE" yq -e '
	.tun.stack == "mixed" and .tun.mtu == 1400 and .tun.device == "yb0" and .tun.strict-route == false and
	(.tun.dns-hijack | join(",")) == "any:53,tcp://any:53" and
	(.tun.route-exclude-address | join(",")) == "192.168.0.0/16,fc00::/7" and
	.tun.auto-route and .tun.auto-redirect and .ipv6 == false
' "$RUN/config.yaml" >/dev/null
cmp "$work/original" "$DATA/profile.yaml"
cp "$RUN/config.yaml" "$work/previous"
for test_mtu in 1279 9001 001280 bad; do
	if reload_service 2>/dev/null; then exit 1; fi
done
unset test_mtu
for test_name in lo br-lan 'bad name' '0123456789abcdef'; do
	if reload_service 2>/dev/null; then exit 1; fi
done
unset test_name
if test_stack=unknown reload_service 2>/dev/null; then exit 1; fi
if test_strict=yes reload_service 2>/dev/null; then exit 1; fi
cmp "$work/previous" "$RUN/config.yaml"
unset test_route test_redirect test_detect test_include test_omit
test_stack=mixed test_mtu=1400 test_tun=auto reload_service
"$CORE" yq -e '.tun.mtu == 1400 and .tun.stack == "mixed" and .tun.auto-route == false' "$RUN/config.yaml" >/dev/null
test_tun=auto reload_service
cmp "$work/original" "$RUN/config.yaml"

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

printf 'allow-lan: false\nmixed-port: 7888\ntproxy-port: 7892\nredir-port: 7891\nipv6: true\ntun: {enable: false}\nexternal-controller: 0.0.0.0:9090\nsecret: test-token\n' > "$DATA/profile.yaml"
reload_service
test "$command_line" = "$core_command"
cmp "$DATA/profile.yaml" "$RUN/config.yaml"
test_enabled=1
test_tcp=tproxy test_udp=tproxy reload_service
test "$command_line" = "$TRANSPARENT run $core_command"
"$CORE" yq -e '.external-controller == "0.0.0.0:9090" and .secret == "test-token" and
	.tun.enable == false and .allow-lan == false and .mixed-port == 7888 and
	.listeners[0].type == "tproxy" and .listeners[0].port == 7892 and .listeners[0].udp and
	.routing-mark == 22850' "$RUN/config.yaml" >/dev/null
grep -qx 'tproxy tproxy 1 br-lan 1 1 0 7892' "$RUN/route"
test_tcp=tproxy test_udp=tproxy test_enabled=0 test_tproxy=7999 reload_service
cmp "$DATA/profile.yaml" "$RUN/config.yaml"
test ! -s "$RUN/route"
test_tcp=redirect test_udp=tproxy test_redir=7991 test_tproxy=7992 test_router=0 test_v6=0 reload_service
grep -qx 'redirect tproxy 0 br-lan 1 0 7991 7992' "$RUN/route"
test_tun=1 test_route=0 test_redirect=0 test_tcp=tproxy reload_service
"$CORE" yq -e '.tun.enable == false and (.tun | has("auto-route") | not)' "$RUN/config.yaml" >/dev/null
test_tun=1 test_route=1 test_redirect=1 test_tcp=tproxy reload_service
"$CORE" yq -e '.tun.enable == false and (.tun | has("auto-redirect") | not)' "$RUN/config.yaml" >/dev/null
test_enabled=0 test_tun=1 test_route=1 test_redirect=1 reload_service
"$CORE" yq -e '.tun.enable and .tun.auto-route and .tun.auto-redirect' "$RUN/config.yaml" >/dev/null
test ! -s "$RUN/route"
if test_enabled=0 test_tun=1 test_route=0 test_redirect=1 reload_service 2>/dev/null; then exit 1; fi
if test_tcp=redirect test_udp=redirect reload_service 2>/dev/null; then exit 1; fi
if test_tcp=tproxy test_tproxy=65536 reload_service 2>/dev/null; then exit 1; fi
if test_tcp=tproxy test_tproxy=7888 reload_service 2>/dev/null; then exit 1; fi
test_tcp=tproxy test_udp=tproxy prepare_profile "$work/custom"
grep -qx 'tproxy tproxy 1 br-lan 1 1 0 7895' "$RUN/next.route"
"$CORE" yq -e '.listeners[0].port == 7895 and .listeners[0].udp and .dns.enable == false' "$RUN/next.yaml" >/dev/null
grep -qx 'dns: {enable: false}' "$work/custom"
test_tcp=redirect test_udp=off prepare_profile "$work/custom"
grep -qx 'redirect off 1 br-lan 1 1 7892 0' "$RUN/next.route"
test_tcp=redirect test_udp=tproxy test_tproxy=7892 prepare_profile "$work/custom"
grep -qx 'redirect tproxy 1 br-lan 1 1 7893 7892' "$RUN/next.route"
printf 'mixed-port: 7892\nport: 7893\nsocks-port: 7894\nlisteners: [{name: custom, type: http, listen: "127.0.0.1", port: 7895}]\n' > "$work/reserved"
sockets='udp 0 0 :::7896 :::* 456/other
tcp 0 0 127.0.0.1:7897 0.0.0.0:* LISTEN 456/other
tcp 0 0 :::7898 :::* LISTEN 123/mihomo-alpha'
test_tcp=redirect test_udp=tproxy prepare_profile "$work/reserved"
grep -qx 'redirect tproxy 1 br-lan 1 1 7898 7899' "$RUN/next.route"
if test_tcp=tproxy test_tproxy=7897 prepare_profile "$work/custom" 2>/dev/null; then exit 1; fi
sockets=
printf 'dns: {enable: true, listen: "127.0.0.1:7895"}\n' > "$work/dns-port"
test_tcp=off test_udp=tproxy prepare_profile "$work/dns-port"
grep -qx 'off tproxy 1 br-lan 1 1 0 7896' "$RUN/next.route"
sockets=$(awk 'BEGIN { for (i=7895; i<=7999; i++) print "tcp 0 0 :::" i " :::* LISTEN 456/other" }')
if test_tcp=tproxy prepare_profile "$work/custom" 2>/dev/null; then exit 1; fi
sockets=
if test_router=0 test_proxy_lan=0 test_udp=tproxy reload_service 2>/dev/null; then exit 1; fi
test_enabled=0
reload_service
cmp "$DATA/profile.yaml" "$RUN/config.yaml"
test ! -s "$RUN/route"
test_socks=10081 test_http=10082 test_port=10083 reload_service
"$CORE" yq -e '.port == 10082 and .socks-port == 10081 and .mixed-port == 10083 and .allow-lan == false' "$RUN/config.yaml" >/dev/null
test_tun=1 test_route=auto reload_service
"$CORE" yq -e '.tun.enable and (.tun | has("auto-route") | not) and (.tun | has("auto-redirect") | not)' "$RUN/config.yaml" >/dev/null

PROFILE="$DATA/profile.yaml"
enabled=0
start() { :; }
sockets='tcp 0 0 127.0.0.1:7888 0.0.0.0:* LISTEN 456/other'
if reload_service 2>/dev/null; then echo 'accepted occupied inherited port' >&2; exit 1; fi
sockets='tcp 0 0 127.0.0.1:7888 0.0.0.0:* LISTEN 123/mihomo-alpha'
reload_service
if test_http=7888 reload_service 2>/dev/null; then echo 'accepted duplicate port offline' >&2; exit 1; fi
if test_enabled=1 test_udp=tproxy test_tproxy=7888 reload_service 2>/dev/null; then exit 1; fi
sockets='udp 0 0 :::7888 :::* 456/other'
if reload_service 2>/dev/null; then echo 'accepted occupied UDP port' >&2; exit 1; fi

# Interception disables even an inherited TUN without rewriting its routing options.
sockets=
cat > "$PROFILE" <<'EOF'
mixed-port: 7890
allow-lan: true
ipv6: false
tun: {enable: true, auto-route: true, auto-redirect: true, auto-detect-interface: false, include-interface: [lan0], mtu: 1420}
sniffer: {enable: false}
EOF
cp "$PROFILE" "$work/original"
test_enabled=1 test_tcp=tproxy test_udp=tproxy test_tproxy=7893 test_tun=0 prepare_profile "$PROFILE"
"$CORE" yq -e '.tun.enable == false and .tun.auto-route == true and .listeners[0].port == 7893 and .mixed-port == 7890' "$RUN/next.yaml" >/dev/null
grep -Eq '^tproxy tproxy 1 [^ ]+ 1 0 0 7893$' "$RUN/next.route"
test_enabled=1 test_tcp=tproxy test_udp=tproxy test_tproxy=7893 prepare_profile "$PROFILE"
"$CORE" yq -e '.tun.enable == false and .tun.auto-route == true and .tun.auto-redirect == true and
	.tun.auto-detect-interface == false and .tun.include-interface[0] == "lan0" and .tun.mtu == 1420 and .sniffer.enable == false' "$RUN/next.yaml" >/dev/null
cmp "$PROFILE" "$work/original"
test_enabled=1 test_tcp=redirect test_udp=off test_redir=7892 test_tun=1 prepare_profile "$PROFILE"
"$CORE" yq -e '.tun.enable == false and .listeners[0].type == "redir" and .tun.mtu == 1420' "$RUN/next.yaml" >/dev/null
test_redirect=0 test_bind=127.0.0.1 prepare_profile "$PROFILE"
"$CORE" yq -e '.tun.auto-route and .tun.auto-redirect == false and .tun.auto-detect-interface == false and
	.tun.include-interface[0] == "lan0" and .bind-address == "127.0.0.1"' "$RUN/next.yaml" >/dev/null
prepare_profile "$PROFILE"
cmp "$work/original" "$RUN/next.yaml"
cmp "$work/original" "$PROFILE"
printf 'listeners: [{name: original, type: tproxy, listen: "::", port: 7001, udp: true}]\n' > "$work/listener"
test_enabled=1 test_tcp=tproxy test_udp=tproxy prepare_profile "$work/listener"
"$CORE" yq -e '(.listeners | length) == 1 and .listeners[0].name == "original"' "$RUN/next.yaml" >/dev/null
grep -qx 'tproxy tproxy 1 br-lan 1 1 0 7001' "$RUN/next.route"
printf 'allow-lan: true\nmixed-port: 8000\n' > "$RUN/download.yaml"
if unattended=1 replace_profile "$RUN/download.yaml" 2>/dev/null; then exit 1; fi
cmp "$work/original" "$PROFILE"

# An automatic refresh cannot expose a new controller or remove its authentication.
printf 'external-controller: 0.0.0.0:9090\nsecret: test-token\n' > "$PROFILE"
printf 'external-controller: 0.0.0.0:9090\n' > "$RUN/download.yaml"
if unattended=1 replace_profile "$RUN/download.yaml" 2>/dev/null; then exit 1; fi
printf 'external-controller: 0.0.0.0:9091\nsecret: test-token\n' > "$RUN/download.yaml"
if unattended=1 replace_profile "$RUN/download.yaml" 2>/dev/null; then exit 1; fi
printf 'external-controller: 0.0.0.0:9090\nsecret: test-token\nrules: ["MATCH,DIRECT"]\n' > "$RUN/download.yaml"
unattended=1 replace_profile "$RUN/download.yaml"
cmp "$RUN/download.yaml" "$PROFILE"
