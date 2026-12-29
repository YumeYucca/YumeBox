#!/usr/bin/env bash
# Stable releases are append-only, even when repository immutability is disabled.
set -euo pipefail
tag=${TAG:?Missing release tag}
: "${RELEASE_TITLE:?Missing release title}"
[[ $CHANNEL == stable && $(jq -er '.channel' <<< "$YUME_VERSION") == stable ]]
[[ $tag == "$(python3 scripts/release/plan.py --tag)" ]]

if git ls-remote --exit-code --tags origin "refs/tags/$tag"; then
    echo "Refusing to replace $tag" >&2
    exit 1
else
    test "$?" = 2
fi

files=(publish/*)
if [[ $GITHUB_REPOSITORY == YumeYucca/YumeBox ]]; then
    python3 scripts/release/openwrt_dispatch.py
    mapfile -t files < app-release-files.txt
    ((${#files[@]} > 0))
fi
gh release create "$tag" --target "$GITHUB_SHA" --draft --title "$RELEASE_TITLE" \
    --notes-file release-notes.md "${files[@]}"
id=$(gh release view "$tag" --json databaseId,isDraft,targetCommitish,tagName,name |
    jq -er --arg sha "$GITHUB_SHA" --arg tag "$tag" --arg title "$RELEASE_TITLE" \
        'select(.isDraft and .targetCommitish == $sha and .tagName == $tag and .name == $title) | .databaseId')
receipt=$(mktemp)
trap 'rm -f "$receipt"' EXIT
gh api --paginate "repos/$GITHUB_REPOSITORY/releases/$id/assets?per_page=100" \
    --jq '.[] | {name, digest}' > "$receipt"
if [[ $GITHUB_REPOSITORY == YumeYucca/YumeBox ]]; then
    cat openwrt-receipt.jsonl >> "$receipt"
fi
python3 scripts/release/plan.py --verify-draft < "$receipt" | tee -a "$GITHUB_STEP_SUMMARY"
gh release edit "$tag" --draft=false --latest
python3 scripts/release/plan.py --export-catalog download-catalog.json < "$receipt"
