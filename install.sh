#!/bin/sh
# POSIX sh, including BusyBox ash on OpenWrt. Only start after the full script is read.
set -eu

die() { printf 'YumeBox: %s\n' "$*" >&2; exit 1; }
has() { command -v "$1" >/dev/null 2>&1; }

# Resolve a single release asset. Only an explicit HTTP 404 means it is absent.
select_asset() {
    url="$api&$1"
    if has curl; then
        status=$(curl -sS --proto '=https' -o .selection -w '%{http_code}' "$url") ||
            die "Cannot query $channel downloads: $1"
        case "$status" in
            200) ;;
            404) return 1 ;;
            *) die "Cannot query $channel downloads (HTTP $status): $1" ;;
        esac
    elif ! LC_ALL=C wget -O .selection "$url" 2>.response; then
        # OpenWrt uclient-fetch, BusyBox wget and GNU wget report HTTP failures differently.
        if grep -Eq '^(HTTP error 404|wget: server returned error: HTTP/[0-9.]+ 404([[:space:]].*)?|[0-9-]+ [0-9:]+ ERROR 404: .*)$' .response; then
            return 1
        fi
        cat .response >&2
        die "Cannot query $channel downloads: $1"
    fi
    LC_ALL=C awk -F '\t' '
        NR == 1 && NF == 3 && $1 ~ /^[A-Za-z0-9][A-Za-z0-9._-]*$/ && $1 !~ /[.]$/ &&
        $2 ~ /^https:\/\/[A-Za-z0-9.-]+\/[!-~]+$/ &&
        length($3) == 64 && $3 ~ /^[a-f0-9]+$/ { valid = 1 }
        END { exit !(NR == 1 && valid) }
    ' .selection && IFS="$(printf '\t')" read -r file href sha256 < .selection ||
        die "Invalid $channel download response: $1"
}

download_verified() {
    printf 'Downloading %s\n' "$file"
    if has curl; then
        curl -fsSL --globoff --proto '=https' --proto-redir '=https' -o "$file" "$href" ||
            die "Cannot download $file"
    else
        wget -O "$file" "$href" || die "Cannot download $file"
    fi
    printf '%s  %s\n' "$sha256" "$file" > .checksum
    if has sha256sum; then sha256sum -c .checksum; else shasum -a 256 -c .checksum; fi
}

verified() {
    select_asset "$1" || die "No matching $channel download: $1"
    download_verified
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
        feed-only)
            verified 'asset=install.sh'
            [ "$verify" = yes ] || sh "$file" --feed-only
            return ;;
        auto)
            if [ "$channel" = stable ] && select_asset 'asset=install.sh'; then
                download_verified
                [ "$verify" = yes ] || sh "$file" --install
                return
            fi ;;
    esac
    verified "platform=openwrt&arch=$DISTRIB_ARCH&format=tar.gz&firmware=$series"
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
    verified "platform=$os&arch=$arch&format=$format"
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
    api="https://update.yumebox.yumeyuka.moe/api/downloads?channel=$channel&output=tsv"
    work=$(mktemp -d /tmp/yumebox.XXXXXXXX)
    trap 'rm -rf "$work"' EXIT
    cd "$work"
    case "$target" in
        auto) if [ -r /etc/openwrt_release ]; then router; else desktop; fi ;;
        feed-only|archive) router ;;
        web)
            verified 'platform=web&format=zip'
            [ "$verify" = no ] || return 0
            mkdir "$root" || die 'Choose a new Web directory'
            unzip -q "$file" -d "$root"
            printf 'Web root: %s\n' "$root" ;;
        android)
            verified 'platform=android&arch=arm64&format=apk'
            if [ "$verify" = no ]; then adb install -r "$file"; fi ;;
    esac
}

main "$@"
