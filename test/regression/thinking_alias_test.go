package regression_test

import (
	"encoding/json"
	"testing"

	"github.com/Darknight92228/vibeconde/internal/proxy"
)

func TestCopilotAliasesStayFactoryFriendly(t *testing.T) {
	cases := map[string]string{
		"ghcp-op-46":   "claude-opus-4.6",
		"ghcp-son-46":  "claude-sonnet-4.6",
		"ghcp-haik-45": "claude-haiku-4.5",
	}
	for alias, want := range cases {
		body, _ := json.Marshal(map[string]interface{}{"model": alias, "messages": []interface{}{}})
		out, matched := proxy.RewriteModelAlias(body)
		if !matched {
			t.Errorf("%s: alias not matched", alias)
			continue
		}
		var got map[string]interface{}
		if err := json.Unmarshal(out, &got); err != nil {
			t.Fatal(err)
		}
		if got["model"] != want {
			t.Errorf("%s -> %v, want %s", alias, got["model"], want)
		}
	}

	body, _ := json.Marshal(map[string]interface{}{"model": "gpt-5.3-codex"})
	out, matched := proxy.RewriteModelAlias(body)
	if matched {
		t.Fatalf("unknown model rewritten: %s", out)
	}
}

func TestOpus46ThinkingIsAdaptive(t *testing.T) {
	body, _ := json.Marshal(map[string]interface{}{
		"model":    "claude-opus-4.6-thinking-10000",
		"messages": []interface{}{},
	})
	res := proxy.TransformRequestBody(body, proxy.DefaultConfig())
	if !res.ThinkingEnabled || !res.Modified {
		t.Fatalf("expected thinking rewrite, enabled=%v modified=%v", res.ThinkingEnabled, res.Modified)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(res.Body, &got); err != nil {
		t.Fatal(err)
	}
	if got["model"] != "claude-opus-4.6" {
		t.Errorf("model = %v", got["model"])
	}
	thinking, _ := got["thinking"].(map[string]interface{})
	if thinking["type"] != "adaptive" {
		t.Errorf("thinking = %#v, want adaptive", thinking)
	}
	if _, hasBudget := thinking["budget_tokens"]; hasBudget {
		t.Errorf("adaptive thinking must not set budget_tokens: %#v", thinking)
	}
}

func TestOpus55ThinkingIsAdaptive(t *testing.T) {
	body, _ := json.Marshal(map[string]interface{}{
		"model": "claude-opus-5-5-thinking-10000",
	})
	res := proxy.TransformRequestBody(body, proxy.DefaultConfig())
	var got map[string]interface{}
	if err := json.Unmarshal(res.Body, &got); err != nil {
		t.Fatal(err)
	}
	if got["model"] != "claude-opus-5-5" {
		t.Errorf("model = %v", got["model"])
	}
	thinking, _ := got["thinking"].(map[string]interface{})
	if thinking["type"] != "adaptive" {
		t.Errorf("opus 5.5 thinking = %#v, want adaptive", thinking)
	}
}

func TestSonnetThinkingUsesBudgetTokens(t *testing.T) {
	body, _ := json.Marshal(map[string]interface{}{
		"model": "claude-sonnet-4.6-thinking-4000",
	})
	res := proxy.TransformRequestBody(body, proxy.DefaultConfig())
	var got map[string]interface{}
	if err := json.Unmarshal(res.Body, &got); err != nil {
		t.Fatal(err)
	}
	if got["model"] != "claude-sonnet-4.6" {
		t.Errorf("model = %v", got["model"])
	}
	thinking, _ := got["thinking"].(map[string]interface{})
	if thinking["type"] != "enabled" {
		t.Errorf("thinking type = %#v", thinking["type"])
	}
	if thinking["budget_tokens"] != float64(4000) {
		t.Errorf("budget_tokens = %#v", thinking["budget_tokens"])
	}
}

func TestAntigravityThinkingKeepsSuffix(t *testing.T) {
	body, _ := json.Marshal(map[string]interface{}{
		"model": "gemini-claude-opus-4-6-thinking-10000",
	})
	res := proxy.TransformRequestBody(body, proxy.DefaultConfig())
	var got map[string]interface{}
	if err := json.Unmarshal(res.Body, &got); err != nil {
		t.Fatal(err)
	}
	if got["model"] != "gemini-claude-opus-4-6-thinking" {
		t.Errorf("antigravity model = %v", got["model"])
	}
}

func TestAmpPathRewriteContract(t *testing.T) {
	rewritten, ok := proxy.RewriteAmpPath("/auth/cli-login")
	if !ok || rewritten != "/api/auth/cli-login" {
		t.Errorf("cli-login rewrite = %q ok=%v", rewritten, ok)
	}
	rewritten, ok = proxy.RewriteAmpPath("/provider/anthropic")
	if !ok || rewritten != "/api/provider/anthropic" {
		t.Errorf("provider rewrite = %q ok=%v", rewritten, ok)
	}
	if proxy.IsAmpManagementPath("/api/provider/x") {
		t.Error("/api/provider/* must pass through to CLIProxyAPI")
	}
	if !proxy.IsAmpManagementPath("/api/auth/cli-login") {
		t.Error("/api/auth must be treated as Amp management")
	}
}

func TestStripCacheControlDoesNotDropBody(t *testing.T) {
	body := []byte(`{"model":"claude-sonnet-4.6","messages":[{"role":"user","content":[{"type":"text","text":"hi","cache_control":{"type":"ephemeral"}}]}]}`)
	out, ok := proxy.StripCacheControl(body)
	if !ok {
		t.Fatal("expected cache_control strip")
	}
	if string(out) == string(body) {
		t.Fatal("body unchanged")
	}
	var got map[string]interface{}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got["model"] != "claude-sonnet-4.6" {
		t.Errorf("model dropped: %#v", got["model"])
	}
}
