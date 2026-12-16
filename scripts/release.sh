#!/bin/sh
# Releases what's on main: checks that it's ready, pushes a signed tag, and waits until GitHub has built everything.
set -eu

stop() {
  printf '%s\n' "$*" >&2
  exit 1
}

version=${1:-}
version=${version#v}
printf '%s' "$version" | grep -Eqx '[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?' || stop "Which version? For example: mise run release 0.4.0"
tag="v$version"
repo=zunh253/riposte

[ "$(git branch --show-current)" = main ] || stop "Releases are made from main."
[ -z "$(git status --porcelain)" ] || stop "There are changes that aren't committed."
git fetch --quiet --tags origin main
commit=$(git rev-parse HEAD)
[ "$commit" = "$(git rev-parse origin/main)" ] || stop "This isn't the same as main on GitHub."
! git rev-parse --quiet --verify "refs/tags/$tag" >/dev/null || stop "$tag exists already."

checks=$(gh api "repos/$repo/commits/$commit/check-runs" --jq '[.check_runs[] | select(.name == "Check") | .conclusion // "still running"] | join(", ")')
[ "$checks" = success ] || stop "GitHub's checks of this commit: ${checks:-none yet}. They have to pass first."

# With this, GitHub signs a release and keeps everybody from changing it afterwards.
[ "$(gh api "repos/$repo/immutable-releases" --jq .enabled)" = true ] ||
  stop "Turn on release immutability first, in the repository's settings under General → Releases. It's what signs a release."

git tag --sign --message "Riposte $version" "$tag"
git push --quiet origin "refs/tags/$tag"
echo "🏷️  $tag is on GitHub. Building…"

run=
for _ in 1 2 3 4 5 6 7 8 9 10 11 12; do
  run=$(gh run list -R "$repo" --workflow release.yml --branch "$tag" --limit 1 --json databaseId --jq '.[].databaseId')
  [ -z "$run" ] || break
  sleep 5
done
[ -n "$run" ] || stop "GitHub hasn't started yet. Look at https://github.com/$repo/actions"
gh run watch "$run" -R "$repo" --exit-status --interval 10 >/dev/null || stop "It failed: https://github.com/$repo/actions/runs/$run"
gh release verify "$tag" -R "$repo" >/dev/null || stop "It's there, but its signature isn't right: https://github.com/$repo/releases/tag/$tag"
echo "🚀 https://github.com/$repo/releases/tag/$tag"
