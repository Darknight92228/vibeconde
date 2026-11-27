package regression_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Darknight92228/vibeconde/internal/config"
	"gopkg.in/yaml.v3"
)

func nested(t *testing.T, root map[string]interface{}, keys ...string) string {
	t.Helper()
	var cur interface{} = root
	for _, k := range keys {
		m, ok := cur.(map[string]interface{})
		if !ok {
			t.Fatalf("path %v: %q is not a map", keys, k)
		}
		cur = m[k]
	}
	s, _ := cur.(string)
	return s
}

// The bundled config pins the Claude and Codex client identities; they must
// survive composition into merged-config.yaml. (Grok is refreshed by the
// backend itself.)
func TestBundledClientVersionsSurviveComposition(t *testing.T) {
	dir := t.TempDir()
	bundled := filepath.Join(repoRoot(t), "assets/cli-proxy-api-plus/config.yaml")
	path, err := config.ComposeAndWriteMergedConfig(bundled, filepath.Join(dir, "none.yaml"), filepath.Join(dir, "auth"), nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]interface{}
	if err := yaml.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}

	if ua := nested(t, root, "upstream", "claude", "header-defaults", "user-agent"); !strings.HasPrefix(ua, "claude-cli/2.") {
		t.Errorf("claude user-agent = %q", ua)
	}
	if ua := nested(t, root, "oauth", "providers", "codex", "header-defaults", "user-agent"); !strings.HasPrefix(ua, "codex-tui/0.") {
		t.Errorf("codex user-agent = %q", ua)
	}

	// One failed request must not pause the only login for a provider.
	cooldown, _ := root["routing"].(map[string]interface{})["cooldown"].(map[string]interface{})
	if v, ok := cooldown["transient-error-cooldown-seconds"].(int); !ok || v != -1 {
		t.Errorf("routing.cooldown.transient-error-cooldown-seconds = %v, want -1", cooldown["transient-error-cooldown-seconds"])
	}
}
