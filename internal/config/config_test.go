package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	if cfg.Server.ProxyPort != 8317 {
		t.Errorf("Server.ProxyPort = %d, want 8317", cfg.Server.ProxyPort)
	}

	if cfg.Server.BackendPort != 8318 {
		t.Errorf("Server.BackendPort = %d, want 8318", cfg.Server.BackendPort)
	}

	if cfg.Server.BindAddress != "127.0.0.1" {
		t.Errorf("Server.BindAddress = %q, want %q", cfg.Server.BindAddress, "127.0.0.1")
	}

	if cfg.Thinking.HardTokenCap != 32000 {
		t.Errorf("Thinking.HardTokenCap = %d, want 32000", cfg.Thinking.HardTokenCap)
	}

	if cfg.Thinking.MinimumHeadroom != 1024 {
		t.Errorf("Thinking.MinimumHeadroom = %d, want 1024", cfg.Thinking.MinimumHeadroom)
	}

	if cfg.Process.GracefulTimeout != 2*time.Second {
		t.Errorf("Process.GracefulTimeout = %v, want %v", cfg.Process.GracefulTimeout, 2*time.Second)
	}

	if !cfg.Process.KillOrphansOnStart {
		t.Error("Process.KillOrphansOnStart = false, want true")
	}

	if cfg.Logging.MaxLines != 1000 {
		t.Errorf("Logging.MaxLines = %d, want 1000", cfg.Logging.MaxLines)
	}
}

func TestLoadNonexistent(t *testing.T) {
	// Override config path temporarily
	origHome := os.Getenv("HOME")
	tmpDir := t.TempDir()
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", origHome)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}

	// Should return defaults when config doesn't exist
	if cfg.Server.ProxyPort != 8317 {
		t.Errorf("Server.ProxyPort = %d, want 8317", cfg.Server.ProxyPort)
	}
}

func TestLoadAndSave(t *testing.T) {
	// Override config path temporarily
	origHome := os.Getenv("HOME")
	tmpDir := t.TempDir()
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", origHome)

	// Create a custom config
	cfg := Default()
	cfg.Server.ProxyPort = 9000
	cfg.Server.BackendPort = 9001
	cfg.Thinking.HardTokenCap = 64000
	cfg.Logging.MaxLines = 500

	// Save it
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Verify file exists
	configPath := filepath.Join(tmpDir, ".config", "vibeconduit", "config.yaml")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Fatalf("Config file not created at %s", configPath)
	}

	// Load it back
	loadedCfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Verify values
	if loadedCfg.Server.ProxyPort != 9000 {
		t.Errorf("Loaded Server.ProxyPort = %d, want 9000", loadedCfg.Server.ProxyPort)
	}

	if loadedCfg.Server.BackendPort != 9001 {
		t.Errorf("Loaded Server.BackendPort = %d, want 9001", loadedCfg.Server.BackendPort)
	}

	if loadedCfg.Thinking.HardTokenCap != 64000 {
		t.Errorf("Loaded Thinking.HardTokenCap = %d, want 64000", loadedCfg.Thinking.HardTokenCap)
	}

	if loadedCfg.Logging.MaxLines != 500 {
		t.Errorf("Loaded Logging.MaxLines = %d, want 500", loadedCfg.Logging.MaxLines)
	}
}

func TestGetAuthDir(t *testing.T) {
	cfg := Default()

	// With empty AuthDir, should return default
	authDir := cfg.GetAuthDir()
	if authDir == "" {
		t.Error("GetAuthDir() returned empty string")
	}

	// With custom AuthDir
	cfg.AuthDir = "/custom/auth/dir"
	authDir = cfg.GetAuthDir()
	if authDir != "/custom/auth/dir" {
		t.Errorf("GetAuthDir() = %q, want %q", authDir, "/custom/auth/dir")
	}
}
