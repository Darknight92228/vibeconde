package auth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExtractUserCode(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   string
	}{
		{
			name:   "code with 'enter the code:' prefix",
			output: "Please enter the code: ABCD-1234 in your browser",
			want:   "ABCD-1234",
		},
		{
			name:   "code with 'code:' prefix",
			output: "Your code: WXYZ-5678",
			want:   "WXYZ-5678",
		},
		{
			name:   "standalone code",
			output: "Visit github.com/login/device and enter EFGH-9012",
			want:   "EFGH-9012",
		},
		{
			name:   "code in multi-line output",
			output: "Opening browser...\nPlease enter the code: IJKL-3456\nWaiting for authentication...",
			want:   "IJKL-3456",
		},
		{
			name:   "no code present",
			output: "No device code here",
			want:   "",
		},
		{
			name:   "empty output",
			output: "",
			want:   "",
		},
		{
			name:   "invalid code format",
			output: "code: ABC-12345", // Wrong format
			want:   "",
		},
		{
			name:   "lowercase code not matched",
			output: "code: abcd-1234",
			want:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractUserCode(tt.output)
			if got != tt.want {
				t.Errorf("extractUserCode() = %q, want %q", got, tt.want)
			}
		})
	}
}

// Output captured from the real CLIProxyAPI 8.0.54 login commands.
const (
	oauthURL  = "https://auth.openai.com/oauth/authorize?client_id=app_x&code_challenge=AB12-CD34xyz&state=abc"
	logHeader = "CLIProxyAPI Version: 8.0.54, Commit: 78a9cc9a\n" +
		"[2026-11-04 23:04:50] [--------] [info ] [main.go:641] see https://example.com/not-this\n"
)

