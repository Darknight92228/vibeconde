package proxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProxyIntegration(t *testing.T) {
	// Create a mock backend server
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Echo back some request info
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		// Check if anthropic-beta header was added
		beta := r.Header.Get("anthropic-beta")
		if beta != "" {
			w.Write([]byte(`{"beta":"` + beta + `"}`))
		} else {
			w.Write([]byte(`{"status":"ok"}`))
		}
	}))
	defer backend.Close()

	// Extract backend port from URL
	backendPort := extractPort(backend.URL)

	// Create proxy pointing to our mock backend
	cfg := ProxyConfig{
		Config: Config{
			HardTokenCap:    32000,
			MinimumHeadroom: 1024,
		},
		BindAddress: "127.0.0.1",
		BackendHost: "127.0.0.1",
	}
	proxy := NewThinkingProxy(0, backendPort, cfg) // port 0 = random available

	if err := proxy.Start(); err != nil {
		t.Fatalf("proxy.Start() error: %v", err)
	}
	defer proxy.Stop()

	// Get actual proxy port
	proxyURL := "http://127.0.0.1:" + proxy.PortString()

	t.Run("simple GET request", func(t *testing.T) {
		resp, err := http.Get(proxyURL + "/test")
		if err != nil {
			t.Fatalf("GET error: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("status = %d, want 200", resp.StatusCode)
		}
	})

	t.Run("POST without thinking suffix", func(t *testing.T) {
		body := `{"model": "claude-sonnet-4-5-20250929", "max_tokens": 1000}`
		resp, err := http.Post(proxyURL+"/v1/messages", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("POST error: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("status = %d, want 200", resp.StatusCode)
		}

		respBody, _ := io.ReadAll(resp.Body)
		// Should not have beta header since no thinking suffix
		if strings.Contains(string(respBody), "interleaved-thinking") {
			t.Error("should not have thinking beta header for non-thinking model")
		}
	})

	t.Run("POST with thinking suffix adds beta header", func(t *testing.T) {
		body := `{"model": "claude-sonnet-4-5-20250929-thinking-5000", "max_tokens": 1000}`
		resp, err := http.Post(proxyURL+"/v1/messages", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("POST error: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("status = %d, want 200", resp.StatusCode)
		}

		respBody, _ := io.ReadAll(resp.Body)
		// Backend echoes back the beta header if present
		if !strings.Contains(string(respBody), "interleaved-thinking") {
			t.Error("should have thinking beta header for thinking model")
		}
	})
}

func TestProxyBodySizeLimit(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	backendPort := extractPort(backend.URL)

	cfg := ProxyConfig{
		Config:      DefaultConfig(),
		BindAddress: "127.0.0.1",
		BackendHost: "127.0.0.1",
		MaxBodySize: 100, // Very small limit for testing
	}
	proxy := NewThinkingProxy(0, backendPort, cfg)

	if err := proxy.Start(); err != nil {
		t.Fatalf("proxy.Start() error: %v", err)
	}
	defer proxy.Stop()

	proxyURL := "http://127.0.0.1:" + proxy.PortString()

	// Send body larger than limit
	largeBody := strings.Repeat("x", 200)
	resp, err := http.Post(proxyURL+"/test", "text/plain", strings.NewReader(largeBody))
	if err != nil {
		t.Fatalf("POST error: %v", err)
	}
	defer resp.Body.Close()

	// Should get 413 Request Entity Too Large
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413", resp.StatusCode)
	}
}

func extractPort(url string) int {
	// URL format: http://127.0.0.1:12345
	parts := strings.Split(url, ":")
	if len(parts) < 3 {
		return 0
	}
	var port int
	for _, c := range parts[2] {
		if c >= '0' && c <= '9' {
			port = port*10 + int(c-'0')
		} else {
			break
		}
	}
	return port
}
