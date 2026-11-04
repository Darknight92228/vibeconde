package auth

import (
	"testing"
	"time"
)

func TestServiceType(t *testing.T) {
	t.Run("DisplayName", func(t *testing.T) {
		tests := []struct {
			svc  ServiceType
			want string
		}{
			{ServiceClaude, "Claude Code"},
			{ServiceCodex, "Codex"},
			{ServiceCopilot, "GitHub Copilot"},
			{ServiceGemini, "Gemini"},
			{ServiceKimi, "Kimi"},
			{ServiceQwen, "Qwen"},
			{ServiceAntigravity, "Antigravity"},
			{ServiceXAI, "xAI / Grok"},
			{ServiceZAI, "Z.AI GLM"},
			{ServiceType("unknown"), "unknown"},
		}

		for _, tt := range tests {
			got := tt.svc.DisplayName()
			if got != tt.want {
				t.Errorf("%s.DisplayName() = %q, want %q", tt.svc, got, tt.want)
			}
		}
	})

	t.Run("LoginFlag", func(t *testing.T) {
		tests := []struct {
			svc  ServiceType
			want string
		}{
			{ServiceClaude, "-claude-login"},
			{ServiceCodex, "-codex-login"},
			{ServiceCopilot, "-github-copilot-login"},
			{ServiceGemini, "-login"},
			{ServiceKimi, "-kimi-login"},
			{ServiceQwen, "-qwen-login"},
			{ServiceAntigravity, "-antigravity-login"},
			{ServiceXAI, "-xai-login"},
			{ServiceZAI, ""},
			{ServiceType("unknown"), ""},
		}

		for _, tt := range tests {
			got := tt.svc.LoginFlag()
			if got != tt.want {
				t.Errorf("%s.LoginFlag() = %q, want %q", tt.svc, got, tt.want)
			}
		}
	})
}

func TestParseServiceType(t *testing.T) {
	tests := []struct {
		input string
		want  ServiceType
		ok    bool
	}{
		{"claude", ServiceClaude, true},
		{"codex", ServiceCodex, true},
		{"copilot", ServiceCopilot, true},
		{"github-copilot", ServiceCopilot, true},
		{"gemini", ServiceGemini, true},
		{"kimi", ServiceKimi, true},
		{"qwen", ServiceQwen, true},
		{"antigravity", ServiceAntigravity, true},
		{"xai", ServiceXAI, true},
		{"grok", ServiceXAI, true},
		{"xcli", ServiceXAI, true},
		{"x-cli", ServiceXAI, true},
		{"grok-cli", ServiceXAI, true},
		{"zai", ServiceZAI, true},
		{"glm", ServiceZAI, true},
		{"unknown", "", false},
		{"", "", false},
		{"CLAUDE", "", false}, // case sensitive
	}

	for _, tt := range tests {
		got, ok := ParseServiceType(tt.input)
		if ok != tt.ok {
			t.Errorf("ParseServiceType(%q) ok = %v, want %v", tt.input, ok, tt.ok)
		}
		if got != tt.want {
			t.Errorf("ParseServiceType(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestAllServices(t *testing.T) {
	services := AllServices()

	if len(services) != 10 {
		t.Errorf("AllServices() returned %d services, want 10", len(services))
	}

	expected := map[ServiceType]bool{
		ServiceClaude:      true,
		ServiceCodex:       true,
		ServiceCopilot:     true,
		ServiceGemini:      true,
		ServiceKimi:        true,
		ServiceQwen:        true,
		ServiceAntigravity: true,
		ServiceXAI:         true,
		ServiceMeta:        true,
		ServiceZAI:         true,
	}

	for _, svc := range services {
		if !expected[svc] {
			t.Errorf("unexpected service: %v", svc)
		}
	}
}

func TestAccountIsExpired(t *testing.T) {
	t.Run("nil expiration is not expired", func(t *testing.T) {
		acc := &Account{Expired: nil}
		if acc.IsExpired() {
			t.Error("nil expiration should not be expired")
		}
	})

	t.Run("future expiration is not expired", func(t *testing.T) {
		future := time.Now().Add(24 * time.Hour)
		acc := &Account{Expired: &future}
		if acc.IsExpired() {
			t.Error("future expiration should not be expired")
		}
	})

	t.Run("past expiration is expired", func(t *testing.T) {
		past := time.Now().Add(-24 * time.Hour)
		acc := &Account{Expired: &past}
		if !acc.IsExpired() {
			t.Error("past expiration should be expired")
		}
	})
}

func TestAccountDisplayName(t *testing.T) {
	t.Run("prefers email", func(t *testing.T) {
		acc := &Account{
			ID:    "file.json",
			Email: "user@example.com",
			Login: "username",
		}
		if got := acc.DisplayName(); got != "user@example.com" {
			t.Errorf("DisplayName() = %q, want user@example.com", got)
		}
	})

	t.Run("falls back to login", func(t *testing.T) {
		acc := &Account{
			ID:    "file.json",
			Email: "",
			Login: "username",
		}
		if got := acc.DisplayName(); got != "username" {
			t.Errorf("DisplayName() = %q, want username", got)
		}
	})

	t.Run("falls back to ID", func(t *testing.T) {
		acc := &Account{
			ID:    "file.json",
			Email: "",
			Login: "",
		}
		if got := acc.DisplayName(); got != "file.json" {
			t.Errorf("DisplayName() = %q, want file.json", got)
		}
	})
}

func TestServiceAccountsCounts(t *testing.T) {
	now := time.Now()
	past := now.Add(-24 * time.Hour)
	future := now.Add(24 * time.Hour)

	sa := &ServiceAccounts{
		Type: ServiceClaude,
		Accounts: []*Account{
			{ID: "active1", Expired: nil},
			{ID: "active2", Expired: &future},
			{ID: "expired1", Expired: &past},
		},
	}

	if !sa.HasAccounts() {
		t.Error("HasAccounts() = false, want true")
	}

	if got := sa.ActiveCount(); got != 2 {
		t.Errorf("ActiveCount() = %d, want 2", got)
	}

	if got := sa.ExpiredCount(); got != 1 {
		t.Errorf("ExpiredCount() = %d, want 1", got)
	}
}

func TestServiceAccountsEmpty(t *testing.T) {
	sa := &ServiceAccounts{
		Type:     ServiceClaude,
		Accounts: nil,
	}

	if sa.HasAccounts() {
		t.Error("HasAccounts() = true, want false for nil accounts")
	}

	if got := sa.ActiveCount(); got != 0 {
		t.Errorf("ActiveCount() = %d, want 0", got)
	}

	if got := sa.ExpiredCount(); got != 0 {
		t.Errorf("ExpiredCount() = %d, want 0", got)
	}
}

func TestAuthDir(t *testing.T) {
	dir := AuthDir()
	if dir == "" {
		t.Error("AuthDir() should not return empty string")
	}
}

func TestZAIAPIKeyStore(t *testing.T) {
	dir := t.TempDir()
	path, err := SaveZAIAPIKey(dir, "sk-test-abcdefghijklmnopqrstuvwxyz")
	if err != nil {
		t.Fatalf("SaveZAIAPIKey: %v", err)
	}
	if path == "" {
		t.Fatal("expected path")
	}
	keys, err := LoadActiveZAIAPIKeys(dir)
	if err != nil {
		t.Fatalf("LoadActiveZAIAPIKeys: %v", err)
	}
	if len(keys) != 1 || keys[0] != "sk-test-abcdefghijklmnopqrstuvwxyz" {
		t.Fatalf("keys = %#v", keys)
	}
}