#!/bin/sh
# Install a specific release on macOS or Linux.
set -eu

fail() {
    printf '%s\n' "$*" >&2
    exit 1
}

[ "$#" -eq 1 ] || fail "Usage: sh install.sh vX.Y.Z"
case "$1" in
    *[!0-9A-Za-z.-]*) fail "Usage: sh install.sh vX.Y.Z" ;;
esac
if ! printf '%s\n' "$1" | grep -Eq '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z][0-9A-Za-z.-]*)?$'; then
    fail "Usage: sh install.sh vX.Y.Z"
fi

VERSION=$1
case "$VERSION" in
    v0.*|v1.0.0|v1.0.0-*|v1.0.1|v1.0.1-*|v1.0.2|v1.0.2-*) fail "This release predates the security fixes; install v1.0.3 or newer" ;;
esac
REPO=EugenePixelpelx/lazydocker2
DIR=${DIR:-"$HOME/.local/bin"}
case "$DIR" in
    /*) ;;
    *) DIR=$PWD/$DIR ;;
esac
OS=$(uname -s)
case "$OS" in
    Linux|Darwin) ;;
    *) fail "Unsupported OS: $OS" ;;
esac

ARCH=$(uname -m)
case "$ARCH" in
    x86_64|amd64) ARCH=x86_64 ;;
    i386|i686) ARCH=x86 ;;
    aarch64*|arm64) ARCH=arm64 ;;
    armv6*) ARCH=armv6 ;;
    armv7*) ARCH=armv7 ;;
    *) fail "Unsupported architecture: $ARCH" ;;
esac

FILE="lazydocker2_${OS}_${ARCH}.tar.gz"
URL="https://github.com/$REPO/releases/download/$VERSION"
TMP=$(mktemp -d)
INSTALL_TMP=
cleanup() {
    [ -z "$INSTALL_TMP" ] || rm -f -- "$INSTALL_TMP"
    rm -rf -- "$TMP"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

download() {
    curl --proto '=https' --proto-redir '=https' --tlsv1.2 \
        --fail --silent --show-error --location --output "$TMP/$1" "$URL/$1"
}

download checksums.txt
EXPECTED=$(awk -v asset="$FILE" '
    $2 == asset || $2 == "*" asset {
        if (length($1) != 64 || $1 ~ /[^0-9a-fA-F]/) exit 1
        digest = tolower($1)
        matches++
    }
    END {
        if (matches != 1) exit 1
        print digest
    }
' "$TMP/checksums.txt") || fail "Expected exactly one valid SHA-256 entry for $FILE"

# A digest supplied through a separately trusted channel protects against a
# release archive and its manifest being replaced together. A variable that is
# set but empty, or misnamed after the program, must not pass for a pinned
# install.
[ -z "${LAZYDOCKER2_SHA256+set}" ] || fail "Set LAZYDOCKER_SHA256, not LAZYDOCKER2_SHA256"
VERIFIED="checked against the release manifest only"
if [ -n "${LAZYDOCKER_SHA256+set}" ]; then
    TRUSTED=$(printf '%s' "${LAZYDOCKER_SHA256#sha256:}" | tr 'A-F' 'a-f')
    [ "${#TRUSTED}" -eq 64 ] || fail "Invalid trusted SHA-256"
    case "$TRUSTED" in *[!0-9a-f]*) fail "Invalid trusted SHA-256" ;; esac
    [ "$EXPECTED" = "$TRUSTED" ] || fail "Release manifest differs from trusted SHA-256"
    VERIFIED="matches the trusted SHA-256"
fi

download "$FILE"
if command -v sha256sum >/dev/null 2>&1; then
    ACTUAL=$(sha256sum < "$TMP/$FILE")
else
    ACTUAL=$(shasum -a 256 < "$TMP/$FILE")
fi
[ "${ACTUAL%% *}" = "$EXPECTED" ] || fail "SHA-256 mismatch for $FILE"
tar -xOzf "$TMP/$FILE" lazydocker2 > "$TMP/lazydocker2"
[ -s "$TMP/lazydocker2" ] || fail "Archive contains no lazydocker2 binary"

mkdir -p -- "$DIR"
# Any other user could replace the program in such a directory.
[ -z "$(find "$DIR/." -prune -perm -0002)" ] || fail "Installation directory is writable by other users: $DIR"
[ ! -d "$DIR/lazydocker2" ] || fail "Installation target is a directory: $DIR/lazydocker2"
INSTALL_TMP=$(mktemp "$DIR/.lazydocker2.XXXXXX")
install -m 0755 "$TMP/lazydocker2" "$INSTALL_TMP"
mv -f -- "$INSTALL_TMP" "$DIR/lazydocker2"
if [ ! -f "$DIR/lazydocker2" ] || [ -L "$DIR/lazydocker2" ]; then
    fail "Installation target changed during installation: $DIR/lazydocker2"
fi
printf 'Installed lazydocker2 %s at %s/lazydocker2 (%s)\n' "$VERSION" "$DIR" "$VERIFIED"
