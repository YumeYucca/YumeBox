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

for dir in public/*/*/yumebox; do
  if [[ -s "$dir/Packages" ]]; then
    gzip -dc "$dir/Packages.gz" | cmp - "$dir/Packages"
    usign -S -m "$dir/Packages" -s "$keydir/usign.key" -x "$dir/Packages.sig"
    usign -V -m "$dir/Packages" -p public/key-build.pub -x "$dir/Packages.sig"
  else
    # The input is the unsigned local SDK index. Clients require its new signature.
    apk.static adbsign --allow-untrusted --sign-key "$keydir/apk.pem" "$dir/packages.adb"
    apk.static --keys-dir "$keydir/trusted" verify "$dir/packages.adb"
  fi
done
