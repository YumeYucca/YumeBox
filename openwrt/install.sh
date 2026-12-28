#!/bin/sh
# The signing job fills in the release URL, SDK matrix and public key digests.
set -eu

die() { echo "YumeBox: $*" >&2; exit 1; }

mode=${1:---install}
case "$mode" in
	--check|--feed-only|--install) ;;
	*) die 'Usage: sh install.sh [--check|--feed-only|--install]' ;;
esac

[ -r /etc/openwrt_release ] || die 'Missing /etc/openwrt_release'
. /etc/openwrt_release
arch=${DISTRIB_ARCH:-}
case "${DISTRIB_RELEASE:-}" in
	24.10|24.10.*|24.10-SNAPSHOT) branch=openwrt-24.10; pm=opkg ;;
	25.12|25.12.*|25.12-SNAPSHOT) branch=openwrt-25.12; pm=apk ;;
	SNAPSHOT) branch=SNAPSHOT; pm=apk ;;
	*) die "Unsupported firmware: ${DISTRIB_RELEASE:-unknown}" ;;
esac

base='@BASE@'
case "$base" in https://*) ;; *) die 'Download install.sh from the published YumeBox feed' ;; esac
case "$branch/$arch" in
	@TARGETS@) ;;
	*) die "Unsupported target: $branch/$arch" ;;
esac
[ "$(id -u)" = 0 ] || die 'Run as root'
if [ "$mode" = --install ] && [ -f /usr/libexec/yumebox/mihomo ] && [ ! -f /usr/libexec/yumebox/mihomo-alpha ]; then
	die 'Back up the old combined package and migrate it first. See https://yumebox.yumeyuka.moe/en/guide/install#openwrt'
fi
command -v "$pm" >/dev/null || die "Expected $pm for $branch"
command -v fw4 >/dev/null || die 'firewall4 is required'
command -v wget >/dev/null || die 'HTTPS wget is required'
url=$base
if [ "$pm" = apk ]; then
	url="$base/$branch-$arch.adb"
elif [ "${base##*/}" = nightly ]; then
	url="$base/$branch-$arch"
fi
echo "YumeBox: $branch $arch ($pm) $url"
work=$(mktemp -d /tmp/yumebox-feed.XXXXXXXX)
trap 'rm -rf "$work"' EXIT
trap 'exit 1' HUP INT TERM
mkdir "$work/keys"

fetch() {
	wget -q -O "$2" "$1" && [ -s "$2" ] || die "Download failed: $1"
}

if [ "$pm" = opkg ]; then
	grep -Eq '^[[:space:]]*option[[:space:]]+check_signature([[:space:]]|$)' /etc/opkg.conf ||
		die 'Enable opkg signature verification first'
	fetch "$base/key-build.pub" "$work/key"
	echo "@USIGN_SHA@  $work/key" | sha256sum -c -
	fetch "$url/Packages.gz" "$work/Packages.gz"
	fetch "$url/Packages.sig" "$work/Packages.sig"
	gzip -dc "$work/Packages.gz" > "$work/Packages"
	usign -V -p "$work/key" -m "$work/Packages" -x "$work/Packages.sig"
	fingerprint=$(usign -F -p "$work/key")
	key=/etc/opkg/keys/$fingerprint
	conf=/etc/opkg/yumebox.conf
	echo "src/gz yumebox $url" > "$work/feed"
else
	fetch "$base/public-key.pem" "$work/key"
	echo "@APK_SHA@  $work/key" | sha256sum -c -
	cp "$work/key" "$work/keys/yumebox.pem"
	fetch "$url" "$work/packages.adb"
	apk --keys-dir "$work/keys" verify "$work/packages.adb"
	key=/etc/apk/keys/@APK_KEY@
	conf=/etc/apk/repositories.d/yumebox.list
	echo "$url" > "$work/feed"
fi
[ "$mode" != --check ] || exit 0

# Keep the vendor feeds intact and make repeated runs idempotent.
[ ! -f "$key" ] || cmp -s "$work/key" "$key" || die "Conflicting key: $key"
[ ! -f "$conf" ] || cp "$conf" "$work/old"
rollback() {
	if [ -f "$work/old" ]; then cp "$work/old" "$conf"; else rm -f "$conf"; fi
	[ -f "$work/keepkey" ] || rm -f "$key"
	rm -rf "$work"
}
[ ! -f "$key" ] || touch "$work/keepkey"
trap rollback EXIT
if [ ! -f "$key" ]; then
	cp "$work/key" "$key"
fi
cp "$work/feed" "$conf"
"$pm" update || die 'Feed refresh failed, restoring previous configuration'
trap 'rm -rf "$work"' EXIT
[ "$mode" != --feed-only ] || exit 0
set -- yumebox yumebox-dashboard luci-app-yumebox
# A quick Nightly can still serve the previous full index on other architectures.
# Let its service dependency select the old kernel until that target is rebuilt.
if [ "${base##*/}" != nightly ]; then
	set -- yumebox-kernel "$@"
elif [ "$pm" = opkg ]; then
	if grep -qx 'Package: yumebox-kernel' "$work/Packages"; then set -- yumebox-kernel "$@"; fi
elif apk search -x yumebox-kernel | grep -q '^yumebox-kernel-'; then
	set -- yumebox-kernel "$@"
fi
if [ "$pm" = opkg ]; then
	opkg install "$@"
else
	apk add --upgrade "$@"
fi
echo 'YumeBox installed. Open LuCI > Services > YumeBox.'
