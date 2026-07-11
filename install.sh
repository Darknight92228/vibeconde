#!/bin/bash
#
# VibeConduit Installer
# Usage: curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/install.sh | bash
#
# Options (via environment variables):
#   INSTALL_DIR     - Installation directory (default: ~/.local/bin)
#   INSTALL_SYSTEMD - Install systemd user service (default: true)
#   VERSION         - Specific version to install (default: latest)
#
set -euo pipefail

REPO="Darknight92228/vibeconde"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
INSTALL_SYSTEMD="${INSTALL_SYSTEMD:-true}"
VERSION="${VERSION:-latest}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

info() {
    echo -e "${BLUE}==>${NC} $1"
}

success() {
    echo -e "${GREEN}==>${NC} $1"
}

warn() {
    echo -e "${YELLOW}Warning:${NC} $1"
}

error() {
    echo -e "${RED}Error:${NC} $1" >&2
    exit 1
}

# Detect OS
detect_os() {
    case "$(uname -s)" in
        Linux*)  echo "linux" ;;
        Darwin*) error "macOS is not supported. Use the original VibeProxy for macOS." ;;
        *)       error "Unsupported operating system: $(uname -s)" ;;
    esac
}

# Detect architecture
detect_arch() {
    case "$(uname -m)" in
        x86_64)  echo "amd64" ;;
        aarch64) echo "arm64" ;;
        arm64)   echo "arm64" ;;
        *)       error "Unsupported architecture: $(uname -m)" ;;
    esac
}

# Get latest version from GitHub API
get_latest_version() {
    curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | \
        grep '"tag_name":' | \
        sed -E 's/.*"([^"]+)".*/\1/'
}

# Download and extract release
download_release() {
    local version="$1"
    local os="$2"
    local arch="$3"
    local tmpdir
    
    tmpdir=$(mktemp -d)
    trap "rm -rf $tmpdir" EXIT
    
    local filename="vibeconduit-${os}-${arch}.tar.gz"
    local url="https://github.com/${REPO}/releases/download/${version}/${filename}"
    
    info "Downloading VibeConduit ${version} for ${os}/${arch}..."
    
    if ! curl -fsSL "$url" -o "${tmpdir}/${filename}"; then
        error "Failed to download from ${url}"
    fi
    
    info "Extracting..."
    tar -xzf "${tmpdir}/${filename}" -C "${tmpdir}"
    
    # Create install directory if needed
    mkdir -p "$INSTALL_DIR"
    
    # Install binaries
    info "Installing to ${INSTALL_DIR}..."
    
    if [[ -f "${tmpdir}/vibeconduitd" ]]; then
        install -m 755 "${tmpdir}/vibeconduitd" "${INSTALL_DIR}/vibeconduitd"
    fi
    
    if [[ -f "${tmpdir}/vibeconduit" ]]; then
        install -m 755 "${tmpdir}/vibeconduit" "${INSTALL_DIR}/vibeconduit"
    fi
    
    # Install cli-proxy-api-plus to data directory
    local data_dir="${XDG_DATA_HOME:-$HOME/.local/share}/vibeconduit/bin"
    mkdir -p "$data_dir"
    
    if [[ -f "${tmpdir}/cli-proxy-api-plus" ]]; then
        install -m 755 "${tmpdir}/cli-proxy-api-plus" "${data_dir}/cli-proxy-api-plus"
        success "Installed cli-proxy-api-plus to ${data_dir}"
    fi
    
    if [[ -f "${tmpdir}/config.yaml" ]]; then
        local config_dir="${XDG_DATA_HOME:-$HOME/.local/share}/vibeconduit"
        install -m 644 "${tmpdir}/config.yaml" "${config_dir}/config.yaml"
    fi
}

# Install systemd user service
install_systemd_service() {
    local systemd_dir="${HOME}/.config/systemd/user"
    
    if ! command -v systemctl &> /dev/null; then
        warn "systemctl not found, skipping systemd service installation"
        return
    fi
    
    mkdir -p "$systemd_dir"
    
    cat > "${systemd_dir}/vibeconduit.service" << EOF
[Unit]
Description=VibeConduit - AI Service Proxy
After=network.target

[Service]
Type=simple
ExecStart=${INSTALL_DIR}/vibeconduitd
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
EOF
    
    success "Installed systemd user service"
    
    # Reload systemd
    systemctl --user daemon-reload 2>/dev/null || true
    
    echo ""
    info "To enable and start VibeConduit:"
    echo "    systemctl --user enable vibeconduit"
    echo "    systemctl --user start vibeconduit"
}

# Check if install dir is in PATH
check_path() {
    if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
        echo ""
        warn "${INSTALL_DIR} is not in your PATH"
        echo ""
        echo "Add it to your shell profile:"
        echo "    echo 'export PATH=\"\$PATH:${INSTALL_DIR}\"' >> ~/.bashrc"
        echo "    # or for zsh:"
        echo "    echo 'export PATH=\"\$PATH:${INSTALL_DIR}\"' >> ~/.zshrc"
    fi
}

# Main
main() {
    echo ""
    echo "  VibeConduit Installer"
    echo "  ====================="
    echo ""
    
    local os=$(detect_os)
    local arch=$(detect_arch)
    
    info "Detected: ${os}/${arch}"
    
    # Get version
    local version="$VERSION"
    if [[ "$version" == "latest" ]]; then
        info "Fetching latest version..."
        version=$(get_latest_version)
        if [[ -z "$version" ]]; then
            error "Could not determine latest version"
        fi
    fi
    
    info "Version: ${version}"
    
    # Download and install
    download_release "$version" "$os" "$arch"
    
    success "Installed vibeconduit and vibeconduitd to ${INSTALL_DIR}"
    
    # Install systemd service if requested
    if [[ "$INSTALL_SYSTEMD" == "true" ]]; then
        install_systemd_service
    fi
    
    check_path
    
    echo ""
    success "Installation complete!"
    echo ""
    echo "Quick start:"
    echo "    vibeconduit start     # Start the daemon"
    echo "    vibeconduit status    # Check status"
    echo "    vibeconduit login claude  # Authenticate with Claude"
    echo ""
    echo "Configure your AI tools to use: http://127.0.0.1:8317"
    echo ""
}

main "$@"
