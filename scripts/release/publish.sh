#!/usr/bin/env bash
# Only drafts may receive files. Published tags and assets are immutable.
set -euo pipefail
tag=$(python3 scripts/release/plan.py --tag)
[[ $(jq -er '.channel' <<< "$YUME_VERSION") == "$CHANNEL" ]]
preview=true
latest=false
case "$CHANNEL" in
    nightly)
        title="YumeBox Nightly · $BUILD_SCOPE · ${GITHUB_SHA:0:8}"
        ;;
    prerelease) title="YumeBox $tag" ;;
    stable) title="YumeBox $tag"; preview=false; latest=true ;;
    *) exit 1 ;;
esac

if git ls-remote --exit-code --tags origin "refs/tags/$tag"; then
    if [[ $CHANNEL == nightly ]]; then
        gh release view "$tag" --json isDraft,isPrerelease,targetCommitish |
            jq -e --arg sha "$GITHUB_SHA" '(.isDraft == false and .isPrerelease and .targetCommitish == $sha)'
        echo "Already published $tag"
        exit 0
    fi
    echo "Refusing to replace $tag" >&2
    exit 1
else
    test "$?" = 2
fi

gh release create "$tag" --target "$GITHUB_SHA" --draft --prerelease="$preview" --title "$title" \
    --notes-file release-notes.md publish/*
id=$(gh release view "$tag" --json databaseId,isDraft,targetCommitish |
    jq -er --arg sha "$GITHUB_SHA" 'select(.isDraft and .targetCommitish == $sha) | .databaseId')
gh api --paginate "repos/$GITHUB_REPOSITORY/releases/$id/assets?per_page=100" \
    --jq '.[] | {name, digest}' | python3 scripts/release/plan.py --verify-draft | tee -a "$GITHUB_STEP_SUMMARY"
gh release edit "$tag" --draft=false --prerelease="$preview" --latest="$latest"
gh api "repos/$GITHUB_REPOSITORY/releases/$id" |
    jq -e --arg tag "$tag" --argjson preview "$preview" \
        '.tag_name == $tag and .draft == false and .prerelease == $preview'
if [[ -f publish/latest.json ]]; then
    base="https://github.com/$GITHUB_REPOSITORY/releases"
    path="download/$tag"
    if [[ $CHANNEL == stable ]]; then path=latest/download; fi
    curl -fsSL --retry 5 --retry-all-errors "$base/$path/latest.json" | cmp - publish/latest.json
    printf '\nLegacy Android redirect (302)\n\n`/releases/%s/latest.json` → `%s/%s/latest.json`\n' \
        "$CHANNEL" "$base" "$path" >> "$GITHUB_STEP_SUMMARY"
fi
echo 'published=true' >> "$GITHUB_OUTPUT"
