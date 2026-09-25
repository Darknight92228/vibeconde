package regression_test

import (
	"testing"
	"time"

	"github.com/Darknight92228/vibeconde/internal/config"
	"github.com/Darknight92228/vibeconde/internal/proxy"
)

func TestDefaultServerIsLoopbackThinkingAndBackendPorts(t *testing.T) {
	cfg := config.Default()
	if cfg.Server.ProxyPort != 8317 {
		t.Errorf("proxy_port = %d, want 8317 (ThinkingProxy)", cfg.Server.ProxyPort)
	}
	if cfg.Server.BackendPort != 8318 {
		t.Errorf("backend_port = %d, want 8318 (CLIProxyAPI)", cfg.Server.BackendPort)
	}
	if cfg.Server.BindAddress != "127.0.0.1" {
		t.Errorf("bind_address = %q, want 127.0.0.1", cfg.Server.BindAddress)
	}
	if cfg.Amp.Enabled {
		t.Error("Amp must default off on a Linux server")
	}
	if cfg.Amp.UpstreamURL != "https://ampcode.com" {
		t.Errorf("Amp upstream = %q", cfg.Amp.UpstreamURL)
	}
	if !cfg.Amp.RestrictManagementToLocalhost {
		t.Error("Amp management must stay localhost-restricted")
	}
	if cfg.Vercel.Enabled || cfg.Vercel.APIKey != "" {
		t.Error("Vercel gateway must default off")
	}
	if cfg.Thinking.HardTokenCap != 32000 {
		t.Errorf("hard_token_cap = %d", cfg.Thinking.HardTokenCap)
	}
	if cfg.Thinking.MinimumHeadroom != 1024 {
		t.Errorf("minimum_headroom = %d", cfg.Thinking.MinimumHeadroom)
	}
	if cfg.Thinking.HeadroomRatio != 0.1 {
		t.Errorf("headroom_ratio = %v", cfg.Thinking.HeadroomRatio)
	}
	if cfg.Limits.MaxBodySize != 100*1024*1024 {
		t.Errorf("max_body_size = %d", cfg.Limits.MaxBodySize)
	}
	if cfg.Limits.WriteTimeout != 5*time.Minute {
		t.Errorf("write_timeout = %s (streaming needs a long timeout)", cfg.Limits.WriteTimeout)
	}
	if cfg.GetAuthDir() == "" {
		t.Error("GetAuthDir empty")
	}
}

func TestThinkingProxyDefaultConfigMatchesDaemon(t *testing.T) {
	cfg := config.Default()
	pt := proxy.DefaultConfig()
	if pt.HardTokenCap != cfg.Thinking.HardTokenCap {
		t.Errorf("proxy HardTokenCap %d != config %d", pt.HardTokenCap, cfg.Thinking.HardTokenCap)
	}
	if pt.MinimumHeadroom != cfg.Thinking.MinimumHeadroom {
		t.Errorf("proxy MinimumHeadroom %d != config %d", pt.MinimumHeadroom, cfg.Thinking.MinimumHeadroom)
	}
	if pt.HeadroomRatio != cfg.Thinking.HeadroomRatio {
		t.Errorf("proxy HeadroomRatio %v != config %v", pt.HeadroomRatio, cfg.Thinking.HeadroomRatio)
	}
}

func TestBundledCLIProxyAPIConfigStaysLocalhost8318(t *testing.T) {
	root := repoRoot(t)
	yaml := readFile(t, root+"/assets/cli-proxy-api-plus/config.yaml")
	mustContain(t, yaml, "port: 8318", "bundled yaml")
	mustContain(t, yaml, "host: 127.0.0.1", "bundled yaml")
	mustContain(t, yaml, "amp-restrict-management-to-localhost: true", "bundled yaml")
	mustContain(t, yaml, `auth-dir: "~/.cli-proxy-api"`, "bundled yaml")
	mustContain(t, yaml, `request-timeout: "10m"`, "thinking requests need a long timeout")
}
