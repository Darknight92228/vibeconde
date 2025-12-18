#!/bin/bash
#
# Download CLIProxyAPIPlus binary for Linux
# This script downloads the latest release from GitHub and places it in assets/
#

set -e

REPO="router-for-me/CLIProxyAPIPlus"
TARGET_DIR="assets/cli-proxy-api-plus"

# Detect architecture
ARCH=$(uname -m)
case "$ARCH" in
    x86_64)
        GO_ARCH="amd64"
        ;;
    aarch64|arm64)
        GO_ARCH="arm64"
        ;;
    *)
        echo "Error: Unsupported architecture: $ARCH"
        exit 1
        ;;
esac

echo "Detected architecture: $ARCH (Go: linux_$GO_ARCH)"

# Get latest release version
echo "Fetching latest release from $REPO..."
LATEST_JSON=$(curl -s "https://api.github.com/repos/$REPO/releases/latest")

if [ -z "$LATEST_JSON" ]; then
    echo "Error: Failed to fetch release info"
    exit 1
fi

VERSION=$(echo "$LATEST_JSON" | grep -o '"tag_name": *"[^"]*"' | cut -d'"' -f4)
VERSION_NUM=${VERSION#v}

if [ -z "$VERSION_NUM" ]; then
    echo "Error: Could not determine version"
    exit 1
fi

echo "Latest version: $VERSION_NUM"

# Construct download URL
FILENAME="CLIProxyAPIPlus_${VERSION_NUM}_linux_${GO_ARCH}.tar.gz"
URL="https://github.com/$REPO/releases/download/$VERSION/$FILENAME"

echo "Downloading: $URL"

# Create target directory
mkdir -p "$TARGET_DIR"

# Download to temp file
TEMP_DIR=$(mktemp -d)
trap 'rm -rf "$TEMP_DIR"' EXIT

if ! curl -L -f -o "$TEMP_DIR/$FILENAME" "$URL"; then
    echo "Error: Download failed"
    exit 1
fi

echo "Extracting..."
tar -xzf "$TEMP_DIR/$FILENAME" -C "$TEMP_DIR"

# Find the binary
BINARY=$(find "$TEMP_DIR" -type f \( -name "cli-proxy-api-plus" -o -name "CLIProxyAPIPlus" \) | head -1)

if [ -z "$BINARY" ]; then
    # Try finding any executable that's not a known non-binary
    BINARY=$(find "$TEMP_DIR" -type f ! -name "*.md" ! -name "*.txt" ! -name "*.yaml" ! -name "LICENSE" -executable | head -1)
fi

if [ -z "$BINARY" ] || [ ! -f "$BINARY" ]; then
    echo "Error: Could not find binary in archive"
    echo "Archive contents:"
    tar -tf "$TEMP_DIR/$FILENAME"
    exit 1
fi

# Copy to target
TARGET_FILE="$TARGET_DIR/cli-proxy-api-plus"
cp "$BINARY" "$TARGET_FILE"
chmod +x "$TARGET_FILE"

# Verify
FILE_SIZE=$(stat -c%s "$TARGET_FILE" 2>/dev/null || stat -f%z "$TARGET_FILE" 2>/dev/null)
echo ""
echo "Success! Binary installed:"
echo "  Location: $TARGET_FILE"
echo "  Size: $FILE_SIZE bytes"
echo "  Version: $VERSION_NUM"
echo ""

# Also copy the bundled config.yaml if it exists
CONFIG_FILE=$(find "$TEMP_DIR" -name "config.yaml" | head -1)
if [ -n "$CONFIG_FILE" ] && [ -f "$CONFIG_FILE" ]; then
    cp "$CONFIG_FILE" "$TARGET_DIR/config.yaml"
    echo "  Config: $TARGET_DIR/config.yaml"
fi

# Create a version file for reference
echo "$VERSION_NUM" > "$TARGET_DIR/VERSION"
echo "  Version file: $TARGET_DIR/VERSION"
