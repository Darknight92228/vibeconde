package auth

import (
	"os"
	"path/filepath"
	"time"
)

// ServiceType represents the type of AI service.
type ServiceType string

const (
	ServiceClaude      ServiceType = "claude"
	ServiceCodex       ServiceType = "codex"
	ServiceCopilot     ServiceType = "github-copilot"
	ServiceGemini      ServiceType = "gemini"
	ServiceKimi        ServiceType = "kimi"
	ServiceQwen        ServiceType = "qwen"
	ServiceAntigravity ServiceType = "antigravity"
	ServiceXAI         ServiceType = "xai"
	ServiceMeta        ServiceType = "meta"
	ServiceZAI         ServiceType = "zai"
)

// AllServices returns all supported service types.
func AllServices() []ServiceType {
	return []ServiceType{
		ServiceClaude,
		ServiceCodex,
		ServiceCopilot,
		ServiceGemini,
		ServiceKimi,
		ServiceQwen,
		ServiceAntigravity,
		ServiceXAI,
		ServiceMeta,
		ServiceZAI,
	}
}

// DisplayName returns the human-readable name for the service.
func (s ServiceType) DisplayName() string {
	switch s {
	case ServiceClaude:
		return "Claude Code"
	case ServiceCodex:
		return "Codex"
	case ServiceCopilot:
		return "GitHub Copilot"
	case ServiceGemini:
		return "Gemini"
	case ServiceKimi:
		return "Kimi"
	case ServiceQwen:
		return "Qwen"
	case ServiceAntigravity:
		return "Antigravity"
	case ServiceXAI:
		return "xAI / Grok"
	case ServiceMeta:
		return "Meta / Muse"
	case ServiceZAI:
		return "Z.AI GLM"
	default:
		return string(s)
	}
}

// LoginFlag returns the CLI flag used for login.
// Empty for Z.AI (API key flow, not OAuth).
func (s ServiceType) LoginFlag() string {
	switch s {
	case ServiceClaude:
		return "-claude-login"
	case ServiceCodex:
		return "-codex-login"
	case ServiceCopilot:
		return "-github-copilot-login"
	case ServiceGemini:
		return "-login"
	case ServiceKimi:
		return "-kimi-login"
	case ServiceQwen:
		return "-qwen-login"
	case ServiceAntigravity:
		return "-antigravity-login"
	case ServiceXAI:
		return "-xai-login"
	case ServiceMeta:
		return "-meta-login"
	case ServiceZAI:
		return ""
	default:
		return ""
	}
}

// ParseServiceType parses a string into a ServiceType.
func ParseServiceType(s string) (ServiceType, bool) {
	switch s {
	case "claude":
		return ServiceClaude, true
	case "codex":
		return ServiceCodex, true
	case "copilot", "github-copilot":
		return ServiceCopilot, true
	case "gemini":
		return ServiceGemini, true
	case "kimi":
		return ServiceKimi, true
	case "qwen":
		return ServiceQwen, true
	case "antigravity":
		return ServiceAntigravity, true
	case "xai", "grok", "x-cli", "xcli", "grok-cli":
		return ServiceXAI, true
	case "meta", "muse", "muse-code", "muse-spark":
		return ServiceMeta, true
	case "zai", "z.ai", "glm":
		return ServiceZAI, true
	default:
		return "", false
	}
}

// Account represents a single authenticated account.
type Account struct {
	ID       string      `json:"id"`        // filename
	Email    string      `json:"email"`     // email address (most services)
	Login    string      `json:"login"`     // username (Copilot)
	Type     ServiceType `json:"type"`      // service type
	Expired  *time.Time  `json:"expired"`   // expiration time
	FilePath string      `json:"file_path"` // full path to auth file
}

// IsExpired returns whether the account credentials have expired.
func (a *Account) IsExpired() bool {
	if a.Expired == nil {
		return false
	}
	return a.Expired.Before(time.Now())
}

// DisplayName returns the display name for the account.
func (a *Account) DisplayName() string {
	if a.Email != "" {
		return a.Email
	}
	if a.Login != "" {
		return a.Login
	}
	return a.ID
}

// ServiceAccounts holds all accounts for a service type.
type ServiceAccounts struct {
	Type     ServiceType `json:"type"`
	Accounts []*Account  `json:"accounts"`
}

// HasAccounts returns whether there are any accounts.
func (sa *ServiceAccounts) HasAccounts() bool {
	return len(sa.Accounts) > 0
}

// ActiveCount returns the number of non-expired accounts.
func (sa *ServiceAccounts) ActiveCount() int {
	count := 0
	for _, acc := range sa.Accounts {
		if !acc.IsExpired() {
			count++
		}
	}
	return count
}

// ExpiredCount returns the number of expired accounts.
func (sa *ServiceAccounts) ExpiredCount() int {
	count := 0
	for _, acc := range sa.Accounts {
		if acc.IsExpired() {
			count++
		}
	}
	return count
}

// AuthDir returns the path to the auth directory.
func AuthDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), ".cli-proxy-api")
	}
	return filepath.Join(home, ".cli-proxy-api")
}
