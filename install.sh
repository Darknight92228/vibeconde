#!/bin/bash
#
# VibeConde Installer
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

# Get latest version from the releases/latest redirect. Unlike the GitHub API,
# it is not rate-limited per IP, which breaks installs on shared servers.
get_latest_version() {
    curl -fsSI "https://github.com/${REPO}/releases/latest" | \
        tr -d '\r' | \
        sed -n 's|^[Ll]ocation: .*/releases/tag/||p'
}

# Download and extract release
download_release() {
    local version="$1"
    local os="$2"
    local arch="$3"
    local tmpdir
    
    tmpdir=$(mktemp -d)
    trap "rm -rf $tmpdir" EXIT
    
    local filename="vibeconde-${os}-${arch}.tar.gz"
    local url="https://github.com/${REPO}/releases/download/${version}/${filename}"
    
    info "Downloading VibeConde ${version} for ${os}/${arch}..."
    
    # A new release's files appear shortly after its tag does.
    local attempt attempts=8
    for ((attempt = 1; attempt <= attempts; attempt++)); do
        curl -fsSL "$url" -o "${tmpdir}/${filename}" && break
        if ((attempt == attempts)); then
            error "Failed to download from ${url}"
        fi
        warn "Download not ready, retrying in 15s (${attempt}/${attempts})..."
        sleep 15
    done
    
    info "Extracting..."
    tar -xzf "${tmpdir}/${filename}" -C "${tmpdir}"
    
    # Create install directory if needed
    mkdir -p "$INSTALL_DIR"
    
    # Install binaries
    info "Installing to ${INSTALL_DIR}..."
    
    if [[ -f "${tmpdir}/vibeconded" ]]; then
        install -m 755 "${tmpdir}/vibeconded" "${INSTALL_DIR}/vibeconded"
    fi
    
    if [[ -f "${tmpdir}/vibeconde" ]]; then
        install -m 755 "${tmpdir}/vibeconde" "${INSTALL_DIR}/vibeconde"
    fi
    
    # Install cli-proxy-api-plus to data directory
    local data_dir="${XDG_DATA_HOME:-$HOME/.local/share}/vibeconde/bin"
    mkdir -p "$data_dir"
    
    if [[ -f "${tmpdir}/cli-proxy-api-plus" ]]; then
        install -m 755 "${tmpdir}/cli-proxy-api-plus" "${data_dir}/cli-proxy-api-plus"
        success "Installed cli-proxy-api-plus to ${data_dir}"
    fi
    
    if [[ -f "${tmpdir}/config.yaml" ]]; then
        local config_dir="${XDG_DATA_HOME:-$HOME/.local/share}/vibeconde"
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
    
    cat > "${systemd_dir}/vibeconde.service" << EOF
[Unit]
Description=VibeConde - AI Service Proxy
After=network.target

[Service]
Type=simple
ExecStart=${INSTALL_DIR}/vibeconded
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
EOF
    
    success "Installed systemd user service"
    
    # Reload systemd
    systemctl --user daemon-reload 2>/dev/null || true
    
    echo ""
    info "To enable and start VibeConde:"
    echo "    systemctl --user enable vibeconde"
    echo "    systemctl --user start vibeconde"
}

# Restart a running daemon so the update takes effect. "vibeconde stop" only
# stops the proxy, so the old daemon has to be signalled directly.
restart_daemon() {
    local uid
    uid=$(id -u)
    pgrep -x -u "$uid" vibeconded > /dev/null || return 0

    info "Restarting the running daemon..."
    pkill -x -u "$uid" vibeconded || true
    for _ in {1..60}; do
        pgrep -x -u "$uid" vibeconded > /dev/null || break
        sleep 0.25
    done

    if PATH="${INSTALL_DIR}:${PATH}" "${INSTALL_DIR}/vibeconde" start; then
        success "Daemon restarted on ${1}"
    else
        warn "Could not restart the daemon. Run: vibeconde start"
    fi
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
    echo "  VibeConde Installer"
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
    
    success "Installed vibeconde and vibeconded to ${INSTALL_DIR}"
    
    # Install systemd service if requested
    if [[ "$INSTALL_SYSTEMD" == "true" ]]; then
        install_systemd_service
    fi
    
    restart_daemon "$version"
    
    check_path
    
    echo ""
    success "Installation complete!"
    echo ""
    echo "Quick start:"
    echo "    vibeconde start     # Start the daemon"
    echo "    vibeconde status    # Check status"
    echo "    vibeconde login claude  # Authenticate with Claude"
    echo ""
    echo "Configure your AI tools to use: http://127.0.0.1:8317"
    echo ""
}

main "$@"
