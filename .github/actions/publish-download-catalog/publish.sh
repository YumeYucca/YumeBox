#!/usr/bin/env bash
set -euo pipefail

manifest=$1
repo=$2
tag=$(jq -erj 'select((.packages | type) == "object" and (.packages | length) > 0 and (.assets | type) == "object") |
  .tag | strings | select(test("^(pre-release|v[0-9]+\\.[0-9]+\\.[0-9]+)$"))' "$manifest")

mkdir -p "$repo/catalogs"
file=catalogs/pre-release.json
if [[ $tag != pre-release ]]; then
  file=catalogs/latest.json
  # Replaying an old release must never roll back the stable channel.
  if [[ -f $repo/$file ]] && ! jq -e --arg tag "$tag" '
    def version: ltrimstr("v") | split(".") | map(tonumber);
    ($tag | version) >= (.tag | version)
  ' "$repo/$file" >/dev/null; then
    exit 0
  fi
fi
cp "$manifest" "$repo/$file"

cd "$repo"
git add -- "$file"
if git diff --cached --quiet; then
  exit 0
fi
git -c user.name='github-actions[bot]' -c user.email='41898282+github-actions[bot]@users.noreply.github.com' \
  commit -m "Update YumeBox download catalog for $tag"

# Stable and Nightly write disjoint files, but their commits can race.
base=$(git rev-parse HEAD^)
if ! git push origin HEAD:main; then
  git fetch origin main
  [[ $(git rev-parse FETCH_HEAD) != "$base" ]]
  git -c user.name='github-actions[bot]' -c user.email='41898282+github-actions[bot]@users.noreply.github.com' \
    merge --no-edit FETCH_HEAD
  git push origin HEAD:main
fi
