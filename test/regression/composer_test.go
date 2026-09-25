package regression_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Darknight92228/vibeconde/internal/config"
	"gopkg.in/yaml.v3"
)

func TestComposerWritesMergedConfigInAuthDir(t *testing.T) {
	dir := t.TempDir()
	bundled := filepath.Join(dir, "bundled.yaml")
	if err := os.WriteFile(bundled, []byte("port: 8318\nhost: 127.0.0.1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	overlay := filepath.Join(dir, "proxy-config.yaml")
	if err := os.WriteFile(overlay, []byte("debug: true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	authDir := filepath.Join(dir, "auth")

	path, err := config.ComposeAndWriteMergedConfig(
		bundled,
		overlay,
		authDir,
		map[string]bool{"claude": false},
		[]string{"sk-zai-test"},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	wantPath := filepath.Join(authDir, "merged-config.yaml")
	if path != wantPath {
		t.Fatalf("merged path = %q, want %q", path, wantPath)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0600 {
		t.Errorf("merged-config mode = %o, want 0600", st.Mode().Perm())
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]interface{}
	if err := yaml.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	if root["port"] != 8318 && root["port"] != 8318.0 {
		t.Errorf("port = %#v", root["port"])
	}
	if root["debug"] != true {
		t.Errorf("overlay debug not merged: %#v", root["debug"])
	}

	excluded, _ := root["oauth-excluded-models"].(map[string]interface{})
	if excluded == nil {
		t.Fatal("oauth-excluded-models missing")
	}
	if models, _ := excluded["claude"].([]interface{}); len(models) != 1 || models[0] != "*" {
		t.Errorf("claude exclude = %#v", excluded["claude"])
	}

	compat, _ := root["openai-compatibility"].([]interface{})
	if len(compat) == 0 {
		t.Fatal("openai-compatibility missing Z.AI inject")
	}
	first, _ := compat[0].(map[string]interface{})
	if first["name"] != "zai" {
		t.Errorf("zai name = %#v", first["name"])
	}
	if first["base-url"] != "https://api.z.ai/api/coding/paas/v4" {
		t.Errorf("zai base-url = %#v", first["base-url"])
	}
}

func TestOAuthProviderCatalogIncludesLinuxXAI(t *testing.T) {
	keys := config.OAuthProviderKeys
	for _, k := range []string{"claude", "codex", "gemini", "kimi", "github-copilot", "antigravity", "qwen", "xai"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("OAuthProviderKeys missing %q", k)
		}
	}
	if keys["gemini"] != "gemini-cli" {
		t.Errorf("gemini oauth key = %q, want gemini-cli", keys["gemini"])
	}
	if config.ManagedZAIProviderName != "zai" {
		t.Errorf("managed zai name = %q", config.ManagedZAIProviderName)
	}
	reserved := config.ReservedCustomProviderKeys()
	for _, k := range []string{"claude", "xai", "zai", "gemini-cli"} {
		if _, ok := reserved[k]; !ok {
			t.Errorf("reserved keys missing %q", k)
		}
	}
}
