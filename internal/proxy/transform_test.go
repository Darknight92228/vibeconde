package proxy

import (
	"encoding/json"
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
			body:         `{"model": "claude-sonnet-4-5-20250929", "max_tokens": 1000}`,
			wantModel:    "claude-sonnet-4-5-20250929",
			wantThinking: false,
			wantModified: false,
		},
		{
			name:          "claude with thinking suffix",
			body:          `{"model": "claude-sonnet-4-5-20250929-thinking-5000", "max_tokens": 1000}`,
			wantModel:     "claude-sonnet-4-5-20250929",
			wantThinking:  true,
			wantModified:  true,
			wantBudget:    5000,
			wantMaxTokens: 6024, // 5000 + max(1024, 500) = 5000 + 1024 (minimum headroom)
		},
		{
			name:          "thinking budget capped at hard limit",
			body:          `{"model": "claude-opus-4-5-20251101-thinking-50000", "max_tokens": 1000}`,
			wantModel:     "claude-opus-4-5-20251101",
			wantThinking:  true,
			wantModified:  true,
			wantBudget:    31999, // cfg.HardTokenCap - 1
			wantMaxTokens: 32000, // capped at hard limit
		},
		{
			name:          "max_tokens adjusted when too low",
			body:          `{"model": "claude-sonnet-4-5-20250929-thinking-10000", "max_tokens": 500}`,
			wantModel:     "claude-sonnet-4-5-20250929",
			wantThinking:  true,
			wantModified:  true,
			wantBudget:    10000,
			wantMaxTokens: 11024, // 10000 + 1024 (minimum headroom)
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
			body:         `{"model": "claude-sonnet-4-5-20250929-thinking-0", "max_tokens": 1000}`,
			wantModel:    "claude-sonnet-4-5-20250929",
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
		{"/api/provider/anthropic", false}, // Provider routes pass through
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
		{"/v1/messages", "/v1/messages"}, // No /api prefix
		{"/apifoo", "/apifoo"},           // Not /api/ prefix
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