func TestExtractLoginURL(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   string
	}{
		{
			name:   "oauth with browser",
			output: logHeader + "Opening browser for Codex authentication\nAttempting to open URL in browser: " + oauthURL + "\nWaiting for Codex authentication callback...\n",
			want:   oauthURL,
		},
		{
			name:   "oauth without browser",
			output: logHeader + "Visit the following URL to continue authentication:\n" + oauthURL + "\n",
			want:   oauthURL,
		},
		{
			name:   "kimi device flow",
			output: logHeader + "To authenticate, please visit:\nhttps://www.kimi.com/code/authorize_device?user_code=R721-BB92\n\nUser code: R721-BB92\n",
			want:   "https://www.kimi.com/code/authorize_device?user_code=R721-BB92",
		},
		{
			name:   "xai device flow",
			output: logHeader + "To authenticate, please visit:\nhttps://accounts.x.ai/oauth2/device?user_code=ASNK-5W9M\n\nThen enter this code: ASNK-5W9M\n",
			want:   "https://accounts.x.ai/oauth2/device?user_code=ASNK-5W9M",
		},
		{
			name:   "meta device flow",
			output: logHeader + "To authenticate, please visit:\nhttps://auth.meta.com/oauth/device/?code=MGGL-RRCL\n\nThen enter this code: MGGL-RRCL\n",
			want:   "https://auth.meta.com/oauth/device/?code=MGGL-RRCL",
		},
		{
			name:   "log lines only",
			output: logHeader,
			want:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractLoginURL(tt.output); got != tt.want {
				t.Errorf("extractLoginURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoginMessageTunnelHint(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
	}{
		{
			name: "local callback",
			url:  "https://auth.openai.com/oauth/authorize?client_id=x&redirect_uri=http%3A%2F%2Flocalhost%3A1455%2Fauth%2Fcallback&state=y",
			want: "ssh -L 1455:127.0.0.1:1455 USER@SERVER",
		},
		{
			name: "device flow",
			url:  "https://accounts.x.ai/oauth2/device?user_code=ASNK-5W9M",
		},
		{
			name: "remote callback",
			url:  "https://example.com/auth?redirect_uri=https%3A%2F%2Fexample.com%3A8443%2Fcallback",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := loginMessage("Test", tt.url, "")
			if tt.want == "" && strings.Contains(msg, "ssh -L") {
				t.Errorf("unexpected tunnel hint:\n%s", msg)
			}
			if !strings.Contains(msg, tt.want) {
				t.Errorf("message missing %q:\n%s", tt.want, msg)
			}
		})
	}
}

// fakeBackend installs a backend that answers -h with the given login flag
// and otherwise runs script.
func fakeBackend(t *testing.T, flag, script string) {
	t.Helper()
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	bin := filepath.Join(dataHome, "vibeconde", "bin", "cli-proxy-api-plus")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "#!/bin/sh\nif [ \"$1\" = -h ]; then echo '  " + flag + "'; exit 0; fi\n" + script + "\n"
	if err := os.WriteFile(bin, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestStartLoginReturnsURL(t *testing.T) {
	tests := []struct {
		name    string
		service ServiceType
		script  string
		want    []string
		reject  []string
	}{
		{
			name:    "url printed after a delay",
			service: ServiceCodex,
			script:  "sleep 1; echo 'Attempting to open URL in browser: " + oauthURL + "'; exec sleep 30",
			want:    []string{"Codex authentication started", "\n" + oauthURL + "\n"},
			// The challenge looks like a device code; OAuth logins have none.
			reject: []string{"User code"},
		},
		{
			name:    "url printed on stderr",
			service: ServiceClaude,
			script:  "echo 'Visit: " + oauthURL + "' >&2; exec sleep 30",
			want:    []string{"\n" + oauthURL + "\n"},
		},
		{
			name:    "device code printed after url",
			service: ServiceKimi,
			script:  "echo 'https://www.kimi.com/code/authorize_device?user_code=R721-BB92'; sleep 0.5; echo 'User code: R721-BB92'; exec sleep 30",
			want:    []string{"\nhttps://www.kimi.com/code/authorize_device?user_code=R721-BB92\n", "User code: R721-BB92"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeBackend(t, tt.service.LoginFlag(), tt.script)
			lm := NewLoginManager()
			t.Cleanup(lm.CancelLogin)

			result, err := lm.StartLogin(LoginOptions{Service: tt.service})
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tt.want {
				if !strings.Contains(result.Message, want) {
					t.Errorf("message missing %q:\n%s", want, result.Message)
				}
			}
			for _, reject := range tt.reject {
				if strings.Contains(result.Message, reject) {
					t.Errorf("message has unexpected %q:\n%s", reject, result.Message)
				}
			}
		})
	}
}

func TestStartLoginReportsEarlyExit(t *testing.T) {
	fakeBackend(t, "-codex-login", "echo 'failed to start callback server: port in use'; exit 1")

	_, err := NewLoginManager().StartLogin(LoginOptions{Service: ServiceCodex})
	if err == nil || !strings.Contains(err.Error(), "port in use") {
		t.Fatalf("err = %v, want backend output", err)
	}
}

func TestStartLoginReplacesActiveLogin(t *testing.T) {
	fakeBackend(t, "-codex-login", "echo '"+oauthURL+"'; exec sleep 30")
	lm := NewLoginManager()
	t.Cleanup(lm.CancelLogin)

	for range 3 {
		if _, err := lm.StartLogin(LoginOptions{Service: ServiceCodex}); err != nil {
			t.Fatal(err)
		}
	}

	// The replaced logins' exit handlers must not clear the newest one.
	time.Sleep(200 * time.Millisecond)
	if !lm.IsLoginInProgress() {
		t.Error("newest login should still be in progress")
	}
}

func TestLoginManagerIsLoginInProgress(t *testing.T) {
	lm := NewLoginManager()

	if lm.IsLoginInProgress() {
		t.Error("IsLoginInProgress() should be false initially")
	}
}

func TestLoginManagerCancelLogin(t *testing.T) {
	lm := NewLoginManager()

	// CancelLogin should be safe to call even when no login is in progress
	lm.CancelLogin()

	if lm.IsLoginInProgress() {
		t.Error("IsLoginInProgress() should be false after CancelLogin")
	}
}
