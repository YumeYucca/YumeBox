#!/bin/bash
# Import the Developer ID Application and Installer certificates and the App
# Store Connect key into a temporary keychain, and print the settings that
# native.py reads as NAME=value lines.
set -euo pipefail

work="${RUNNER_TEMP:-$(mktemp -d)}"
keychain="$work/yumebox-signing.keychain-db"
secret="$(openssl rand -hex 24)"
trap 'rm -f "$work/certificates.p12" "$work/notary.p8"' EXIT

base64 -d <<< "$CERTIFICATES" > "$work/certificates.p12"
base64 -d <<< "$NOTARY_KEY" > "$work/notary.p8"

{
  security create-keychain -p "$secret" "$keychain"
  security set-keychain-settings -lut 21600 "$keychain"
  security unlock-keychain -p "$secret" "$keychain"
  security import "$work/certificates.p12" -k "$keychain" -P "$PASSWORD" -T /usr/bin/codesign -T /usr/bin/productsign
  security set-key-partition-list -S apple-tool:,apple: -s -k "$secret" "$keychain"
  security list-keychains -d user -s "$keychain" login.keychain-db
} > /dev/null

identity() {
  local name
  name="$(security find-identity -v "$keychain" | sed -n "s/.*\"\($1: .*\)\"\$/\1/p" | head -n 1)"
  if [ -z "$name" ]; then
    echo "::error::MACOS_CERTIFICATES_BASE64 has no valid $1 certificate" >&2
    return 1
  fi
  echo "$name"
}
application="$(identity 'Developer ID Application')"
installer="$(identity 'Developer ID Installer')"

xcrun notarytool store-credentials yumebox --key "$work/notary.p8" --key-id "$NOTARY_KEY_ID" \
  --issuer "$NOTARY_ISSUER_ID" --keychain "$keychain" >&2

echo "MACOS_SIGNING_IDENTITY=$application"
echo "MACOS_INSTALLER_IDENTITY=$installer"
echo "MACOS_NOTARY_PROFILE=yumebox"
echo "MACOS_KEYCHAIN=$keychain"
