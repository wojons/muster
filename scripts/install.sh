#!/bin/bash
set -e

# Installation script for muster (github.com/wojons/muster)
#
# Downloads a release tarball, verifies its sha256 checksum against the
# release's checksums.txt, and installs the selected binaries.
#
# Usage:
#   curl -fsSL <raw-url>/scripts/install.sh | bash
#   VERSION=v0.2.0 ./install.sh
#   VERSION=latest INSTALL_DIR=~/.local/bin ./install.sh
#   ./install.sh --install-dir ~/.local/bin --components openapi-cli,openapi-mcp
#
# Environment:
#   VERSION       release tag to install ("latest" resolves the newest
#                 tagged release that actually ships assets)   [default: latest]
#   INSTALL_DIR   target directory for the binaries           [default: /usr/local/bin]
#   COMPONENTS    comma-separated binaries to install         [default: openapi-cli]

REPO="wojons/muster"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"
VERSION="${VERSION:-latest}"
COMPONENTS="${COMPONENTS:-openapi-cli}"

usage() {
    sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'
}

# Parse optional CLI flags (env vars keep working alongside them).
while [ $# -gt 0 ]; do
    case "$1" in
        --install-dir)
            [ $# -ge 2 ] || { echo "error: --install-dir requires a value" >&2; exit 1; }
            INSTALL_DIR="$2"; shift 2 ;;
        --components)
            [ $# -ge 2 ] || { echo "error: --components requires a value" >&2; exit 1; }
            COMPONENTS="$2"; shift 2 ;;
        --version)
            [ $# -ge 2 ] || { echo "error: --version requires a value" >&2; exit 1; }
            VERSION="$2"; shift 2 ;;
        -h|--help)
            usage; exit 0 ;;
        *)
            echo "error: unknown argument: $1" >&2
            usage >&2
            exit 1 ;;
    esac
done

# Resolve latest to the newest tagged release that actually ships assets.
# The most recent release may exist with zero assets (as v0.1.1 did), so we
# walk the release list until we find one with a downloadable tarball.
resolve_version() {
    echo "Resolving latest release with assets from https://api.github.com/repos/$REPO/releases..." >&2
    local releases
    releases=$(curl -fsSL "https://api.github.com/repos/$REPO/releases?per_page=30") \
        || { echo "error: could not list releases for $REPO (GitHub API unreachable?)" >&2; exit 1; }

# Iterate releases in API order (newest first); pick the first one that
# has at least one muster-*.tar.gz asset. Parsed with awk (no jq/python
# dependency): splitting on "tag_name" puts each release's own assets in
# the same record as its tag.
    local tag
    tag=$(printf '%s' "$releases" | awk '
        BEGIN { RS = "" }
        {
            n = split($0, parts, /"tag_name"/)
            for (i = 2; i <= n; i++) {
                seg = parts[i]
                if (seg ~ /"draft"[ \t]*:[ \t]*true/ || seg ~ /"prerelease"[ \t]*:[ \t]*true/) continue
                if (match(seg, /"[^"]*"/)) {
                    if (seg ~ /"browser_download_url"[^}]*muster-[A-Za-z0-9._-]+\.tar\.gz/) {
                        print substr(seg, RSTART + 1, RLENGTH - 2)
                        exit
                    }
                }
            }
        }
    ') || { echo "error: could not parse the GitHub releases API response" >&2; exit 1; }

    if [ -z "$tag" ]; then
        echo "error: no release of $REPO has installable assets; nothing to install." >&2
        echo "       Check https://github.com/$REPO/releases and install a versioned" >&2
        echo "       release explicitly, e.g.: VERSION=v0.2.0 $0" >&2
        exit 1
    fi
    echo "$tag"
}

# Normalize "0.2.0" -> "v0.2.0"; pass tags through untouched.
normalize_version() {
    case "$1" in
        v*) echo "$1" ;;
        *) echo "v$1" ;;
    esac
}

