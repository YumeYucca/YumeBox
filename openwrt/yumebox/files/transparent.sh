#!/bin/sh
# Supervise only explicit Netfilter interception. A plain TUN or an untouched
# profile runs directly under procd and never enters this helper.
set -eu
umask 077
dir=/var/run/yumebox
mark=0x5943
table=10994
pref=10994
read -r tcp udp router lan v4 v6 redir tproxy < "$dir/route"
families=
[ "$v4" = 0 ] || families=4
[ "$v6" = 0 ] || families="$families 6"

ready() {
	cmp -s "$dir/route" "$dir/active" || return 1
	local rules
	rules=$(nft list table inet yumebox) || return 1
	echo "$rules" | grep -q 'chain guard {' || return 1
	if [ "$redir" != 0 ]; then
		echo "$rules" | grep -q "redirect to :$redir$" || return 1
		if [ "$router" = 1 ]; then echo "$rules" | grep -q 'chain redirect_output {' || return 1; fi
		if [ "$lan" != - ]; then echo "$rules" | grep -q 'chain redirect_prerouting {' || return 1; fi
	fi
	if [ "$tproxy" != 0 ]; then
		echo "$rules" | grep -q "tproxy to :$tproxy " || return 1
		echo "$rules" | grep -q "jump intercept" || return 1
		if [ "$router" = 1 ]; then echo "$rules" | grep -q 'chain output {' || return 1; fi
		for f in $families; do
			ip "-$f" rule show | grep -Eq "^$pref:.*fwmark $mark lookup $table$" || return 1
			ip "-$f" route show table "$table" | grep -q 'local .*dev lo' || return 1
		done
	fi
}

[ "$1" != ready ] || { ready; exit; }
[ "$1" = run ] || exit 1
shift
child=
cleanup() {
	trap - EXIT
	rm -f "$dir/active"
	if [ -f "$dir/own.nft" ]; then
		nft delete table inet yumebox 2>/dev/null || :
		rm -f "$dir/own.nft"
	fi
	for f in 4 6; do
		if [ -f "$dir/rule$f" ]; then
			ip "-$f" rule del pref "$pref" fwmark "$mark" lookup "$table" 2>/dev/null || :
			rm -f "$dir/rule$f"
		fi
		if [ -f "$dir/local$f" ]; then
			ip "-$f" route del local default dev lo table "$table" 2>/dev/null || :
			rm -f "$dir/local$f"
		fi
	done
	if [ -n "$child" ]; then
		kill -TERM "$child" 2>/dev/null || :
		wait "$child" || :
	fi
}

bypass() {
	[ "$v4" = 1 ] || echo 'meta nfproto ipv4 return'
	[ "$v6" = 1 ] || echo 'meta nfproto ipv6 return'
	echo 'ct direction reply return'
	echo 'fib daddr type != unicast return'
	echo 'ip daddr { 0.0.0.0/8, 10.0.0.0/8, 100.64.0.0/10, 127.0.0.0/8, 169.254.0.0/16, 172.16.0.0/12, 192.168.0.0/16, 224.0.0.0/3 } return'
	echo 'ip6 daddr { ::/128, ::1/128, fc00::/7, fe80::/10, ff00::/8 } return'
}

rules() {
	echo 'table inet yumebox {'
	echo 'chain intercept {'
	bypass
	for proto in tcp udp; do
		mode="$tcp"
		[ "$proto" = tcp ] || mode="$udp"
		if [ "$mode" = tproxy ]; then
			echo "meta l4proto $proto counter tproxy to :$tproxy meta mark set $mark accept"
		fi
	done
	echo '}'
	echo 'chain ingress { type filter hook prerouting priority mangle - 1; policy accept;'
	if [ "$tproxy" != 0 ]; then
		[ "$router" = 0 ] || echo "iifname \"lo\" meta mark $mark jump intercept"
		[ "$lan" = - ] || echo "iifname \"$lan\" meta mark 0 jump intercept"
	fi
	echo '}'
	if [ "$router" = 1 ] && [ "$tproxy" != 0 ]; then
		echo 'chain output { type route hook output priority mangle - 1; policy accept;'
		echo 'meta mark != 0 return'
		bypass
		[ "$tcp" != tproxy ] || echo "meta l4proto tcp counter meta mark set $mark"
		[ "$udp" != tproxy ] || echo "meta l4proto udp counter meta mark set $mark"
		echo '}'
	fi
	if [ "$redir" != 0 ]; then
		for hook in prerouting output; do
			if [ "$hook" = prerouting ]; then
				[ "$lan" != - ] || continue
			else
				[ "$router" = 1 ] || continue
			fi
			echo "chain redirect_$hook { type nat hook $hook priority dstnat - 1; policy accept;"
			[ "$hook" = output ] || echo "iifname != \"$lan\" return"
			echo 'meta mark != 0 return'
			bypass
			echo "meta l4proto tcp counter redirect to :$redir"
			echo '}'
		done
	fi
	echo '}'
}

# Never flush a shared table or replace another application's policy.
cleanup
trap cleanup EXIT
trap 'exit 0' INT TERM
if nft list table inet yumebox >/dev/null 2>&1; then exit 1; fi
# Protect the listeners before binding. OUTPUT redirects re-enter via lo.
{
	echo 'table inet yumebox {'
	echo 'chain guard { type filter hook prerouting priority mangle - 2; policy accept;'
	for port in "$redir" "$tproxy"; do
		if [ "$port" != 0 ]; then
			echo "iifname != \"lo\" fib daddr type local meta l4proto { tcp, udp } th dport $port drop"
		fi
	done
	echo '}'
	echo '}'
} > "$dir/guard.nft"
nft -f "$dir/guard.nft"
touch "$dir/own.nft"
rules > "$dir/transparent.nft"
nft -c -f "$dir/transparent.nft"
if [ "$tproxy" != 0 ]; then
	for f in $families; do
		if ip "-$f" rule show | grep -Eq "^$pref:|fwmark $mark( |/)|lookup $table( |$)" ||
			[ -n "$(ip "-$f" route show table "$table" 2>/dev/null)" ]; then
			echo "YumeBox policy conflict (IPv$f)" >&2
			exit 1
		fi
		ip "-$f" route add local default dev lo table "$table"
		touch "$dir/local$f"
		ip "-$f" rule add pref "$pref" fwmark "$mark" lookup "$table"
		touch "$dir/rule$f"
	done
fi
"$@" &
child=$!
listening() {
	netstat -lnptu 2>/dev/null | grep -E "^$1[^ ]* .*:$2 +.*[[:space:]]$child/" >/dev/null
}
for i in $(seq 1 30); do
	kill -0 "$child" || exit 1
	if curl -qfsS --max-time 1 --unix-socket "$dir/api.sock" http://localhost/version >/dev/null 2>&1 &&
		{ [ "$redir" = 0 ] || listening tcp "$redir"; } &&
		{ [ "$tproxy" = 0 ] || listening tcp "$tproxy"; } &&
		{ [ "$udp" != tproxy ] || listening udp "$tproxy"; }; then
		nft -f "$dir/transparent.nft"
		cp "$dir/route" "$dir/active"
		wait "$child"
		exit
	fi
	sleep 1
done
echo "YumeBox transparent listeners unavailable" >&2
exit 1
