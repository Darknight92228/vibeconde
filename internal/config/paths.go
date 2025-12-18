package config

import (
	"os"
	"path/filepath"
	"strconv"
)

// XDG Base Directory paths following the specification
// https://specifications.freedesktop.org/basedir-spec/basedir-spec-latest.html

// ConfigHome returns the XDG config home directory.
// Defaults to ~/.config if XDG_CONFIG_HOME is not set.
func ConfigHome() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return dir
	}
	return filepath.Join(os.Getenv("HOME"), ".config")
}

// DataHome returns the XDG data home directory.
// Defaults to ~/.local/share if XDG_DATA_HOME is not set.
func DataHome() string {
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return dir
	}
	return filepath.Join(os.Getenv("HOME"), ".local", "share")
}

// StateHome returns the XDG state home directory.
// Defaults to ~/.local/state if XDG_STATE_HOME is not set.
func StateHome() string {
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
		return dir
	}
	return filepath.Join(os.Getenv("HOME"), ".local", "state")
}

// RuntimeDir returns the XDG runtime directory.
// Defaults to /run/user/$UID if XDG_RUNTIME_DIR is not set.
func RuntimeDir() string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		return dir
	}
	return filepath.Join("/run/user", strconv.Itoa(os.Getuid()))
}

// VibeConduit-specific paths

// ConfigDir returns the vibeconduit config directory.
func ConfigDir() string {
	return filepath.Join(ConfigHome(), "vibeconduit")
}

// ConfigFile returns the path to the vibeconduit config file.
func ConfigFile() string {
	return filepath.Join(ConfigDir(), "config.yaml")
}

// DataDir returns the vibeconduit data directory.
func DataDir() string {
	return filepath.Join(DataHome(), "vibeconduit")
}

// StateDir returns the vibeconduit state directory (for logs).
func StateDir() string {
	return filepath.Join(StateHome(), "vibeconduit")
}

// RuntimePath returns the vibeconduit runtime directory (for socket, PID).
func RuntimePath() string {
	return filepath.Join(RuntimeDir(), "vibeconduit")
}

// SocketPath returns the path to the IPC socket.
func SocketPath() string {
	return filepath.Join(RuntimePath(), "vibeconduit.sock")
}

// PIDFile returns the path to the daemon PID file.
func PIDFile() string {
	return filepath.Join(RuntimePath(), "vibeconduit.pid")
}

// LogFile returns the path to the log file.
func LogFile() string {
	return filepath.Join(StateDir(), "vibeconduit.log")
}

// AuthDir returns the directory where CLI proxy API stores credentials.
// This is shared with the upstream project.
func AuthDir() string {
	return filepath.Join(os.Getenv("HOME"), ".cli-proxy-api")
}

// BinaryPath returns the path where the cli-proxy-api-plus binary is stored.
// Checks multiple locations in order of preference.
func BinaryPath() string {
	// Check user data directory first
	userPath := filepath.Join(DataDir(), "bin", "cli-proxy-api-plus")
	if _, err := os.Stat(userPath); err == nil {
		return userPath
	}

	// Check system install location
	systemPath := "/usr/local/share/vibeconduit/bin/cli-proxy-api-plus"
	if _, err := os.Stat(systemPath); err == nil {
		return systemPath
	}

	// Check /usr/share for package installs
	pkgPath := "/usr/share/vibeconduit/bin/cli-proxy-api-plus"
	if _, err := os.Stat(pkgPath); err == nil {
		return pkgPath
	}

	// Return user path as default (even if it doesn't exist yet)
	return userPath
}

// BinarySearchPaths returns all paths where the binary might be found.
func BinarySearchPaths() []string {
	return []string{
		filepath.Join(DataDir(), "bin", "cli-proxy-api-plus"),
		"/usr/local/share/vibeconduit/bin/cli-proxy-api-plus",
		"/usr/share/vibeconduit/bin/cli-proxy-api-plus",
	}
}

// EnsureDir creates a directory if it doesn't exist.
func EnsureDir(path string) error {
	return os.MkdirAll(path, 0755)
}