detect_platform() {
    local os arch
    os=$(uname -s | tr '[:upper:]' '[:lower:]')
    arch=$(uname -m)

    case "$arch" in
        x86_64|amd64) arch="amd64" ;;
        aarch64|arm64) arch="arm64" ;;
        *) echo "Unsupported architecture: $arch" >&2; exit 1 ;;
    esac

    case "$os" in
        darwin|linux) ;;
        *)
            echo "error: this installer does not support OS '$os'." >&2
            echo "       Windows users: download muster-<version>-windows-<arch>.zip from" >&2
            echo "       https://github.com/$REPO/releases and unpack it manually." >&2
            exit 1 ;;
    esac

    echo "${os}-${arch}"
}

sha256_verify() {
    local file=$1 expected=$2
    local actual
    if command -v sha256sum >/dev/null 2>&1; then
        actual=$(sha256sum "$file" | awk '{print $1}')
    elif command -v shasum >/dev/null 2>&1; then
        actual=$(shasum -a 256 "$file" | awk '{print $1}')
    else
        echo "error: need sha256sum or shasum to verify the download" >&2
        exit 1
    fi
    if [ "$actual" != "$expected" ]; then
        echo "error: checksum mismatch for $file" >&2
        echo "  expected: $expected" >&2
        echo "  actual:   $actual" >&2
        exit 1
    fi
}

main() {
    echo "Installing muster components: $COMPONENTS"

    if [ "$VERSION" = "latest" ]; then
        VERSION=$(resolve_version)
    fi
    VERSION=$(normalize_version "$VERSION")

    PLATFORM=$(detect_platform)
    echo "Detected platform: $PLATFORM"

    ASSET="muster-${VERSION}-${PLATFORM}.tar.gz"
    BASE_URL="https://github.com/$REPO/releases/download/${VERSION}"
    WORK_DIR=$(mktemp -d "${TMPDIR:-/tmp}/muster-install.XXXXXX")
    trap 'rm -rf "$WORK_DIR"' EXIT

    echo "Downloading $ASSET and checksums.txt..."
    curl -fsSL "$BASE_URL/$ASSET" -o "$WORK_DIR/$ASSET"
    curl -fsSL "$BASE_URL/checksums.txt" -o "$WORK_DIR/checksums.txt"

    EXPECTED=$(awk -v asset="$ASSET" '$2 == asset {print $1}' "$WORK_DIR/checksums.txt")
    if [ -z "$EXPECTED" ]; then
        echo "error: $ASSET not listed in checksums.txt for $VERSION" >&2
        exit 1
    fi
    sha256_verify "$WORK_DIR/$ASSET" "$EXPECTED"
    echo "Checksum verified: $ASSET matches $EXPECTED"

    echo "Extracting..."
    # Archives carry a top-level directory (muster-vX.Y.Z-<os>-<arch>/);
    # strip it so the binaries land directly in the extraction dir.
    tar -xzf "$WORK_DIR/$ASSET" -C "$WORK_DIR" --strip-components=1

    mkdir -p "$INSTALL_DIR"
    SUDO=""
    if [ ! -w "$INSTALL_DIR" ]; then
        if command -v sudo >/dev/null 2>&1; then
            SUDO="sudo"
        else
            echo "error: $INSTALL_DIR is not writable and sudo is unavailable." >&2
            echo "       Re-run with INSTALL_DIR=<writable-dir> (e.g. \$HOME/.local/bin)." >&2
            exit 1
        fi
    fi

    INSTALLED=""
    OLDIFS=$IFS
    IFS=","
    for component in $COMPONENTS; do
        IFS=$OLDIFS
        component=$(echo "$component" | tr -d '[:space:]')
        [ -z "$component" ] && continue
        if [ ! -f "$WORK_DIR/$component" ]; then
            echo "error: component '$component' not found in $ASSET" >&2
            echo "       Archive contains: $(ls "$WORK_DIR" | tr '\n' ' ')" >&2
            exit 1
        fi
        echo "Installing $component -> $INSTALL_DIR/"
        $SUDO install -m 0755 "$WORK_DIR/$component" "$INSTALL_DIR/$component"
        INSTALLED="$INSTALLED $component"
    done
    IFS=$OLDIFS

    echo "Installed:$INSTALLED"
    for component in $INSTALLED; do
        "$INSTALL_DIR/$component" --version 2>/dev/null || true
    done
    echo "Done. Installed:$INSTALLED into $INSTALL_DIR"
}

main "$@"
