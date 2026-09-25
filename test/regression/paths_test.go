package regression_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Darknight92228/vibeconde/internal/config"
)

func TestXDGPathsAreLinuxNotMacHomeDotDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/vc-config")
	t.Setenv("XDG_DATA_HOME", "/tmp/vc-data")
	t.Setenv("XDG_STATE_HOME", "/tmp/vc-state")
	t.Setenv("XDG_RUNTIME_DIR", "/tmp/vc-run")
	t.Setenv("HOME", "/home/vibeconde-user")

	if got := config.ConfigDir(); got != "/tmp/vc-config/vibeconde" {
		t.Errorf("ConfigDir = %q", got)
	}
	if got := config.ConfigFile(); got != "/tmp/vc-config/vibeconde/config.yaml" {
		t.Errorf("ConfigFile = %q", got)
	}
	if got := config.DataDir(); got != "/tmp/vc-data/vibeconde" {
		t.Errorf("DataDir = %q", got)
	}
	if got := config.StateDir(); got != "/tmp/vc-state/vibeconde" {
		t.Errorf("StateDir = %q", got)
	}
	if got := config.RuntimePath(); got != "/tmp/vc-run/vibeconde" {
		t.Errorf("RuntimePath = %q", got)
	}
	if got := config.SocketPath(); got != "/tmp/vc-run/vibeconde/vibeconde.sock" {
		t.Errorf("SocketPath = %q", got)
	}
	if got := config.PIDFile(); got != "/tmp/vc-run/vibeconde/vibeconde.pid" {
		t.Errorf("PIDFile = %q", got)
	}
	if got := config.LogFile(); got != "/tmp/vc-state/vibeconde/vibeconde.log" {
		t.Errorf("LogFile = %q", got)
	}

	// Auth stays on the CLIProxyAPI convention, not XDG.
	if got := config.AuthDir(); got != "/home/vibeconde-user/.cli-proxy-api" {
		t.Errorf("AuthDir = %q", got)
	}

	for _, p := range []string{
		config.ConfigDir(),
		config.DataDir(),
		config.StateDir(),
		config.RuntimePath(),
		config.SocketPath(),
	} {
		if strings.Contains(p, "/.vibeconde") || strings.Contains(p, "/.vibeproxy") || strings.Contains(p, "vibeconduit") {
			t.Errorf("path leaked macOS/old name: %s", p)
		}
	}
}

func TestXDGFallbacks(t *testing.T) {
	t.Setenv("HOME", "/home/vibeconde-user")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("XDG_RUNTIME_DIR", "")

	if got := config.ConfigHome(); got != filepath.Join("/home/vibeconde-user", ".config") {
		t.Errorf("ConfigHome fallback = %q", got)
	}
	if got := config.DataHome(); got != filepath.Join("/home/vibeconde-user", ".local", "share") {
		t.Errorf("DataHome fallback = %q", got)
	}
	if got := config.StateHome(); got != filepath.Join("/home/vibeconde-user", ".local", "state") {
		t.Errorf("StateHome fallback = %q", got)
	}
	wantRuntime := filepath.Join("/run/user", strconv.Itoa(os.Getuid()))
	if got := config.RuntimeDir(); got != wantRuntime {
		t.Errorf("RuntimeDir fallback = %q, want %q", got, wantRuntime)
	}
}

func TestBinarySearchPathsStayUnderVibeconde(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/tmp/vc-data")
	paths := config.BinarySearchPaths()
	if len(paths) != 3 {
		t.Fatalf("BinarySearchPaths len = %d, want 3", len(paths))
	}
	if paths[0] != "/tmp/vc-data/vibeconde/bin/cli-proxy-api-plus" {
		t.Errorf("user binary path = %q", paths[0])
	}
	if paths[1] != "/usr/local/share/vibeconde/bin/cli-proxy-api-plus" {
		t.Errorf("prefix binary path = %q", paths[1])
	}
	if paths[2] != "/usr/share/vibeconde/bin/cli-proxy-api-plus" {
		t.Errorf("pkg binary path = %q", paths[2])
	}
}
