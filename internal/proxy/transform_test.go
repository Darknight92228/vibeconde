package proxy

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTransformRequestBody(t *testing.T) {
	cfg := DefaultConfig()

	tests := []struct {
		name            string
		body            string
		wantModel       string
		wantThinking    bool
		wantModified    bool
		wantBudget      int
		wantMaxTokens   int
		wantAdaptive    bool
		wantPassThrough bool // thinking enabled but body unmodified
	}{
		{
			name:         "non-claude model unchanged",
			body:         `{"model": "gpt-4", "max_tokens": 1000}`,
			wantModel:    "gpt-4",
			wantThinking: false,
			wantModified: false,
		},
		{
			name:         "claude without thinking suffix unchanged",
			body:         `{"model": "claude-sonnet-4-6", "max_tokens": 1000}`,
			wantModel:    "claude-sonnet-4-6",
			wantThinking: false,
			wantModified: false,
		},
		{
			name:          "claude with thinking suffix",
			body:          `{"model": "claude-sonnet-4-6-thinking-5000", "max_tokens": 1000}`,
			wantModel:     "claude-sonnet-4-6",
			wantThinking:  true,
			wantModified:  true,
			wantBudget:    5000,
			wantMaxTokens: 6024, // 5000 + max(1024, 500) = 5000 + 1024
		},
		{
			name:          "thinking budget capped at hard limit",
			body:          `{"model": "claude-sonnet-4-6-thinking-50000", "max_tokens": 1000}`,
			wantModel:     "claude-sonnet-4-6",
			wantThinking:  true,
			wantModified:  true,
			wantBudget:    31999,
			wantMaxTokens: 32000,
		},
		{
			name:          "max_tokens adjusted when too low",
			body:          `{"model": "claude-sonnet-4-6-thinking-10000", "max_tokens": 500}`,
			wantModel:     "claude-sonnet-4-6",
			wantThinking:  true,
			wantModified:  true,
			wantBudget:    10000,
			wantMaxTokens: 11024,
		},
		{
			name:         "opus 4.7 uses adaptive thinking",
			body:         `{"model": "claude-opus-4-7-thinking-10000", "max_tokens": 1000}`,
			wantModel:    "claude-opus-4-7",
			wantThinking: true,
			wantModified: true,
			wantAdaptive: true,
		},
		{
			name:         "opus 4.6 uses adaptive thinking",
			body:         `{"model": "claude-opus-4-6-thinking-8000", "max_tokens": 1000}`,
			wantModel:    "claude-opus-4-6",
			wantThinking: true,
			wantModified: true,
			wantAdaptive: true,
		},
		{
			name:            "gemini-claude thinking suffix preserves -thinking",
			body:            `{"model": "gemini-claude-opus-4-6-thinking-10000", "max_tokens": 1000}`,
			wantModel:       "gemini-claude-opus-4-6-thinking",
			wantThinking:    true,
			wantModified:    true,
			wantAdaptive:    true,
		},
		{
			name:            "gemini-claude bare -thinking enables beta only",
			body:            `{"model": "gemini-claude-sonnet-4-6-thinking", "max_tokens": 1000}`,
			wantModel:       "gemini-claude-sonnet-4-6-thinking",
			wantThinking:    true,
			wantModified:    false,
			wantPassThrough: true,
		},
		{
			name:         "invalid json unchanged",
			body:         `not json`,
			wantModified: false,
		},
		{
			name:         "empty body unchanged",
			body:         `{}`,
			wantModified: false,
		},
		{
			name:         "thinking suffix with zero budget strips suffix only",
			body:         `{"model": "claude-sonnet-4-6-thinking-0", "max_tokens": 1000}`,
			wantModel:    "claude-sonnet-4-6",
			wantThinking: false,
			wantModified: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TransformRequestBody([]byte(tt.body), cfg)

			if result.ThinkingEnabled != tt.wantThinking {
				t.Errorf("ThinkingEnabled = %v, want %v", result.ThinkingEnabled, tt.wantThinking)
			}

			if result.Modified != tt.wantModified {
				t.Errorf("Modified = %v, want %v", result.Modified, tt.wantModified)
			}

			if tt.wantPassThrough {
				return
			}

			if !result.Modified {
				return
			}

			var req map[string]interface{}
			if err := json.Unmarshal(result.Body, &req); err != nil {
				t.Fatalf("Failed to unmarshal result body: %v", err)
			}

			if model, ok := req["model"].(string); ok {
				if model != tt.wantModel {
					t.Errorf("model = %q, want %q", model, tt.wantModel)
				}
			}

			if tt.wantThinking {
				thinking, ok := req["thinking"].(map[string]interface{})
				if !ok {
					t.Fatal("thinking parameter not found")
				}

				if tt.wantAdaptive {
					if thinkType, _ := thinking["type"].(string); thinkType != "adaptive" {
						t.Errorf("thinking.type = %q, want %q", thinkType, "adaptive")
					}
					if _, hasBudget := thinking["budget_tokens"]; hasBudget {
						t.Error("adaptive thinking should not include budget_tokens")
					}
					return
				}

				if thinkType, _ := thinking["type"].(string); thinkType != "enabled" {
					t.Errorf("thinking.type = %q, want %q", thinkType, "enabled")
				}

				if budget, ok := thinking["budget_tokens"].(float64); ok {
					if int(budget) != tt.wantBudget {
						t.Errorf("thinking.budget_tokens = %d, want %d", int(budget), tt.wantBudget)
					}
				} else {
					t.Error("thinking.budget_tokens not found")
				}

				if maxTokens, ok := req["max_tokens"].(float64); ok {
					if int(maxTokens) != tt.wantMaxTokens {
						t.Errorf("max_tokens = %d, want %d", int(maxTokens), tt.wantMaxTokens)
					}
				}
			}
		})
	}
}

