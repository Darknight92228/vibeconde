#!/bin/bash
#
# VibeConde Uninstaller
# Usage: curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/uninstall.sh | bash
#
set -euo pipefail

INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"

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

main() {
    echo ""
    echo "  VibeConde Uninstaller"
    echo "  ======================="
    echo ""
    
    # Stop service if running
    if command -v systemctl &> /dev/null; then
        info "Stopping systemd service..."
        systemctl --user stop vibeconde 2>/dev/null || true
        systemctl --user disable vibeconde 2>/dev/null || true
    fi
    
    # Stop daemon if running
    if [[ -f "${INSTALL_DIR}/vibeconde" ]]; then
        info "Stopping daemon..."
        "${INSTALL_DIR}/vibeconde" stop 2>/dev/null || true
    fi
    
    # Remove binaries
    info "Removing binaries..."
    rm -f "${INSTALL_DIR}/vibeconde"
    rm -f "${INSTALL_DIR}/vibeconded"
    rm -f "${INSTALL_DIR}/vibeconde-tray"
    
    # Remove data directory
    local data_dir="${XDG_DATA_HOME:-$HOME/.local/share}/vibeconde"
    if [[ -d "$data_dir" ]]; then
        info "Removing data directory..."
        rm -rf "$data_dir"
    fi
    
    # Remove systemd service
    local systemd_service="${HOME}/.config/systemd/user/vibeconde.service"
    if [[ -f "$systemd_service" ]]; then
        info "Removing systemd service..."
        rm -f "$systemd_service"
        systemctl --user daemon-reload 2>/dev/null || true
    fi
    
    # Remove the PATH block added by install.sh
    local rc
    for rc in "$HOME/.bashrc" "$HOME/.zshrc"; do
        if [[ -f "$rc" ]] && grep -qF "# >>> vibeconde >>>" "$rc"; then
            info "Removing PATH entry from ${rc}..."
            sed -i '/^# >>> vibeconde >>>$/,/^# <<< vibeconde <<<$/d' "$rc"
        fi
    done

    # Remove runtime files
    local runtime_dir="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}/vibeconde"
    if [[ -d "$runtime_dir" ]]; then
        info "Removing runtime files..."
        rm -rf "$runtime_dir"
    fi
    
    echo ""
    success "VibeConde has been uninstalled"
    echo ""
    echo "Note: Configuration in ~/.config/vibeconde was preserved."
    echo "      Auth files in ~/.cli-proxy-api were preserved."
    echo "      Remove manually if desired."
    echo ""
}

main "$@"
