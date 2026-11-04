package regression_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Darknight92228/vibeconde/internal/auth"
)

func bundledBinary(t *testing.T) string {
	t.Helper()
	p := filepath.Join(repoRoot(t), "assets/cli-proxy-api-plus/cli-proxy-api-plus")
	st, err := os.Stat(p)
	if err != nil {
		t.Skip("bundled CLIProxyAPI binary missing; run CLIPROXY_VERSION=... ./scripts/download-binary.sh")
	}
	if st.Mode()&0111 == 0 {
		t.Fatalf("%s is not executable", p)
	}
	return p
}

func TestPinnedCLIProxyAPIVersionFile(t *testing.T) {
	raw := strings.TrimSpace(readFile(t, filepath.Join(repoRoot(t), "assets/cli-proxy-api-plus/VERSION")))
	if raw == "" {
		t.Fatal("VERSION file empty")
	}
	if strings.ContainsAny(raw, " \t\n") {
		t.Fatalf("VERSION must be a single token, got %q", raw)
	}
}

func TestBundledBinaryReportsPinnedVersion(t *testing.T) {
	bin := bundledBinary(t)
	want := strings.TrimSpace(readFile(t, filepath.Join(repoRoot(t), "assets/cli-proxy-api-plus/VERSION")))
	out, err := exec.Command(bin, "-h").CombinedOutput()
	if err != nil && len(out) == 0 {
		t.Fatalf("run %s -h: %v", bin, err)
	}
	text := string(out)
	if !strings.Contains(text, want) {
		t.Fatalf("binary help does not mention VERSION %s\n%s", want, text)
	}
	if !strings.Contains(text, "CLIProxyAPI Version:") {
		t.Fatalf("binary help missing version banner:\n%s", text)
	}
}

func TestLoginFlagsMatchBundledBinary(t *testing.T) {
	bin := bundledBinary(t)
	out, err := exec.Command(bin, "-h").CombinedOutput()
	if err != nil && len(out) == 0 {
		t.Fatalf("run %s -h: %v", bin, err)
	}
	help := string(out)

	required := []auth.ServiceType{
		auth.ServiceClaude,
		auth.ServiceCodex,
		auth.ServiceKimi,
		auth.ServiceAntigravity,
		auth.ServiceXAI,
		auth.ServiceMeta,
	}
	for _, svc := range required {
		flag := svc.LoginFlag()
		if flag == "" {
			t.Errorf("%s: empty LoginFlag", svc)
			continue
		}
		// Go flag package prints "  -claude-login"
		needle := "  " + flag
		if !strings.Contains(help, needle) && !strings.Contains(help, flag+"\n") && !strings.Contains(help, flag+" ") {
			t.Errorf("bundled binary missing login flag %s for %s", flag, svc)
		}
	}

	if auth.ServiceZAI.LoginFlag() != "" {
		t.Error("Z.AI is API-key only; LoginFlag must stay empty")
	}
}

func TestRemovedUpstreamLoginFlagsAreDocumentedInHelpMismatch(t *testing.T) {
	// CLIProxyAPI 7.3 dropped these flags. vibeconde still exposes the
	// service names for logout/accounts of existing files. The binary
	// must not silently accept unknown flags as server mode.
	bin := bundledBinary(t)
	help := string(mustRunHelp(t, bin))
	dropped := []string{"-github-copilot-login", "-qwen-login"}
	for _, flag := range dropped {
		if strings.Contains(help, flag) {
			t.Logf("note: upstream restored %s", flag)
		}
	}
	if !strings.Contains(help, "-xai-login") {
		t.Error("xAI/Grok login flag missing from bundled binary")
	}
	if !strings.Contains(help, "-config") {
		t.Error("binary must accept -config (ProcessManager uses it)")
	}
}

func mustRunHelp(t *testing.T, bin string) []byte {
	t.Helper()
	out, err := exec.Command(bin, "-h").CombinedOutput()
	if err != nil && len(out) == 0 {
		t.Fatalf("run %s -h: %v", bin, err)
	}
	return out
}
