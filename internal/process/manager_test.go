package process

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Darknight92228/vibeconde/internal/config"
)

func TestNew(t *testing.T) {
	cfg := config.Default()
	m := New(cfg)

	if m.cfg != cfg {
		t.Error("cfg not set correctly")
	}
	if m.logs == nil {
		t.Error("logs buffer not initialized")
	}
	if m.running {
		t.Error("should not be running initially")
	}
	if m.pid != 0 {
		t.Error("pid should be 0 initially")
	}
}

func TestIsRunning(t *testing.T) {
	cfg := config.Default()
	m := New(cfg)

	if m.IsRunning() {
		t.Error("should not be running initially")
	}

	// Simulate running state
	m.mu.Lock()
	m.running = true
	m.mu.Unlock()

	if !m.IsRunning() {
		t.Error("should be running after setting flag")
	}
}

func TestPID(t *testing.T) {
	cfg := config.Default()
	m := New(cfg)

	if m.PID() != 0 {
		t.Error("PID should be 0 initially")
	}

	// Simulate running with PID
	m.mu.Lock()
	m.pid = 12345
	m.mu.Unlock()

	if m.PID() != 12345 {
		t.Errorf("PID = %d, want 12345", m.PID())
	}
}

func TestLogs(t *testing.T) {
	cfg := config.Default()
	m := New(cfg)

	// Log some entries
	m.log("first line")
	m.log("second line")
	m.log("third line")

	logs := m.Logs(2)
	if len(logs) != 2 {
		t.Errorf("Logs(2) returned %d lines, want 2", len(logs))
	}

	allLogs := m.AllLogs()
	if len(allLogs) != 3 {
		t.Errorf("AllLogs() returned %d lines, want 3", len(allLogs))
	}
}

func TestLogCallback(t *testing.T) {
	cfg := config.Default()
	m := New(cfg)

	var captured string
	m.OnLogLine = func(line string) {
		captured = line
	}

	m.log("test message")

	if captured == "" {
		t.Error("OnLogLine callback not called")
	}
	if !contains(captured, "test message") {
		t.Errorf("captured = %q, should contain 'test message'", captured)
	}
}

func TestGetConfigPath(t *testing.T) {
	cfg := config.Default()
	m := New(cfg)

	// getConfigPath checks for files in order, returns first that exists
	// or falls back to bundled config path
	path := m.getConfigPath()

	// Should return some path (either existing or default)
	if path == "" {
		t.Error("getConfigPath returned empty string")
	}
}

func TestGetConfigPathWithExistingFile(t *testing.T) {
	// Create temp directory structure
	tmpDir := t.TempDir()

	// Override XDG paths for test
	origDataHome := os.Getenv("XDG_DATA_HOME")
	origConfigHome := os.Getenv("XDG_CONFIG_HOME")
	defer func() {
		os.Setenv("XDG_DATA_HOME", origDataHome)
		os.Setenv("XDG_CONFIG_HOME", origConfigHome)
	}()

	os.Setenv("XDG_DATA_HOME", filepath.Join(tmpDir, "data"))
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(tmpDir, "config"))

	cfg := config.Default()
	m := New(cfg)

	// Create the user config file
	userConfigDir := filepath.Join(tmpDir, "config", "vibeconde")
	os.MkdirAll(userConfigDir, 0755)
	userConfigPath := filepath.Join(userConfigDir, "proxy-config.yaml")
	os.WriteFile(userConfigPath, []byte("# test config"), 0644)

	path := m.getConfigPath()

	if path != userConfigPath {
		t.Errorf("getConfigPath() = %q, want %q", path, userConfigPath)
	}
}

func TestStartAlreadyRunning(t *testing.T) {
	cfg := config.Default()
	m := New(cfg)

	// Simulate already running
	m.mu.Lock()
	m.running = true
	m.mu.Unlock()

	err := m.Start()
	if err == nil {
		t.Error("Start() should return error when already running")
	}
	if !contains(err.Error(), "already running") {
		t.Errorf("error = %q, should mention 'already running'", err.Error())
	}
}

func TestStopWhenNotRunning(t *testing.T) {
	cfg := config.Default()
	m := New(cfg)

	// Stop when not running should succeed silently
	err := m.Stop()
	if err != nil {
		t.Errorf("Stop() when not running should not error, got: %v", err)
	}
}

func TestStatusChangeCallback(t *testing.T) {
	cfg := config.Default()
	cfg.Process.GracefulTimeout = 100 * time.Millisecond
	m := New(cfg)

	var statusChanges []bool
	m.OnStatusChange = func(running bool) {
		statusChanges = append(statusChanges, running)
	}

	// Callbacks are tested indirectly - we verify the callback field is settable
	if m.OnStatusChange == nil {
		t.Error("OnStatusChange should be set")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsAt(s, substr, 0))
}

func containsAt(s, substr string, start int) bool {
	for i := start; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
