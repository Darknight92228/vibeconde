package config

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestConfigHome(t *testing.T) {
	t.Run("uses XDG_CONFIG_HOME if set", func(t *testing.T) {
		original := os.Getenv("XDG_CONFIG_HOME")
		defer os.Setenv("XDG_CONFIG_HOME", original)

		os.Setenv("XDG_CONFIG_HOME", "/custom/config")
		if got := ConfigHome(); got != "/custom/config" {
			t.Errorf("ConfigHome() = %q, want /custom/config", got)
		}
	})

	t.Run("defaults to ~/.config", func(t *testing.T) {
		original := os.Getenv("XDG_CONFIG_HOME")
		defer os.Setenv("XDG_CONFIG_HOME", original)

		os.Setenv("XDG_CONFIG_HOME", "")
		home := os.Getenv("HOME")
		want := filepath.Join(home, ".config")
		if got := ConfigHome(); got != want {
			t.Errorf("ConfigHome() = %q, want %q", got, want)
		}
	})
}

func TestDataHome(t *testing.T) {
	t.Run("uses XDG_DATA_HOME if set", func(t *testing.T) {
		original := os.Getenv("XDG_DATA_HOME")
		defer os.Setenv("XDG_DATA_HOME", original)

		os.Setenv("XDG_DATA_HOME", "/custom/data")
		if got := DataHome(); got != "/custom/data" {
			t.Errorf("DataHome() = %q, want /custom/data", got)
		}
	})

	t.Run("defaults to ~/.local/share", func(t *testing.T) {
		original := os.Getenv("XDG_DATA_HOME")
		defer os.Setenv("XDG_DATA_HOME", original)

		os.Setenv("XDG_DATA_HOME", "")
		home := os.Getenv("HOME")
		want := filepath.Join(home, ".local", "share")
		if got := DataHome(); got != want {
			t.Errorf("DataHome() = %q, want %q", got, want)
		}
	})
}

func TestStateHome(t *testing.T) {
	t.Run("uses XDG_STATE_HOME if set", func(t *testing.T) {
		original := os.Getenv("XDG_STATE_HOME")
		defer os.Setenv("XDG_STATE_HOME", original)

		os.Setenv("XDG_STATE_HOME", "/custom/state")
		if got := StateHome(); got != "/custom/state" {
			t.Errorf("StateHome() = %q, want /custom/state", got)
		}
	})

	t.Run("defaults to ~/.local/state", func(t *testing.T) {
		original := os.Getenv("XDG_STATE_HOME")
		defer os.Setenv("XDG_STATE_HOME", original)

		os.Setenv("XDG_STATE_HOME", "")
		home := os.Getenv("HOME")
		want := filepath.Join(home, ".local", "state")
		if got := StateHome(); got != want {
			t.Errorf("StateHome() = %q, want %q", got, want)
		}
	})
}

func TestRuntimeDir(t *testing.T) {
	t.Run("uses XDG_RUNTIME_DIR if set", func(t *testing.T) {
		original := os.Getenv("XDG_RUNTIME_DIR")
		defer os.Setenv("XDG_RUNTIME_DIR", original)

		os.Setenv("XDG_RUNTIME_DIR", "/run/user/test")
		if got := RuntimeDir(); got != "/run/user/test" {
			t.Errorf("RuntimeDir() = %q, want /run/user/test", got)
		}
	})

	t.Run("defaults to /run/user/UID", func(t *testing.T) {
		original := os.Getenv("XDG_RUNTIME_DIR")
		defer os.Setenv("XDG_RUNTIME_DIR", original)

		os.Setenv("XDG_RUNTIME_DIR", "")
		uid := strconv.Itoa(os.Getuid())
		want := filepath.Join("/run/user", uid)
		if got := RuntimeDir(); got != want {
			t.Errorf("RuntimeDir() = %q, want %q", got, want)
		}
	})
}

func TestConfigDir(t *testing.T) {
	dir := ConfigDir()
	if !filepath.IsAbs(dir) {
		t.Errorf("ConfigDir() = %q, should be absolute path", dir)
	}
	if filepath.Base(dir) != "vibeconduit" {
		t.Errorf("ConfigDir() = %q, should end with vibeconduit", dir)
	}
}

func TestConfigFile(t *testing.T) {
	file := ConfigFile()
	if filepath.Base(file) != "config.yaml" {
		t.Errorf("ConfigFile() = %q, should end with config.yaml", file)
	}
}

func TestDataDir(t *testing.T) {
	dir := DataDir()
	if !filepath.IsAbs(dir) {
		t.Errorf("DataDir() = %q, should be absolute path", dir)
	}
	if filepath.Base(dir) != "vibeconduit" {
		t.Errorf("DataDir() = %q, should end with vibeconduit", dir)
	}
}

func TestStateDir(t *testing.T) {
	dir := StateDir()
	if !filepath.IsAbs(dir) {
		t.Errorf("StateDir() = %q, should be absolute path", dir)
	}
	if filepath.Base(dir) != "vibeconduit" {
		t.Errorf("StateDir() = %q, should end with vibeconduit", dir)
	}
}

func TestRuntimePath(t *testing.T) {
	path := RuntimePath()
	if filepath.Base(path) != "vibeconduit" {
		t.Errorf("RuntimePath() = %q, should end with vibeconduit", path)
	}
}

func TestSocketPath(t *testing.T) {
	path := SocketPath()
	if filepath.Base(path) != "vibeconduit.sock" {
		t.Errorf("SocketPath() = %q, should end with vibeconduit.sock", path)
	}
}

func TestPIDFile(t *testing.T) {
	path := PIDFile()
	if filepath.Base(path) != "vibeconduit.pid" {
		t.Errorf("PIDFile() = %q, should end with vibeconduit.pid", path)
	}
}

func TestLogFile(t *testing.T) {
	path := LogFile()
	if filepath.Base(path) != "vibeconduit.log" {
		t.Errorf("LogFile() = %q, should end with vibeconduit.log", path)
	}
}

func TestAuthDir(t *testing.T) {
	dir := AuthDir()
	if filepath.Base(dir) != ".cli-proxy-api" {
		t.Errorf("AuthDir() = %q, should end with .cli-proxy-api", dir)
	}
}

func TestBinaryPath(t *testing.T) {
	path := BinaryPath()
	if path == "" {
		t.Error("BinaryPath() should not return empty string")
	}
	if filepath.Base(path) != "cli-proxy-api-plus" {
		t.Errorf("BinaryPath() = %q, should end with cli-proxy-api-plus", path)
	}
}

func TestBinarySearchPaths(t *testing.T) {
	paths := BinarySearchPaths()
	if len(paths) < 1 {
		t.Error("BinarySearchPaths() should return at least one path")
	}
	for _, p := range paths {
		if filepath.Base(p) != "cli-proxy-api-plus" {
			t.Errorf("path %q should end with cli-proxy-api-plus", p)
		}
	}
}

func TestEnsureDir(t *testing.T) {
	tmpDir := t.TempDir()
	newDir := filepath.Join(tmpDir, "a", "b", "c")

	if err := EnsureDir(newDir); err != nil {
		t.Fatalf("EnsureDir() error = %v", err)
	}

	info, err := os.Stat(newDir)
	if err != nil {
		t.Fatalf("directory not created: %v", err)
	}
	if !info.IsDir() {
		t.Error("created path is not a directory")
	}

	// Calling again should succeed
	if err := EnsureDir(newDir); err != nil {
		t.Fatalf("EnsureDir() on existing dir error = %v", err)
	}
}
