package regression_test

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/Darknight92228/vibeconde/internal/auth"
	"github.com/Darknight92228/vibeconde/internal/ipc"
)

func TestJSONRPCMethodsTheCLIDependsOn(t *testing.T) {
	src := readFile(t, filepath.Join(repoRoot(t), "internal/daemon/daemon.go"))
	for _, method := range []string{
		"status",
		"start",
		"stop",
		"logs",
		"accounts",
		"login",
		"logout",
		"zai_add",
		"zai_list",
		"zai_remove",
		"provider_list",
		"provider_set",
		"provider_key_add",
	} {
		mustContain(t, src, `case "`+method+`":`, "HandleMethod "+method)
	}
}

func TestStatusResultCarriesPorts(t *testing.T) {
	id := 1
	raw, err := ipc.NewResponse(&id, ipc.StatusResult{
		Running:     true,
		PID:         42,
		ProxyPort:   8317,
		BackendPort: 8318,
		Uptime:      9,
		Version:     "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if raw.JSONRPC != "2.0" {
		t.Errorf("jsonrpc = %q", raw.JSONRPC)
	}
	var result ipc.StatusResult
	if err := json.Unmarshal(raw.Result, &result); err != nil {
		t.Fatal(err)
	}
	if result.ProxyPort != 8317 || result.BackendPort != 8318 {
		t.Errorf("ports = %d/%d", result.ProxyPort, result.BackendPort)
	}
}

func TestLoginParamsKeepQwenEmailAndZAIKey(t *testing.T) {
	p := ipc.LoginParams{Service: "qwen", Email: "a@b.c"}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var got ipc.LoginParams
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Email != "a@b.c" {
		t.Errorf("email = %q", got.Email)
	}

	z := ipc.LoginParams{Service: "zai", APIKey: "sk-test"}
	zb, err := json.Marshal(z)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(zb, &got); err != nil {
		t.Fatal(err)
	}
	if got.APIKey != "sk-test" {
		t.Errorf("api_key = %q", got.APIKey)
	}
}

func TestServiceParseAliasesForLinuxCLI(t *testing.T) {
	cases := map[string]auth.ServiceType{
		"claude":          auth.ServiceClaude,
		"codex":           auth.ServiceCodex,
		"copilot":         auth.ServiceCopilot,
		"github-copilot":  auth.ServiceCopilot,
		"gemini":          auth.ServiceGemini,
		"kimi":            auth.ServiceKimi,
		"qwen":            auth.ServiceQwen,
		"antigravity":     auth.ServiceAntigravity,
		"xai":             auth.ServiceXAI,
		"grok":            auth.ServiceXAI,
		"zai":             auth.ServiceZAI,
		"glm":             auth.ServiceZAI,
	}
	for in, want := range cases {
		got, ok := auth.ParseServiceType(in)
		if !ok || got != want {
			t.Errorf("ParseServiceType(%q) = %q ok=%v, want %q", in, got, ok, want)
		}
	}
}

func TestCLICommandSurface(t *testing.T) {
	src := readFile(t, filepath.Join(repoRoot(t), "cmd/vibeconde/main.go"))
	for _, use := range []string{
		`Use:   "start"`,
		`Use:   "stop"`,
		`Use:   "status"`,
		`Use:   "logs"`,
		`Use:   "accounts"`,
		`Use:   "login <service>"`,
		`Use:   "logout <service> [account]"`,
		`Use:   "provider"`,
		`Use:   "zai"`,
		`Use:   "version"`,
	} {
		mustContain(t, src, use, "vibeconde CLI")
	}
}

func TestJSONRPCRoundTripIsNewlineFramed(t *testing.T) {
	// Server writes one JSON object per line. A framing change would break CLI/tray.
	src := readFile(t, filepath.Join(repoRoot(t), "internal/ipc/server.go"))
	mustContain(t, src, "bufio.NewScanner", "IPC server scanner")
	mustContain(t, src, `net.Listen("unix"`, "Unix socket")
	mustContain(t, src, "os.Chmod(socketPath, 0600)", "socket perms")
	mustContain(t, src, "data = append(data, '\\n')", "newline framed notifications")

	client := readFile(t, filepath.Join(repoRoot(t), "internal/ipc/client.go"))
	mustContain(t, client, `net.Dial("unix"`, "Unix dial")
}
