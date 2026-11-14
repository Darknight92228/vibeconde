#!/bin/bash
#
# VibeConde Updater
# Usage: curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/update.sh | bash
#
# Options (via environment variables):
#   INSTALL_DIR - Installation directory (default: ~/.local/bin)
#   VERSION     - Specific version to update to (default: latest)
#   FORCE       - Reinstall even when already on that version (default: false)
#
set -euo pipefail

REPO="Darknight92228/vibeconde"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
VERSION="${VERSION:-latest}"
FORCE="${FORCE:-false}"

RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m'

info() {
    echo -e "${BLUE}==>${NC} $1"
}

success() {
    echo -e "${GREEN}==>${NC} $1"
}

error() {
    echo -e "${RED}Error:${NC} $1" >&2
    exit 1
}

main() {
    [[ -x "${INSTALL_DIR}/vibeconded" ]] ||
        error "VibeConde is not installed in ${INSTALL_DIR}. Install it with install.sh first."

    local current version
    current=$("${INSTALL_DIR}/vibeconded" -version 2> /dev/null | awk '{print $NF}')

    version="$VERSION"
    if [[ "$version" == "latest" ]]; then
        version=$(curl -fsSI "https://github.com/${REPO}/releases/latest" |
            tr -d '\r' | sed -n 's|^[Ll]ocation: .*/releases/tag/||p')
        [[ -n "$version" ]] || error "Could not determine the latest version"
    fi

    if [[ "$current" == "$version" && "$FORCE" != "true" ]]; then
        success "VibeConde ${current} is already up to date"
        return
    fi

    info "Updating VibeConde ${current:-unknown} -> ${version}"

    # The installer of the target release does the download, the service
    # refresh and the daemon restart, so update and install never drift apart.
    local installer
    installer=$(curl -fsSL "https://raw.githubusercontent.com/${REPO}/${version}/install.sh") ||
        error "Could not download the installer for ${version}"
    VIBECONDE_UPDATE=1 VERSION="$version" INSTALL_DIR="$INSTALL_DIR" bash -c "$installer"
}

main "$@"
