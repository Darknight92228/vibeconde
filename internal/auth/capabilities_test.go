package auth

import (
	"os"
	"path/filepath"
	"testing"
)

const sampleHelp = `CLIProxyAPI Version: 8.0.54
Usage of cli-proxy-api-plus:
  -claude-login
    	Login to Claude
  -config string
    	Configure File Path
  -xai-login
    	Login to xAI
`

func TestParseDefinedFlags(t *testing.T) {
	flags := parseDefinedFlags(sampleHelp)
	for _, want := range []string{"claude-login", "config", "xai-login"} {
		if !flags[want] {
			t.Errorf("missing flag %q", want)
		}
	}
	for _, bad := range []string{"qwen-login", "Usage", "Login"} {
		if flags[bad] {
			t.Errorf("unexpected flag %q", bad)
		}
	}
}

func TestBackendDefinesFlag(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "fake-backend")
	script := "#!/bin/sh\ncat <<'EOF'\n" + sampleHelp + "EOF\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	if defined, probed := backendDefinesFlag(bin, "-xai-login"); !probed || !defined {
		t.Errorf("xai-login: defined=%v probed=%v, want true/true", defined, probed)
	}
	if defined, probed := backendDefinesFlag(bin, "-qwen-login"); !probed || defined {
		t.Errorf("qwen-login: defined=%v probed=%v, want false/true", defined, probed)
	}
	// Unprobeable binary falls back to legacy behaviour.
	if _, probed := backendDefinesFlag(filepath.Join(t.TempDir(), "missing"), "-x"); probed {
		t.Error("missing binary should not count as probed")
	}
}

func TestMetaDeviceFlowExtraction(t *testing.T) {
	output := `Starting Meta (Muse) authentication...

To authenticate, please visit:
https://auth.meta.com/oauth/device/?code=abc123

Then enter this code: PWMQ-GXPX

Waiting for authorization...
`
	if got, want := extractMetaVerifyURL(output), "https://auth.meta.com/oauth/device/?code=abc123"; got != want {
		t.Errorf("url = %q, want %q", got, want)
	}
	if got, want := extractXAIUserCode(output), "PWMQ-GXPX"; got != want {
		t.Errorf("code = %q, want %q", got, want)
	}
}
