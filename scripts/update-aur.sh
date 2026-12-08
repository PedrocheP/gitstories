#!/usr/bin/env bash
# Maintainer helper: point the AUR package at a new release.
#
# Usage:
#   scripts/update-aur.sh v1.0.0                       download checksums.txt from the GitHub release
#   scripts/update-aur.sh v1.0.0 --checksums FILE      read a local checksums.txt (works offline)
#
# What it does:
#   1. finds the sha256 of gitstories_<version>_linux_amd64.tar.gz and ..._linux_arm64.tar.gz
#   2. writes them into packaging/aur/PKGBUILD (sha256sums_x86_64, sha256sums_aarch64)
#   3. sets pkgver to <version> and resets pkgrel to 1
#   4. regenerates packaging/aur/.SRCINFO with `makepkg --printsrcinfo`
#
# <version> is the tag without the leading "v". Running it twice gives the same result.
# Nothing is changed unless every step succeeds.
#
# This script may use the network (only to download checksums.txt). The gitstories
# program itself never does.
#
# For tests, AUR_DIR can point to another copy of the packaging/aur folder.

set -euo pipefail

REPO_URL="https://github.com/PedrocheP/gitstories"

die() {
  echo "update-aur: $*" >&2
  exit 1
}

usage() {
  echo "Usage: scripts/update-aur.sh vX.Y.Z [--checksums FILE]" >&2
}

tag=""
checksums_file=""
while [ $# -gt 0 ]; do
  case "$1" in
    --checksums)
      [ $# -ge 2 ] || { usage; die "--checksums needs a file name"; }
      checksums_file="$2"
      shift 2
      ;;
    -h | --help)
      usage
      exit 0
      ;;
    -*)
      usage
      die "unknown option: $1"
      ;;
    *)
      [ -z "$tag" ] || { usage; die "only one tag is allowed (got '$tag' and '$1')"; }
      tag="$1"
      shift
      ;;
  esac
done

[ -n "$tag" ] || { usage; die "missing tag, for example v1.0.0"; }
if ! [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  die "malformed tag '$tag': expected v<major>.<minor>.<patch>, for example v1.0.0"
fi
version="${tag#v}"

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
aur_dir="${AUR_DIR:-$script_dir/../packaging/aur}"
[ -f "$aur_dir/PKGBUILD" ] || die "PKGBUILD not found in $aur_dir"
aur_dir="$(cd "$aur_dir" && pwd)"

command -v makepkg > /dev/null 2>&1 || die "makepkg not found (needed for 'makepkg --printsrcinfo'); run this on Arch Linux"

# Everything is prepared in a scratch folder; the real files are replaced only at the very end.
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# 1. Get checksums.txt.
sums="$work/checksums.txt"
if [ -n "$checksums_file" ]; then
  [ -f "$checksums_file" ] || die "checksums file not found: $checksums_file"
  cp "$checksums_file" "$sums"
else
  command -v curl > /dev/null 2>&1 || die "curl not found (or use --checksums FILE)"
  url="$REPO_URL/releases/download/$tag/checksums.txt"
  curl -fsSL "$url" -o "$sums" || die "could not download $url (does the release $tag exist?)"
fi

# 2. Find one sha256 per archive. checksums.txt lines look like "<sha256>  <file name>".
find_sum() {
  local archive="$1" found count
  found="$(awk -v f="$archive" '($2 == f || $2 == "*" f) { print $1 }' "$sums")"
  count="$(printf '%s' "$found" | grep -c . || true)"
  [ "$count" -ge 1 ] || die "no checksum for $archive in checksums.txt"
  [ "$count" -eq 1 ] || die "$count checksums for $archive in checksums.txt, expected exactly one"
  [[ "$found" =~ ^[0-9a-fA-F]{64}$ ]] || die "the checksum for $archive is not a 64-character sha256: $found"
  printf '%s' "$found" | tr 'A-F' 'a-f'
}

sum_amd64="$(find_sum "gitstories_${version}_linux_amd64.tar.gz")"
sum_arm64="$(find_sum "gitstories_${version}_linux_arm64.tar.gz")"

# 3. Rewrite PKGBUILD in the scratch folder.
mkdir "$work/aur"
cp "$aur_dir/PKGBUILD" "$work/aur/PKGBUILD"

set_line() {
  local key="$1" value="$2" n
  n="$(grep -c "^${key}=" "$work/aur/PKGBUILD" || true)"
  [ "$n" -eq 1 ] || die "expected exactly one '${key}=' line in PKGBUILD, found $n"
  sed -i "s|^${key}=.*|${key}=${value}|" "$work/aur/PKGBUILD"
}

set_line pkgver "$version"
set_line pkgrel 1
set_line sha256sums_x86_64 "('$sum_amd64')"
set_line sha256sums_aarch64 "('$sum_arm64')"
# The placeholder reminder is no longer true once real checksums are in.
sed -i '/^# TODO: Replace placeholders/d' "$work/aur/PKGBUILD"

# 4. Regenerate .SRCINFO from the new PKGBUILD.
(cd "$work/aur" && makepkg --printsrcinfo > .SRCINFO) || die "'makepkg --printsrcinfo' failed; nothing was changed"
[ -s "$work/aur/.SRCINFO" ] || die "'makepkg --printsrcinfo' produced an empty .SRCINFO; nothing was changed"

# 5. Everything worked: replace the real files.
cp "$work/aur/PKGBUILD" "$aur_dir/PKGBUILD"
cp "$work/aur/.SRCINFO" "$aur_dir/.SRCINFO"

echo "Updated $aur_dir to $version (pkgrel=1)"
echo "  x86_64  $sum_amd64"
echo "  aarch64 $sum_arm64"
echo "Next: review the diff, then commit and push packaging/aur to the AUR repository."
