#!/bin/bash
#
# VibeConde Installer
# Usage: curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/install.sh | bash
#
# Options (via environment variables):
#   INSTALL_DIR     - Installation directory (default: ~/.local/bin)
#   INSTALL_SYSTEMD - Run as a background service: ask, true or false (default: ask)
#   VERSION         - Specific version to install (default: latest)
#   MODIFY_PATH     - Add INSTALL_DIR to PATH in ~/.bashrc / ~/.zshrc (default: true)
#
set -euo pipefail

REPO="Darknight92228/vibeconde"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
INSTALL_SYSTEMD="${INSTALL_SYSTEMD:-ask}"
VIBECONDE_UPDATE="${VIBECONDE_UPDATE:-}"
VERSION="${VERSION:-latest}"
MODIFY_PATH="${MODIFY_PATH:-true}"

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

SERVICE_FILE="${HOME}/.config/systemd/user/vibeconde.service"

# Ask a yes/no question on the terminal, even when piped from curl.
# Returns 0 for yes (the default), 1 for no, 2 when there is no terminal.
ask_yes() {
    local reply
    ( : < /dev/tty ) 2> /dev/null || return 2
    printf "%b" "${BLUE}?${NC} $1 [Y/n] " > /dev/tty
    read -r reply < /dev/tty || reply=""
    [[ -z "$reply" || "$reply" =~ ^[Yy] ]] && return 0
    return 1
}

# systemctl --user needs the user's own session bus, which "su" does not give.
systemd_user_available() {
    command -v systemctl &> /dev/null && systemctl --user show-environment &> /dev/null
}

# Without lingering, systemd stops user services when the user logs out.
enable_linger() {
    local user
    user=$(id -un)
    [[ "$(loginctl show-user "$user" -p Linger --value 2> /dev/null)" == "yes" ]] && return 0
    loginctl enable-linger "$user" 2> /dev/null && return 0
    if command -v sudo &> /dev/null && ( : < /dev/tty ) 2> /dev/null; then
        info "Keeping the service running after logout needs sudo:"
        sudo loginctl enable-linger "$user" < /dev/tty && return 0
    fi
    warn "Could not enable lingering, so the service stops when you log out."
    echo "    Ask an admin to run: sudo loginctl enable-linger ${user}"
}

write_service_file() {
    mkdir -p "$(dirname "$SERVICE_FILE")"
    cat > "$SERVICE_FILE" << EOF
[Unit]
Description=VibeConde - AI Service Proxy
Documentation=https://github.com/${REPO}
After=network-online.target

[Service]
Type=simple
ExecStart=${INSTALL_DIR}/vibeconded
# Always restart: the daemon also exits when its bind address is not up yet
# (for example a Docker bridge IP right after boot).
Restart=always
RestartSec=5

[Install]
WantedBy=default.target
EOF
}

# Install, enable and (re)start the background service.
setup_service() {
    if ! systemd_user_available; then
        if [[ -f "$SERVICE_FILE" ]]; then
            # Killing the daemon here would fight the service, so leave the
            # restart to a session that can reach systemd.
            write_service_file
            warn "No systemd user session, so the service was not restarted."
            echo "    Log in as $(id -un) directly (for example over SSH, not with su) and run:"
            echo "    systemctl --user daemon-reload && systemctl --user restart vibeconde"
            return 0
        fi
        warn "No systemd user session, so the background service was not set up."
        echo "    Log in as $(id -un) directly (for example over SSH, not with su) and run the installer again."
        return 1
    fi

    info "Setting up the background service..."
    write_service_file
    systemctl --user daemon-reload
    enable_linger

    # A daemon started by hand would block the service's own instance.
    local uid
    uid=$(id -u)
    if ! systemctl --user is-active --quiet vibeconde && pgrep -x -u "$uid" vibeconded > /dev/null; then
        pkill -x -u "$uid" vibeconded || true
        for _ in {1..60}; do
            pgrep -x -u "$uid" vibeconded > /dev/null || break
            sleep 0.25
        done
    fi

    systemctl --user enable vibeconde 2> /dev/null
    systemctl --user restart vibeconde
    sleep 2
    if systemctl --user is-active --quiet vibeconde; then
        success "VibeConde is running in the background and starts on boot"
    else
        warn "The service did not start. Check: journalctl --user -u vibeconde -n 50"
    fi
}

# Decide whether to run as a service. An existing service is always kept and
# refreshed, so updates never ask again.
want_service() {
    [[ "$INSTALL_SYSTEMD" == "false" ]] && return 1
    [[ -f "$SERVICE_FILE" || "$INSTALL_SYSTEMD" == "true" ]] && return 0

    echo ""
    local rc=0
    ask_yes "Run VibeConde as a background service that starts on boot and keeps running after you log out?" || rc=$?
    case $rc in
        0) return 0 ;;
        2)
            info "No terminal to ask on, so no background service was set up."
            echo "    To add it, run the installer with INSTALL_SYSTEMD=true"
            return 1
            ;;
        *) return 1 ;;
    esac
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

PATH_BEGIN="# >>> vibeconde >>>"
PATH_END="# <<< vibeconde <<<"

# Add the install dir to PATH in ~/.bashrc and ~/.zshrc, once. In ~/.bashrc the
# block goes first, ahead of the usual "return if not interactive" check, so
# commands run over plain `ssh host vibeconde ...` find it too.
setup_path() {
    [[ "$MODIFY_PATH" == "false" ]] && return
    [[ ":$PATH:" == *":$INSTALL_DIR:"* ]] && return

    local block
    block=$(printf '%s\ncase ":$PATH:" in *":%s:"*) ;; *) export PATH="$PATH:%s" ;; esac\n%s' \
        "$PATH_BEGIN" "$INSTALL_DIR" "$INSTALL_DIR" "$PATH_END")
    local shell_name="${SHELL##*/}" changed=()

    if [[ -f "$HOME/.bashrc" || "$shell_name" == "bash" ]]; then
        if ! grep -qF "$PATH_BEGIN" "$HOME/.bashrc" 2> /dev/null; then
            local tmp
            tmp=$(mktemp)
            { printf '%s\n\n' "$block"; cat "$HOME/.bashrc" 2> /dev/null || true; } > "$tmp"
            cat "$tmp" > "$HOME/.bashrc"
            rm -f "$tmp"
            changed+=("~/.bashrc")
        fi
    fi
    if [[ -f "$HOME/.zshrc" || "$shell_name" == "zsh" ]]; then
        if ! grep -qF "$PATH_BEGIN" "$HOME/.zshrc" 2> /dev/null; then
            printf '\n%s\n' "$block" >> "$HOME/.zshrc"
            changed+=("~/.zshrc")
        fi
    fi

    if (( ${#changed[@]} )); then
        success "Added ${INSTALL_DIR} to PATH in ${changed[*]}"
        echo "    Open a new terminal, or run: export PATH=\"\$PATH:${INSTALL_DIR}\""
    fi
}

# Main
main() {
    echo ""
    if [[ -n "$VIBECONDE_UPDATE" ]]; then
        echo "  VibeConde Updater"
        echo "  ================="
    else
        echo "  VibeConde Installer"
        echo "  ====================="
    fi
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
    
    # Run as a background service, or restart a daemon started by hand
    if want_service; then
        setup_service || restart_daemon "$version"
    else
        restart_daemon "$version"
    fi

    setup_path
    
    echo ""
    if [[ -n "$VIBECONDE_UPDATE" ]]; then
        success "Updated to ${version}"
        echo ""
        return
    fi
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
