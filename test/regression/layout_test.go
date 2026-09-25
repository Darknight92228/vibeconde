package regression_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLinuxServerLayout locks the files and names that make this a Linux
// VibeProxy, not a copy of the macOS Swift app.
func TestLinuxServerLayout(t *testing.T) {
	root := repoRoot(t)

	required := []string{
		"go.mod",
		"cmd/vibeconde/main.go",
		"cmd/vibeconded/main.go",
		"cmd/vibeconde-tray/main.go",
		"internal/daemon/daemon.go",
		"internal/ipc/server.go",
		"internal/ipc/client.go",
		"internal/ipc/protocol.go",
		"internal/process/manager.go",
		"internal/proxy/thinking.go",
		"internal/proxy/transform.go",
		"internal/proxy/alias.go",
		"internal/config/paths.go",
		"internal/config/composer.go",
		"internal/config/providers.go",
		"internal/auth/oauth.go",
		"internal/auth/zai.go",
		"configs/vibeconde.service",
		"install.sh",
		"uninstall.sh",
		"scripts/download-binary.sh",
		"assets/cli-proxy-api-plus/VERSION",
		"assets/cli-proxy-api-plus/config.yaml",
	}
	for _, rel := range required {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("missing required path %s: %v", rel, err)
		}
	}

	mod := readFile(t, filepath.Join(root, "go.mod"))
	if !strings.HasPrefix(mod, "module github.com/Darknight92228/vibeconde\n") {
		t.Fatalf("go.mod module line drifted:\n%s", mod[:min(len(mod), 120)])
	}

	unit := readFile(t, filepath.Join(root, "configs/vibeconde.service"))
	mustContain(t, unit, "ExecStart=/usr/bin/vibeconded", "systemd unit")
	mustContain(t, unit, "WantedBy=default.target", "systemd unit must be a user unit")
	if strings.Contains(unit, "vibeproxy") || strings.Contains(unit, "vibeconduit") {
		t.Error("systemd unit still names vibeproxy/vibeconduit")
	}

	install := readFile(t, filepath.Join(root, "install.sh"))
	mustContain(t, install, "INSTALL_DIR", "install.sh")
	mustContain(t, install, "vibeconded", "install.sh must install daemon")
	mustContain(t, install, "vibeconde", "install.sh")
	mustContain(t, install, "systemd", "install.sh optional user unit")

	download := readFile(t, filepath.Join(root, "scripts/download-binary.sh"))
	mustContain(t, download, "router-for-me/CLIProxyAPI", "download-binary.sh upstream")
	mustContain(t, download, "cli-proxy-api-plus", "historical binary name")
	mustContain(t, download, "Keep our curated config.yaml", "must not clobber Linux yaml")

	cfg := readFile(t, filepath.Join(root, "assets/cli-proxy-api-plus/config.yaml"))
	mustContain(t, cfg, "port: 8318", "bundled CLIProxyAPI port")
	mustContain(t, cfg, "host: 127.0.0.1", "bundled CLIProxyAPI bind")
	if strings.Contains(cfg, "host: \"\"") {
		t.Error("bundled config.yaml must not bind all interfaces")
	}

	forbidden := []string{
		"src/Sources/AppDelegate.swift",
		"src/Package.swift",
		"create-app-bundle.sh",
		"sparkle-entitlements.plist",
	}
	for _, rel := range forbidden {
		if _, err := os.Stat(filepath.Join(root, rel)); err == nil {
			t.Errorf("macOS VibeProxy path leaked into Linux fork: %s", rel)
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