func TestRewriteModelAlias(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantModel   string
		wantMatched bool
	}{
		{
			name:        "opus alias",
			body:        `{"model":"ghcp-op-46","messages":[]}`,
			wantModel:   "claude-opus-4.6",
			wantMatched: true,
		},
		{
			name:        "sonnet alias",
			body:        `{"model":"ghcp-son-46"}`,
			wantModel:   "claude-sonnet-4.6",
			wantMatched: true,
		},
		{
			name:        "haiku alias",
			body:        `{"model":"ghcp-haik-45"}`,
			wantModel:   "claude-haiku-4.5",
			wantMatched: true,
		},
		{
			name:        "unknown unchanged",
			body:        `{"model":"gpt-5.3-codex"}`,
			wantModel:   "gpt-5.3-codex",
			wantMatched: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, matched := RewriteModelAlias([]byte(tt.body))
			if matched != tt.wantMatched {
				t.Errorf("matched = %v, want %v", matched, tt.wantMatched)
			}
			var req map[string]interface{}
			if err := json.Unmarshal(out, &req); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if model, _ := req["model"].(string); model != tt.wantModel {
				t.Errorf("model = %q, want %q", model, tt.wantModel)
			}
		})
	}
}

func TestStripCacheControl(t *testing.T) {
	body := `{"model":"claude-opus-4-7","system":[{"type":"text","text":"hi","cache_control":{"type":"ephemeral"}}],"messages":[{"role":"user","content":[{"type":"text","text":"x","cache_control":{"type":"ephemeral"}}]}]}`
	out, ok := StripCacheControl([]byte(body))
	if !ok {
		t.Fatal("expected cache_control to be stripped")
	}
	if strings.Contains(string(out), "cache_control") {
		t.Errorf("cache_control still present: %s", out)
	}
}

func TestRewriteAmpPath(t *testing.T) {
	tests := []struct {
		path        string
		wantPath    string
		wantChanged bool
	}{
		{"/auth/cli-login", "/api/auth/cli-login", true},
		{"/auth/cli-login?redirect=http://localhost", "/api/auth/cli-login?redirect=http://localhost", true},
		{"/provider/anthropic/messages", "/api/provider/anthropic/messages", true},
		{"/v1/messages", "/v1/messages", false},
		{"/api/messages", "/api/messages", false},
		{"/", "/", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			gotPath, gotChanged := RewriteAmpPath(tt.path)
			if gotPath != tt.wantPath {
				t.Errorf("RewriteAmpPath(%q) path = %q, want %q", tt.path, gotPath, tt.wantPath)
			}
			if gotChanged != tt.wantChanged {
				t.Errorf("RewriteAmpPath(%q) changed = %v, want %v", tt.path, gotChanged, tt.wantChanged)
			}
		})
	}
}

func TestIsAmpManagementPath(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"/api/auth/login", true},
		{"/api/user/info", true},
		{"/api/threads/123", true},
		{"/api/provider/anthropic", false},
		{"/v1/messages", false},
		{"/auth/login", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := IsAmpManagementPath(tt.path)
			if got != tt.want {
				t.Errorf("IsAmpManagementPath(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestGetAmpPathWithoutPrefix(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"/api/auth/login", "/auth/login"},
		{"/api/user", "/user"},
		{"/v1/messages", "/v1/messages"},
		{"/apifoo", "/apifoo"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := GetAmpPathWithoutPrefix(tt.path)
			if got != tt.want {
				t.Errorf("GetAmpPathWithoutPrefix(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
