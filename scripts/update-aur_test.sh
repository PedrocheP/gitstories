#!/usr/bin/env bash
# Offline test for scripts/update-aur.sh.
# Works on a temporary COPY of packaging/aur; the real PKGBUILD is never touched.
#
# Usage: scripts/update-aur_test.sh

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
script="$script_dir/update-aur.sh"
real_aur="$script_dir/../packaging/aur"

command -v makepkg > /dev/null 2>&1 || { echo "SKIP: makepkg not available"; exit 0; }

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

fresh_copy() {
  rm -rf "$tmp/aur"
  cp -r "$real_aur" "$tmp/aur"
}

sum_a="$(printf 'amd64' | sha256sum | cut -d' ' -f1)"
sum_b="$(printf 'arm64' | sha256sum | cut -d' ' -f1)"
cat > "$tmp/checksums.txt" << EOF
$(printf 'x%.0s' {1..64})  gitstories_1.2.3_darwin_amd64.tar.gz
$sum_a  gitstories_1.2.3_linux_amd64.tar.gz
$sum_b  gitstories_1.2.3_linux_arm64.tar.gz
$(printf 'y%.0s' {1..64})  gitstories_1.2.3_windows_amd64.zip
EOF
# the darwin/windows lines above use non-hex filler on purpose: they must be ignored
export AUR_DIR="$tmp/aur"

# 1. Normal run.
fresh_copy
"$script" v1.2.3 --checksums "$tmp/checksums.txt" > /dev/null || fail "normal run failed"
grep -q '^pkgver=1.2.3$' "$tmp/aur/PKGBUILD" || fail "pkgver not set"
grep -q '^pkgrel=1$' "$tmp/aur/PKGBUILD" || fail "pkgrel not 1"
grep -q "^sha256sums_x86_64=('$sum_a')\$" "$tmp/aur/PKGBUILD" || fail "x86_64 checksum not written"
grep -q "^sha256sums_aarch64=('$sum_b')\$" "$tmp/aur/PKGBUILD" || fail "aarch64 checksum not written"
grep -q "sha256sums_x86_64 = $sum_a" "$tmp/aur/.SRCINFO" || fail ".SRCINFO x86_64 checksum missing"
grep -q "sha256sums_aarch64 = $sum_b" "$tmp/aur/.SRCINFO" || fail ".SRCINFO aarch64 checksum missing"
grep -q 'pkgver = 1.2.3' "$tmp/aur/.SRCINFO" || fail ".SRCINFO pkgver missing"
grep -q 'REPLACE_WITH' "$tmp/aur/PKGBUILD" "$tmp/aur/.SRCINFO" && fail "placeholder left behind"

# 2. Idempotent: a second run changes nothing.
cp -r "$tmp/aur" "$tmp/after1"
"$script" v1.2.3 --checksums "$tmp/checksums.txt" > /dev/null || fail "second run failed"
diff -r "$tmp/after1" "$tmp/aur" > /dev/null || fail "second run changed files"

# 3. pkgrel is reset to 1.
sed -i 's/^pkgrel=1$/pkgrel=4/' "$tmp/aur/PKGBUILD"
"$script" v1.2.3 --checksums "$tmp/checksums.txt" > /dev/null || fail "run with pkgrel=4 failed"
grep -q '^pkgrel=1$' "$tmp/aur/PKGBUILD" || fail "pkgrel was not reset"

# 4. Failures change nothing.
expect_failure() {
  local name="$1" message="$2"
  shift 2
  fresh_copy
  cp -r "$tmp/aur" "$tmp/before"
  if out="$("$@" 2>&1)"; then fail "$name: expected a failure"; fi
  echo "$out" | grep -q "$message" || fail "$name: unexpected message: $out"
  diff -r "$tmp/before" "$tmp/aur" > /dev/null || fail "$name: files were changed"
  rm -rf "$tmp/before"
}

expect_failure "malformed tag" "malformed tag" "$script" 1.2.3 --checksums "$tmp/checksums.txt"
expect_failure "bad tag text" "malformed tag" "$script" v1.2 --checksums "$tmp/checksums.txt"
expect_failure "missing tag" "missing tag" "$script"
expect_failure "no checksums file" "checksums file not found" "$script" v1.2.3 --checksums "$tmp/nope.txt"
expect_failure "other version" "no checksum for gitstories_9.9.9_linux_amd64.tar.gz" \
  "$script" v9.9.9 --checksums "$tmp/checksums.txt"

grep -v 'linux_arm64' "$tmp/checksums.txt" > "$tmp/no-arm.txt"
expect_failure "missing arm64" "no checksum for gitstories_1.2.3_linux_arm64.tar.gz" \
  "$script" v1.2.3 --checksums "$tmp/no-arm.txt"

{ cat "$tmp/checksums.txt"; echo "$sum_a  gitstories_1.2.3_linux_amd64.tar.gz"; } > "$tmp/dup.txt"
expect_failure "duplicate" "expected exactly one" "$script" v1.2.3 --checksums "$tmp/dup.txt"

sed 's/^[0-9a-f]\{64\}  gitstories_1.2.3_linux_amd64/abc123  gitstories_1.2.3_linux_amd64/' "$tmp/checksums.txt" > "$tmp/short.txt"
expect_failure "short checksum" "not a 64-character sha256" "$script" v1.2.3 --checksums "$tmp/short.txt"

echo "PASS: update-aur.sh"
