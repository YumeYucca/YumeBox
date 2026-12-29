#!/usr/bin/env bash
# Run on disposable Linux release runners. Never import signing keys into the user's keyring.
set -euo pipefail
: "${LINUX_GPG_KEY:?Missing linux-signing environment secret}" "${TAG:?}"
base=$(jq -er '.base' <<< "${YUME_VERSION:?}")
[[ $base =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
[[ ${CHANNEL:?} == stable && $TAG == "v$base" ]]
key=$LINUX_GPG_KEY
unset LINUX_GPG_KEY
# MyGo embeds the build number in DEB/RPM versions, but release filenames omit it.
code=$(jq -erj '.code' <<< "${YUME_VERSION:?}")
[[ $code =~ ^[0-9]+$ ]]
revision="$base.$code"
pub=desktop/packaging/linux/yumebox-archive-key.asc
export GNUPGHOME
GNUPGHOME=$(mktemp -d)
trap 'gpgconf --kill gpg-agent || true; rm -rf -- "$GNUPGHOME"' EXIT
gpg --batch --dearmor --output "$GNUPGHOME/archive.gpg" "$pub"
fpr=$(gpg --batch --with-colons --show-keys "$pub" | awk -F: '$1=="fpr" && !seen++{print $10}')
[[ $fpr =~ ^[0-9A-F]{40}$ ]]
printf '%s' "$key" | base64 --decode | gpg --batch --import
unset key
# A subkey-only export has an unavailable primary (#) and one usable signing subkey (+).
gpg --batch --with-colons --list-secret-keys | awk -F: -v expected="$fpr" '
    $1=="sec" {primary++; pending=1; if ($15!="#") bad=1}
    $1=="fpr" && pending {matched=($10==expected); pending=0}
    $1=="ssb" && $15=="+" {available++; if ($12 !~ /s/ || $2 ~ /[erd]/) bad=1}
    END {exit (bad || primary!=1 || !matched || available!=1)}
' || { echo 'Expected only the YumeBox signing subkey' >&2; exit 1; }
rpmkeys --dbpath "$GNUPGHOME/rpmdb" --import "$pub"

sign() {
    gpg --batch --pinentry-mode error --local-user "$fpr" --digest-algo SHA256 --armor "$@"
}

verify() {
    gpgv --keyring "$GNUPGHOME/archive.gpg" "$@"
}

if [[ ${PUBLISH_LINUX_REPO:-false} == true ]]; then
    mkdir repository
    cp "$pub" repository/
    dist=repository/apt/dists/stable
    mkdir -p repository/apt/pool
fi
for arch in amd64 arm64; do
    case "$arch" in amd64) cpu=x86_64 ;; arm64) cpu=aarch64 ;; esac
    deb="publish/YumeBox-linux-$arch-$TAG.deb"
    rpm="publish/YumeBox-linux-$arch-$TAG.rpm"
    [[ -s $deb && -s $rpm && ! -L $deb && ! -L $rpm ]]
    [[ $(dpkg-deb -f "$deb" Package) == yumebox && $(dpkg-deb -f "$deb" Architecture) == "$arch" ]]
    [[ $(dpkg-deb -f "$deb" Version) == "$revision" ]] || {
        echo "Expected $deb version $revision" >&2
        exit 1
    }
    [[ $(rpm -qp --qf '%{NAME}-%{VERSION}-%{RELEASE}.%{ARCH}' "$rpm") == "yumebox-$revision-1.$cpu" ]] || {
        echo "Expected $rpm to contain yumebox-$revision-1.$cpu" >&2
        exit 1
    }
    rpmsign --define "__gpg /usr/bin/gpg" --define "_gpg_name $fpr" \
        --define "_gpg_digest_algo sha256" \
        --define "_gpg_sign_cmd_extra_args --batch --pinentry-mode error" --addsign "$rpm"
    # Require both signatures and digests. RPM 6 changed the verbose output format.
    rpmkeys --dbpath "$GNUPGHOME/rpmdb" --define '_pkgverify_level all' --checksig --verbose "$rpm"

    [[ ${PUBLISH_LINUX_REPO:-false} == true ]] || continue
    mkdir "repository/apt/pool/$arch"
    cp "$deb" "repository/apt/pool/$arch/"
    index="$dist/main/binary-$arch"
    mkdir -p "$index"
    (cd repository/apt && apt-ftparchive packages "pool/$arch") > "$index/Packages"
    [[ $(grep -c '^Package: yumebox$' "$index/Packages") == 1 ]]
    grep -Fxq "Architecture: $arch" "$index/Packages"
    grep -Fxq "Version: $revision" "$index/Packages"
    grep -Fxq "Filename: pool/$arch/${deb##*/}" "$index/Packages"
    gzip -n -c "$index/Packages" > "$index/Packages.gz"

    dir="repository/rpm/$cpu"
    mkdir -p "$dir"
    cp "$rpm" "$dir/"
    createrepo_c --unique-md-filenames "$dir"
    meta="$dir/repodata/repomd.xml"
    sign --detach-sign "$meta"
    verify "$meta.asc" "$meta"
done
# RPM signatures change package bytes. Build the release inventory from the signed files.
/usr/bin/python3 scripts/release/assets.py release
unset MYGO_UPDATER_PRIVATE_KEY
sign --detach-sign publish/SHA256SUMS
verify publish/SHA256SUMS.asc publish/SHA256SUMS
cp "$pub" publish/

[[ ${PUBLISH_LINUX_REPO:-false} == true ]] || exit 0
apt-ftparchive -o APT::FTPArchive::Release::Origin=YumeYucca \
    -o APT::FTPArchive::Release::Suite=stable -o APT::FTPArchive::Release::Codename=stable \
    -o 'APT::FTPArchive::Release::Architectures=amd64 arm64' \
    -o APT::FTPArchive::Release::Components=main \
    -o APT::FTPArchive::Release::Acquire-By-Hash=yes release "$dist" > "$GNUPGHOME/Release"
cp "$GNUPGHOME/Release" "$dist/Release"
# Use the digests already emitted by apt-ftparchive so cached InRelease files stay usable.
while read -r algo hash path; do
    mkdir -p "$dist/${path%/*}/by-hash/$algo"
    cp "$dist/$path" "$dist/${path%/*}/by-hash/$algo/$hash"
done < <(awk '/^[^ ]/{a=$1; sub(/:$/, "", a)} /^ / && a ~ /^SHA(256|512)$/ {print a,$1,$3}' "$dist/Release")
sign --clearsign --output "$dist/InRelease" "$dist/Release"
sign --detach-sign --output "$dist/Release.gpg" "$dist/Release"
verify "$dist/InRelease"
verify "$dist/Release.gpg" "$dist/Release"
