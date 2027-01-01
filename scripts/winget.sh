#!/bin/sh
# Writes the winget manifests of a published release into a folder:
# scripts/winget.sh vX.Y.Z <folder>. Check them on Windows with
# `winget validate --manifest <folder>`, then propose them to
# github.com/microsoft/winget-pkgs as manifests/j/jhyunwoo/ccam/X.Y.Z.
set -eu

tag=${1:?usage: scripts/winget.sh vX.Y.Z <folder>}
out=${2:?usage: scripts/winget.sh vX.Y.Z <folder>}
version=${tag#v}
base=https://github.com/jhyunwoo/ccam/releases/download/$tag
sums=$(curl -fsSL "$base/checksums.txt")
date=$(gh release view "$tag" -R jhyunwoo/ccam --json publishedAt --jq '.publishedAt[:10]')
mkdir -p "$out"

# head <type>: the lines every manifest starts with.
head() {
  printf '# yaml-language-server: $schema=https://aka.ms/winget-manifest.%s.1.28.0.schema.json\n\n' "$1"
  printf 'PackageIdentifier: jhyunwoo.ccam\nPackageVersion: %s\n' "$version"
}

# installer <winget arch> <release arch>
installer() {
  sum=$(printf '%s\n' "$sums" | awk -v f="ccam_windows_$2.zip" '$2 == f { print toupper($1) }')
  [ -n "$sum" ] || { echo "winget: no checksum for ccam_windows_$2.zip" >&2; exit 1; }
  printf -- '- Architecture: %s\n  InstallerUrl: %s/ccam_windows_%s.zip\n  InstallerSha256: %s\n' "$1" "$base" "$2" "$sum"
}

{
  head version
  printf 'DefaultLocale: en-US\nManifestType: version\nManifestVersion: 1.28.0\n'
} >"$out/jhyunwoo.ccam.yaml"

{
  head installer
  cat <<YAML
InstallerType: zip
NestedInstallerType: portable
NestedInstallerFiles:
- RelativeFilePath: ccam.exe
  PortableCommandAlias: ccam
ReleaseDate: $date
Installers:
YAML
  installer x64 amd64
  installer arm64 arm64
  printf 'ManifestType: installer\nManifestVersion: 1.28.0\n'
} >"$out/jhyunwoo.ccam.installer.yaml"

{
  head defaultLocale
  cat <<YAML
PackageLocale: en-US
Publisher: jhyunwoo
PublisherUrl: https://github.com/jhyunwoo
PublisherSupportUrl: https://github.com/jhyunwoo/ccam/issues
PrivacyUrl: https://ccam.dev/en/docs/privacy
PackageName: ccam
PackageUrl: https://ccam.dev
License: MIT
LicenseUrl: https://github.com/jhyunwoo/ccam/blob/HEAD/LICENSE
ShortDescription: Several Claude Code accounts on one computer
Description: ccam keeps every Claude Code account signed in in its own folder, shares settings, skills and MCP servers between them, and shows the usage of each. Claude Code must be installed.
Tags:
- claude
- claude-code
- cli
ReleaseNotesUrl: https://github.com/jhyunwoo/ccam/releases/tag/$tag
ManifestType: defaultLocale
ManifestVersion: 1.28.0
YAML
} >"$out/jhyunwoo.ccam.locale.en-US.yaml"
echo "winget: $out"
