#!/bin/sh
# Points the Homebrew tap (github.com/jhyunwoo/homebrew-tap) at a published
# release: scripts/homebrew.sh vX.Y.Z. scripts/release.sh runs it.
set -eu

tag=${1:?usage: scripts/homebrew.sh vX.Y.Z}
base=https://github.com/jhyunwoo/ccam/releases/download/$tag
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$base/checksums.txt" -o "$tmp/sums"
gh repo clone jhyunwoo/homebrew-tap "$tmp/tap" -- -q
mkdir -p "$tmp/tap/Formula"

# download <os> <arch>: the url and sha256 lines of one archive.
download() {
  sum=$(awk -v f="ccam_$1_$2.tar.gz" '$2 == f { print $1 }' "$tmp/sums")
  [ -n "$sum" ] || { echo "homebrew: no checksum for ccam_$1_$2.tar.gz" >&2; exit 1; }
  printf '      url "%s/ccam_%s_%s.tar.gz"\n      sha256 "%s"\n' "$base" "$1" "$2" "$sum"
}

{
  cat <<RUBY
class Ccam < Formula
  desc "Several Claude Code accounts on one computer"
  homepage "https://ccam.dev"
  version "${tag#v}"
  license "MIT"

  on_macos do
    on_arm do
RUBY
  download darwin arm64
  printf '    end\n    on_intel do\n'
  download darwin amd64
  printf '    end\n  end\n\n  on_linux do\n    on_arm do\n'
  download linux arm64
  printf '    end\n    on_intel do\n'
  download linux amd64
  cat <<'RUBY'
    end
  end

  def install
    bin.install "ccam"
    generate_completions_from_executable(bin/"ccam", "completion")
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/ccam version")
  end
end
RUBY
} >"$tmp/ccam.rb"
mv "$tmp/ccam.rb" "$tmp/tap/Formula/ccam.rb"

cd "$tmp/tap"
git add Formula/ccam.rb
git diff --cached --quiet && { echo "homebrew: already at $tag"; exit 0; }
git commit -qm "ccam ${tag#v}"
git push -q origin HEAD:main
echo "homebrew: ccam ${tag#v} is in jhyunwoo/tap"
