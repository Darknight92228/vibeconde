package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestComposeRuntimeConfigInjectsZAI(t *testing.T) {
	base := map[string]interface{}{
		"port": 8318,
		"host": "127.0.0.1",
	}
	merged := ComposeRuntimeConfig(ComposeRuntimeOptions{
		BaseRoot:                   base,
		ReservedCustomProviderKeys: ReservedCustomProviderKeys(),
		ZAIAPIKeys:                 []string{"sk-zai-test"},
		IncludeManagedZAIProvider:  true,
		ManagedZAIProviderName:     ManagedZAIProviderName,
	})

	compat := asMapSlice(merged["openai-compatibility"])
	if len(compat) != 1 {
		t.Fatalf("expected 1 openai-compatibility entry, got %d", len(compat))
	}
	if name, _ := compat[0]["name"].(string); name != "zai" {
		t.Fatalf("name = %v", compat[0]["name"])
	}
	keys := apiKeyEntries(compat[0])
	if len(keys) != 1 || keys[0]["api-key"] != "sk-zai-test" {
		t.Fatalf("api keys = %#v", keys)
	}
}

func TestComposeRuntimeConfigDisablesOAuthProvider(t *testing.T) {
	base := map[string]interface{}{
		"port": 8318,
	}
	merged := ComposeRuntimeConfig(ComposeRuntimeOptions{
		BaseRoot:                  base,
		DisabledOAuthProviderKeys: []string{"claude"},
	})
	excluded := asStringKeyedMap(merged["oauth-excluded-models"])
	models, ok := excluded["claude"].([]interface{})
	if !ok || len(models) != 1 || models[0] != "*" {
		t.Fatalf("oauth-excluded-models = %#v", merged["oauth-excluded-models"])
	}
}

func TestComposeAndWriteMergedConfig(t *testing.T) {
	dir := t.TempDir()
	bundled := filepath.Join(dir, "bundled.yaml")
	if err := os.WriteFile(bundled, []byte("port: 8318\nhost: 127.0.0.1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	authDir := filepath.Join(dir, "auth")
	path, err := ComposeAndWriteMergedConfig(
		bundled,
		filepath.Join(dir, "missing-user.yaml"),
		authDir,
		map[string]bool{"claude": false},
		[]string{"sk-zai"},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	root, err := LoadYAMLMap(path)
	if err != nil {
		t.Fatal(err)
	}
	excluded := asStringKeyedMap(root["oauth-excluded-models"])
	if excluded == nil || excluded["claude"] == nil {
		t.Fatalf("expected claude excluded, got %#v", root["oauth-excluded-models"])
	}
	compat := asMapSlice(root["openai-compatibility"])
	if len(compat) != 1 {
		t.Fatalf("expected zai provider entry, got %#v", root["openai-compatibility"])
	}
}