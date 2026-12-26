#!/bin/sh
# Releases ccam from this machine: scripts/release.sh vX.Y.Z [notes.md]
# Runs scripts/ci.sh, tags main, publishes the GitHub release with
# goreleaser, installs it the way users do and updates the Homebrew tap.
# notes.md, when given, goes above the commit list in the release notes.
set -eu
cd "$(dirname "$0")/.."

tag=${1:?usage: scripts/release.sh vX.Y.Z [notes.md]}
case $tag in
v[0-9]*.[0-9]*.[0-9]*) ;;
*) echo "release: $tag is not vX.Y.Z" >&2; exit 2 ;;
esac
notes=
if [ -n "${2:-}" ]; then notes=$(cd "$(dirname "$2")" && pwd)/$(basename "$2"); fi

[ "$(git branch --show-current)" = main ] || { echo "release: not on main" >&2; exit 1; }
[ -z "$(git status --porcelain --untracked-files=no)" ] || { echo "release: uncommitted changes" >&2; exit 1; }
git fetch -q origin
[ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "release: main differs from origin/main" >&2; exit 1; }

scripts/ci.sh

tmp=$(mktemp -d)
trap 'git worktree remove --force "$tmp/src" 2>/dev/null; rm -rf "$tmp"' EXIT
git tag -a "$tag" -m "$tag"
git push origin "$tag"
# A clean checkout of the tag, so files outside git never reach the build.
git worktree add -q --detach "$tmp/src" "$tag"
set -- release --clean
[ -z "$notes" ] || set -- "$@" --release-header "$notes"
(cd "$tmp/src" && GITHUB_TOKEN=$(gh auth token) goreleaser "$@")

# Install the published release the way users do, into a throwaway home.
mkdir "$tmp/home"
curl -fsSL https://ccam.dev/install.sh | HOME="$tmp/home" sh
got=$(HOME="$tmp/home" "$tmp/home/.local/bin/ccam" version)
case $got in
*"${tag#v}"*) ;;
*) echo "release: installed ccam says '$got', not ${tag#v}" >&2; exit 1 ;;
esac
HOME="$tmp/home" "$tmp/home/.local/bin/ccam" --help |
  perl -CS -ne 'if (/\p{Hangul}/) { print "Hangul: $_"; $bad = 1 } END { exit($bad ? 1 : 0) }'
echo "release: $tag published and installs"
scripts/homebrew.sh "$tag"
