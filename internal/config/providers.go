package config

// Provider catalog mirrors vibeproxy ProviderCatalog.
const ManagedZAIProviderName = "zai"

// OAuthProviderKeys maps UI/service keys to oauth-excluded-models keys in CLIProxyAPI config.
var OAuthProviderKeys = map[string]string{
	"claude":         "claude",
	"codex":          "codex",
	"gemini":         "gemini-cli",
	"kimi":           "kimi",
	"github-copilot": "github-copilot",
	"antigravity":    "antigravity",
	"qwen":           "qwen",
	"xai":            "xai",
	"meta":           "meta",
}

// ReservedCustomProviderKeys are provider IDs that cannot be declared as custom openai-compatibility entries
// (except the managed zai provider which ConfigComposer injects).
func ReservedCustomProviderKeys() map[string]struct{} {
	keys := make(map[string]struct{}, len(OAuthProviderKeys)*2+1)
	for k, v := range OAuthProviderKeys {
		keys[k] = struct{}{}
		keys[v] = struct{}{}
	}
	keys[ManagedZAIProviderName] = struct{}{}
	return keys
}
