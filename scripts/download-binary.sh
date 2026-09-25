#!/bin/bash
#
# Download CLIProxyAPI binary for Linux
# Mirrors vibeproxy's upstream (router-for-me/CLIProxyAPI) and installs it as
# cli-proxy-api-plus for compatibility with existing VibeConde paths.
#
# Optional env:
#   TARGET_ARCH / GOARCH  - amd64 or arm64 (default: host arch)
#   CLIPROXY_VERSION      - pin version (e.g. 7.3.17); skips GitHub API "latest"
#   GITHUB_TOKEN          - used for API auth when resolving "latest"
#

set -euo pipefail

REPO="router-for-me/CLIProxyAPI"
TARGET_DIR="assets/cli-proxy-api-plus"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Detect architecture (allow override for cross-builds via TARGET_ARCH / GOARCH)
ARCH="${TARGET_ARCH:-${GOARCH:-$(uname -m)}}"
case "$ARCH" in
    x86_64|amd64)
        ASSET_ARCH="amd64"
        ;;
    aarch64|arm64)
        ASSET_ARCH="aarch64"
        ;;
    *)
        echo "Error: Unsupported architecture: $ARCH"
        exit 1
        ;;
esac

echo "Detected architecture: $ARCH (asset: linux_$ASSET_ARCH)"

curl_api() {
    local url="$1"
    if [ -n "${GITHUB_TOKEN:-}" ]; then
        curl -fsSL -H "Authorization: Bearer ${GITHUB_TOKEN}" -H "Accept: application/vnd.github+json" "$url"
    else
        curl -fsSL -H "Accept: application/vnd.github+json" "$url"
    fi
}

# Resolve version: CLIPROXY_VERSION > VERSION file (when PIN_VERSION=1) > GitHub latest
VERSION_NUM="${CLIPROXY_VERSION:-}"
VERSION_NUM="${VERSION_NUM#v}"

if [ -z "$VERSION_NUM" ] && [ "${PIN_VERSION:-0}" = "1" ] && [ -f "$REPO_ROOT/$TARGET_DIR/VERSION" ]; then
    VERSION_NUM="$(tr -d '[:space:]' < "$REPO_ROOT/$TARGET_DIR/VERSION")"
    VERSION_NUM="${VERSION_NUM#v}"
    echo "Using pinned VERSION file: $VERSION_NUM"
fi

if [ -z "$VERSION_NUM" ]; then
    echo "Fetching latest release from $REPO..."
    LATEST_JSON="$(curl_api "https://api.github.com/repos/$REPO/releases/latest")" || {
        echo "Error: Failed to fetch release info from GitHub API"
        exit 1
    }
    VERSION="$(printf '%s' "$LATEST_JSON" | grep -o '"tag_name": *"[^"]*"' | head -1 | cut -d'"' -f4 || true)"
    VERSION_NUM="${VERSION#v}"
fi

if [ -z "$VERSION_NUM" ]; then
    echo "Error: Could not determine CLIProxyAPI version"
    exit 1
fi

VERSION="v${VERSION_NUM}"
echo "Downloading CLIProxyAPI $VERSION_NUM"

# Construct download URL (prefer plugin-enabled linux build)
FILENAME="CLIProxyAPI_${VERSION_NUM}_linux_${ASSET_ARCH}.tar.gz"
URL="https://github.com/$REPO/releases/download/${VERSION}/${FILENAME}"

echo "Downloading: $URL"

# Create target directory
mkdir -p "$REPO_ROOT/$TARGET_DIR"

# Download to temp file
TEMP_DIR=$(mktemp -d)
trap 'rm -rf "$TEMP_DIR"' EXIT

if ! curl -fsSL -L -o "$TEMP_DIR/$FILENAME" "$URL"; then
    echo "Error: Download failed for $URL"
    exit 1
fi

echo "Extracting..."
tar -xzf "$TEMP_DIR/$FILENAME" -C "$TEMP_DIR"

# Find the binary (upstream ships as cli-proxy-api / CLIProxyAPI)
BINARY=$(find "$TEMP_DIR" -type f \( -name "cli-proxy-api" -o -name "CLIProxyAPI" -o -name "cli-proxy-api-plus" -o -name "CLIProxyAPIPlus" \) | head -1)

if [ -z "$BINARY" ]; then
    BINARY=$(find "$TEMP_DIR" -type f ! -name "*.md" ! -name "*.txt" ! -name "*.yaml" ! -name "*.yml" ! -name "LICENSE" -perm -u+x | head -1)
fi

if [ -z "$BINARY" ] || [ ! -f "$BINARY" ]; then
    echo "Error: Could not find binary in archive"
    echo "Archive contents:"
    tar -tf "$TEMP_DIR/$FILENAME"
    exit 1
fi

# Copy to target using the historical VibeConde binary name
TARGET_FILE="$REPO_ROOT/$TARGET_DIR/cli-proxy-api-plus"
cp "$BINARY" "$TARGET_FILE"
chmod +x "$TARGET_FILE"

# Verify
FILE_SIZE=$(stat -c%s "$TARGET_FILE" 2>/dev/null || stat -f%z "$TARGET_FILE" 2>/dev/null)
echo ""
echo "Success! Binary installed:"
echo "  Location: $TARGET_FILE"
echo "  Size: $FILE_SIZE bytes"
echo "  Version: $VERSION_NUM"
echo "  Upstream: $REPO"
echo ""

# Keep our curated config.yaml — do not overwrite with upstream defaults
# Create a version file for reference
echo "$VERSION_NUM" > "$REPO_ROOT/$TARGET_DIR/VERSION"
echo "  Version file: $REPO_ROOT/$TARGET_DIR/VERSION"
