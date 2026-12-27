#!/usr/bin/env bash
# Runs only on the isolated publishing runner, after all SDK jobs have finished.
set -euo pipefail
: "${OPENWRT_USIGN_KEY:?}" "${OPENWRT_USIGN_PUB:?}" "${OPENWRT_APK_KEY:?}"
keydir=$(mktemp -d)
trap 'rm -rf -- "$keydir"' EXIT
(umask 077
 printf '%s\n' "$OPENWRT_USIGN_KEY" > "$keydir/usign.key"
 printf '%s\n' "$OPENWRT_APK_KEY" > "$keydir/apk.pem")
unset OPENWRT_USIGN_KEY OPENWRT_APK_KEY
printf '%s\n' "$OPENWRT_USIGN_PUB" > public/key-build.pub
mkdir "$keydir/trusted"
openssl pkey -in "$keydir/apk.pem" -pubout -out public/public-key.pem
cp public/public-key.pem "$keydir/trusted/yumebox.pem"

usign -S -m sdk-feeds/Packages -s "$keydir/usign.key" -x public/Packages.sig
usign -V -m sdk-feeds/Packages -p public/key-build.pub -x public/Packages.sig

# apk uses the signed filename pattern relative to the .adb URL. All files
# live alongside the index and the Worker routes each name to its released file.
cd public
shopt -s nullglob
for dir in ../sdk-feeds/*/*/yumebox; do
  [[ -f "$dir/packages.adb" ]] || continue
  target=${dir%/yumebox}
  branch=$(basename "$(dirname "$target")")
  arch=$(basename "$target")
  index="$branch-$arch.adb"
  packages=(*-"$branch"-noarch.apk *-"$branch-$arch".apk)
  [[ ${#packages[@]} == 4 ]]
  apk.static mkndx --allow-untrusted --sign-key "$keydir/apk.pem" \
    --pkgname-spec '${name}-${version}-'"$branch"'-${arch}.apk' \
    --output "$index" "${packages[@]}"
  apk.static --keys-dir "$keydir/trusted" verify "$index"
  apk.static adbdump --format json "$index" |
    jq -e --arg arch "$arch" --arg branch "$branch" '(.packages | length) == 4 and
      all(.packages[]; .arch == (if .name == "yumebox-mihomo-alpha" then $arch else "noarch" end)) and
      (."pkgname-spec" == ("${name}-${version}-" + $branch + "-${arch}.apk"))' >/dev/null
done
