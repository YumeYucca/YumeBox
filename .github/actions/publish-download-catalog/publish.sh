#!/usr/bin/env bash
set -euo pipefail

manifest=$1
repo=$2
tag=$(jq -er 'select((.packages | type) == "object" and (.packages | length) > 0) |
  .tag | strings | select(test("^(pre-release|v[0-9]+\\.[0-9]+\\.[0-9]+)$"))' "$manifest")

cp "$manifest" "$repo/catalogs/$tag.json"
files=("catalogs/$tag.json")
if [[ $tag != pre-release ]]; then
  cp "$manifest" "$repo/catalogs/latest.json"
  files+=(catalogs/latest.json)
fi

cd "$repo"
git add -- "${files[@]}"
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
