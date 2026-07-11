package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds all vibeconduit configuration.
type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Thinking  ThinkingConfig  `yaml:"thinking"`
	Process   ProcessConfig   `yaml:"process"`
	Limits    ProxyLimits     `yaml:"limits"`
	AuthDir   string          `yaml:"auth_dir"`
	Amp       AmpConfig       `yaml:"amp"`
	Logging   LoggingConfig   `yaml:"logging"`
	Providers ProvidersConfig `yaml:"providers"`
	Vercel    VercelConfig    `yaml:"vercel"`
}

// ServerConfig holds server-related settings.
type ServerConfig struct {
	ProxyPort   int    `yaml:"proxy_port"`
	BackendPort int    `yaml:"backend_port"`
	BindAddress string `yaml:"bind_address"`
}

// ThinkingConfig holds thinking proxy transformation settings.
type ThinkingConfig struct {
	HardTokenCap    int     `yaml:"hard_token_cap"`
	MinimumHeadroom int     `yaml:"minimum_headroom"`
	HeadroomRatio   float64 `yaml:"headroom_ratio"`
}

// ProcessConfig holds process management settings.
type ProcessConfig struct {
	GracefulTimeout    time.Duration `yaml:"graceful_timeout"`
	KillOrphansOnStart bool          `yaml:"kill_orphans_on_start"`
}

// AmpConfig holds Amp CLI integration settings.
type AmpConfig struct {
	Enabled                       bool   `yaml:"enabled"` // Must be explicitly enabled
	UpstreamURL                   string `yaml:"upstream_url"`
	RestrictManagementToLocalhost bool   `yaml:"restrict_management_to_localhost"`
}

// ProxyLimits holds proxy security limits.
type ProxyLimits struct {
	MaxBodySize       int64         `yaml:"max_body_size"`       // Max request body size in bytes
	ReadTimeout       time.Duration `yaml:"read_timeout"`        // Connection read timeout
	WriteTimeout      time.Duration `yaml:"write_timeout"`       // Connection write timeout
	BackendTimeout    time.Duration `yaml:"backend_timeout"`     // Backend connection timeout
}

// LoggingConfig holds logging settings.
type LoggingConfig struct {
	MaxLines int `yaml:"max_lines"` // Max lines in memory ring buffer
}

// ProvidersConfig holds per-provider enable toggles (mirrors vibeproxy enabledProviders).
// Missing keys default to enabled.
type ProvidersConfig struct {
	Enabled map[string]bool `yaml:"enabled"`
}

// VercelConfig holds optional Vercel AI Gateway routing for Claude requests.
type VercelConfig struct {
	Enabled bool   `yaml:"enabled"`
	APIKey  string `yaml:"api_key"`
}

// IsActive returns whether Vercel gateway routing should be used.
func (v VercelConfig) IsActive() bool {
	return v.Enabled && strings.TrimSpace(v.APIKey) != ""
}

// Default returns a Config with default values.
func Default() *Config {
	return &Config{
		Server: ServerConfig{
			ProxyPort:   8317,
			BackendPort: 8318,
			BindAddress: "127.0.0.1",
		},
		Thinking: ThinkingConfig{
			HardTokenCap:    32000,
			MinimumHeadroom: 1024,
			HeadroomRatio:   0.1,
		},
		Process: ProcessConfig{
			GracefulTimeout:    2 * time.Second,
			KillOrphansOnStart: true,
		},
		Limits: ProxyLimits{
			MaxBodySize:    100 * 1024 * 1024, // 100MB max body
			ReadTimeout:    30 * time.Second,
			WriteTimeout:   5 * time.Minute, // Long for streaming responses
			BackendTimeout: 10 * time.Second,
		},
		AuthDir: "", // Empty means use default ~/.cli-proxy-api
		Amp: AmpConfig{
			Enabled:                       false, // Disabled by default for security
			UpstreamURL:                   "https://ampcode.com",
			RestrictManagementToLocalhost: true,
		},
		Logging: LoggingConfig{
			MaxLines: 1000,
		},
		Providers: ProvidersConfig{
			Enabled: map[string]bool{},
		},
		Vercel: VercelConfig{
			Enabled: false,
			APIKey:  "",
		},
	}
}

// Load reads the config file and returns a Config.
// If the file doesn't exist, returns default config.
func Load() (*Config, error) {
	cfg := Default()

	configPath := ConfigFile()
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Config file doesn't exist, use defaults
			return cfg, nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}
	if cfg.Providers.Enabled == nil {
		cfg.Providers.Enabled = map[string]bool{}
	}

	return cfg, nil
}

// Save writes the config to the config file.
func (c *Config) Save() error {
	if err := EnsureDir(ConfigDir()); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(ConfigFile(), data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// GetAuthDir returns the auth directory, using the default if not set.
func (c *Config) GetAuthDir() string {
	if c.AuthDir != "" {
		return c.AuthDir
	}
	return AuthDir()
}
