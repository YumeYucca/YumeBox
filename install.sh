#!/bin/sh
# POSIX sh, including BusyBox ash on OpenWrt. Only start after the full script is read.
set -eu

die() { printf 'YumeBox: %s\n' "$*" >&2; exit 1; }
has() { command -v "$1" >/dev/null 2>&1; }

fetch() {
    if has curl; then
        curl -fsSL --proto '=https' -o "$2" "$base/$1"
    else
        wget -O "$2" "$base/$1"
    fi
}

# Only use filenames constructed from known targets and a numeric release version.
verified() {
    awk -v pattern="^$1$" -v fallback="^${2-}$" '
        NF == 2 && length($1) == 64 && $1 ~ /^[a-f0-9]+$/ {
            if ($2 ~ pattern) {
                print $1 "  " $2
                matched = 1
            } else if (!matched && $2 ~ fallback) {
                alternate = $1 "  " $2
                alternatives++
            }
        }
        END { if (!matched && alternatives == 1) print alternate }
    ' sums > selected
    [ "$(wc -l < selected)" -eq 1 ] || die "Expected one matching $channel asset: $1"
    read -r _ file < selected
    printf 'Downloading %s\n' "$file"
    fetch "$file" "$file"
    if has sha256sum; then sha256sum -c selected; else shasum -a 256 -c selected; fi
}

as_root() {
    if [ "$(id -u)" = 0 ]; then "$@"; else sudo "$@"; fi
}

router() {
    . /etc/openwrt_release
    case "$DISTRIB_RELEASE" in
        24.10|24.10.*|24.10-SNAPSHOT) series=24.10 ;;
        25.12|25.12.*|25.12-SNAPSHOT) series=25.12 ;;
        SNAPSHOT) series=SNAPSHOT ;;
        *) die "Unsupported OpenWrt release: $DISTRIB_RELEASE" ;;
    esac
    case "$DISTRIB_ARCH" in ''|*[!a-zA-Z0-9_-]*) die 'Invalid DISTRIB_ARCH' ;; esac
    if [ "$verify" = no ]; then
        [ "$(id -u)" = 0 ] || die 'Run as root on OpenWrt'
        has fw4 || die 'OpenWrt requires firewall4'
        if [ -f /usr/libexec/yumebox/mihomo ] && [ ! -f /usr/libexec/yumebox/mihomo-alpha ]; then
            die 'Back up and migrate the old combined package first. See openwrt/README.md.'
        fi
    fi
    case "$target" in
        feed-only) mode=--feed-only ;;
        auto)
            mode=
            if [ "$channel" = stable ] && grep -q '  install[.]sh$' sums; then mode=--install; fi ;;
        archive) mode= ;;
    esac
    if [ -n "$mode" ]; then
        verified 'install[.]sh'
        [ "$verify" = yes ] || sh "$file" "$mode"
        return
    fi
    asset_suffix="$(printf '%s' "$series" | sed 's/[.]/[.]/g')-$DISTRIB_ARCH-$version[.]tar[.]gz"
    verified "YumeBox-openwrt-$asset_suffix" "YumeBox-wrt-$asset_suffix"
    tar -xzf "$file"
    sha256sum -c SHA256SUMS
    [ "$verify" = no ] || return 0
    if [ "$series" = 24.10 ]; then
        opkg update && opkg install ./*.ipk
    else
        apk update && apk add --allow-untrusted ./*.apk
    fi
}

desktop() {
    system=$(uname -s)
    machine=$(uname -m)
    if [ "$system" = Darwin ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || :)" = 1 ]; then machine=arm64; fi
    case "$machine" in
        x86_64|amd64) arch=amd64 ;;
        aarch64|arm64) arch=arm64 ;;
        *) die "Unsupported desktop architecture: $machine" ;;
    esac
    case "$system" in
        Darwin) os=macos; format=pkg ;;
        Linux)
            os=linux
            if has apt-get; then format=deb
            elif has dnf || has zypper; then format=rpm
            else format=AppImage; fi ;;
        *) die "Unsupported desktop: $system. Use install.ps1 on Windows." ;;
    esac
    verified "YumeBox-$os-$arch-$version[.]$format"
    [ "$verify" = no ] || return 0
    case "$format" in
        deb) as_root apt-get install -y "./$file" ;;
        rpm)
            if has dnf; then as_root dnf install -y "./$file"
            else as_root zypper install "./$file"; fi ;;
        pkg) as_root /usr/sbin/installer -pkg "$PWD/$file" -target / ;;
        AppImage)
            mkdir -p "$HOME/.local/bin"
            chmod 755 "$file"
            mv -f "$file" "$HOME/.local/bin/YumeBox.AppImage"
            printf 'Run %s/.local/bin/YumeBox.AppImage\n' "$HOME" ;;
    esac
}

main() {
    channel=stable
    target=auto
    verify=no
    while [ "$#" -gt 0 ]; do
        case "$1" in
            --nightly) channel=nightly ;;
            --verify-only) verify=yes ;;
            --web)
                [ "$target" = auto ] && [ -n "${2:-}" ] || die 'Expected --web NEW_DIRECTORY'
                target=web; shift
                case "$1" in /*) root=$1 ;; *) root=$PWD/$1 ;; esac ;;
            --android|--feed-only|--archive)
                [ "$target" = auto ] || die 'Choose one target'
                target=${1#--} ;;
            *) die 'Usage: sh install.sh [--nightly] [--verify-only] [--web NEW_DIRECTORY | --android | --feed-only | --archive]' ;;
        esac
        shift
    done
    case "$target" in
        feed-only|archive)
            [ -r /etc/openwrt_release ] || die 'This option requires OpenWrt'
            if [ "$target" = feed-only ] && [ "$channel" != stable ]; then
                die 'The signed feed is available only for stable releases'
            fi ;;
    esac
    version='v[0-9]+[.][0-9]+[.][0-9]+'
    base=https://github.com/YumeYucca/YumeBox/releases
    if [ "$channel" = nightly ]; then
        base=$base/download/pre-release
        version="$version-n[.][a-f0-9]+"
    else
        base=$base/latest/download
    fi
    work=$(mktemp -d /tmp/yumebox.XXXXXXXX)
    trap 'rm -rf "$work"' EXIT
    cd "$work"
    fetch SHA256SUMS sums || die "Cannot fetch $base/SHA256SUMS. Check network and $channel release availability."
    case "$target" in
        auto) if [ -r /etc/openwrt_release ]; then router; else desktop; fi ;;
        feed-only|archive) router ;;
        web)
            verified "YumeBox-web-$version[.]zip"
            [ "$verify" = no ] || return 0
            mkdir "$root" || die 'Choose a new Web directory'
            unzip -q "$file" -d "$root"
            printf 'Web root: %s\n' "$root" ;;
        android)
            verified 'latest[.]json'
            # Nightly retains a previous APK. Use only the active updater entry.
            name=$(python3 - "$channel" "$version" <<'PY'
import json, re, sys
with open("latest.json", encoding="utf8") as manifest:
    data = json.load(manifest)
name = data["packages"][0]["fileName"]
if data["channel"] != sys.argv[1] or not re.fullmatch("YumeBox-android-" + sys.argv[2] + "[.]apk", name):
    sys.exit("Invalid Android manifest")
print(name.replace(".", "[.]"))
PY
            )
            verified "$name"
            if [ "$verify" = no ]; then adb install -r "$file"; fi ;;
    esac
}

main "$@"
