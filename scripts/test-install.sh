#!/usr/bin/env bash
set -euo pipefail

repo_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
test_dir=$(mktemp -d)
trap 'rm -rf -- "$test_dir"' EXIT
export RELEASE_FIXTURE="$test_dir/releases"
export DIR="$test_dir/install path"
mkdir -p "$test_dir/bin" "$RELEASE_FIXTURE" "$test_dir/archive"
export PATH="$test_dir/bin:$PATH"

cat > "$test_dir/bin/curl" <<'MOCK'
#!/bin/sh
set -eu
[ "$1 $2 $3 $4 $5 $6" = "--proto =https --proto-redir =https --tlsv1.2 --fail" ]
while [ "$1" != "--output" ]; do shift; done
case "$3" in
    https://github.com/EugenePixelpelx/lazydocker2/releases/download/v1.2.3/*) ;;
    *) exit 1 ;;
esac
cp -- "$RELEASE_FIXTURE/${3##*/}" "$2"
MOCK
cat > "$test_dir/bin/uname" <<'MOCK'
#!/bin/sh
case "$1" in
    -s) printf 'Linux\n' ;;
    -m) printf 'x86_64\n' ;;
    *) exit 1 ;;
esac
MOCK
chmod +x "$test_dir/bin/curl" "$test_dir/bin/uname"

asset=lazydocker2_Linux_x86_64.tar.gz
printf 'fixture binary\n' > "$test_dir/archive/lazydocker2"
tar -czf "$RELEASE_FIXTURE/$asset" -C "$test_dir/archive" lazydocker2
(
    cd "$RELEASE_FIXTURE"
    shasum -a 256 "$asset" > checksums.txt
)
cp -- "$RELEASE_FIXTURE/checksums.txt" "$test_dir/valid-checksums"
cp -- "$RELEASE_FIXTURE/$asset" "$test_dir/valid-archive"

sh "$repo_dir/scripts/install.sh" v1.2.3 > "$test_dir/output"
grep -F 'checked against the release manifest only' "$test_dir/output"
cmp "$DIR/lazydocker2" "$test_dir/archive/lazydocker2"
test -x "$DIR/lazydocker2"

expect_rejection() {
    expected=$1
    shift
    if sh "$repo_dir/scripts/install.sh" "$@" > "$test_dir/error" 2>&1; then
        printf 'Installer unexpectedly succeeded\n' >&2
        exit 1
    fi
    grep -F -- "$expected" "$test_dir/error"
    cmp "$DIR/lazydocker2" "$test_dir/archive/lazydocker2"
}

expect_rejection 'Usage:' latest
expect_rejection 'predates the security fixes' v1.0.0
expect_rejection 'predates the security fixes' v1.0.1
expect_rejection 'predates the security fixes' v1.0.1-rc.1
expect_rejection 'predates the security fixes' v1.0.2
expect_rejection 'Usage:' v1.0.00
expect_rejection 'Usage:' v01.2.3
expect_rejection 'Usage:' $'v1.2.3\nother'
printf 'wrong archive\n' > "$RELEASE_FIXTURE/$asset"
expect_rejection 'SHA-256 mismatch' v1.2.3
cp -- "$test_dir/valid-archive" "$RELEASE_FIXTURE/$asset"
: > "$RELEASE_FIXTURE/checksums.txt"
expect_rejection 'exactly one valid SHA-256 entry' v1.2.3
cat "$test_dir/valid-checksums" "$test_dir/valid-checksums" > "$RELEASE_FIXTURE/checksums.txt"
expect_rejection 'exactly one valid SHA-256 entry' v1.2.3

cp -- "$test_dir/valid-checksums" "$RELEASE_FIXTURE/checksums.txt"
export LAZYDOCKER_SHA256=0000000000000000000000000000000000000000000000000000000000000000
expect_rejection 'differs from trusted SHA-256' v1.2.3
export LAZYDOCKER_SHA256=
expect_rejection 'Invalid trusted SHA-256' v1.2.3
unset LAZYDOCKER_SHA256
export LAZYDOCKER2_SHA256=$(awk '{print $1}' "$test_dir/valid-checksums")
expect_rejection 'not LAZYDOCKER2_SHA256' v1.2.3
unset LAZYDOCKER2_SHA256
for digest in "$(awk '{print $1}' "$test_dir/valid-checksums")" "sha256:$(awk '{print toupper($1)}' "$test_dir/valid-checksums")"; do
    LAZYDOCKER_SHA256=$digest sh "$repo_dir/scripts/install.sh" v1.2.3 > "$test_dir/output"
    grep -F 'matches the trusted SHA-256' "$test_dir/output"
    cmp "$DIR/lazydocker2" "$test_dir/archive/lazydocker2"
done

chmod o+w "$DIR"
expect_rejection 'writable by other users' v1.2.3
chmod o-w "$DIR"

mkdir "$test_dir/relative"
(
    cd "$test_dir/relative"
    DIR=bin sh "$repo_dir/scripts/install.sh" v1.2.3
)
cmp "$test_dir/relative/bin/lazydocker2" "$test_dir/archive/lazydocker2"
