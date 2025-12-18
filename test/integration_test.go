package integration_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rvbiljouw/vibeconduit/internal/config"
	"github.com/rvbiljouw/vibeconduit/internal/proxy"
)

// TestEndToEndProxyFlow tests the complete flow:
// Client -> ThinkingProxy -> Backend -> Response
//
// This verifies that:
// 1. The proxy starts and accepts connections
// 2. Requests are correctly forwarded to the backend
// 3. Thinking suffix transformation works end-to-end
// 4. The anthropic-beta header is added when thinking is enabled
// 5. Response is correctly returned to the client
func TestEndToEndProxyFlow(t *testing.T) {
	// Create a mock backend that captures and echoes request details
	var capturedBody []byte

	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedBody, _ = io.ReadAll(r.Body)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		// Echo back relevant info for verification
		response := map[string]interface{}{
			"received_model":       "", // will be parsed from body
			"has_thinking":         false,
			"anthropic_beta":       r.Header.Get("Anthropic-Beta"),
			"content_type":         r.Header.Get("Content-Type"),
		}

		// Parse the received body to extract model
		var reqBody map[string]interface{}
		if err := json.Unmarshal(capturedBody, &reqBody); err == nil {
			if model, ok := reqBody["model"].(string); ok {
				response["received_model"] = model
			}
			if _, ok := reqBody["thinking"]; ok {
				response["has_thinking"] = true
			}
		}

		json.NewEncoder(w).Encode(response)
	}))
	defer backend.Close()

	// Extract backend port
	backendPort := extractPort(backend.URL)

	// Create and start the ThinkingProxy
	cfg := config.Default()
	proxyCfg := proxy.ProxyConfig{
		Config: proxy.Config{
			HardTokenCap:    cfg.Thinking.HardTokenCap,
			MinimumHeadroom: cfg.Thinking.MinimumHeadroom,
			HeadroomRatio:   cfg.Thinking.HeadroomRatio,
		},
		BindAddress:    "127.0.0.1",
		BackendHost:    "127.0.0.1",
		MaxBodySize:    cfg.Limits.MaxBodySize,
		ReadTimeout:    cfg.Limits.ReadTimeout,
		WriteTimeout:   cfg.Limits.WriteTimeout,
		BackendTimeout: cfg.Limits.BackendTimeout,
	}

	thinkingProxy := proxy.NewThinkingProxy(0, backendPort, proxyCfg)
	if err := thinkingProxy.Start(); err != nil {
		t.Fatalf("Failed to start proxy: %v", err)
	}
	defer thinkingProxy.Stop()

	// Wait for proxy to be ready
	time.Sleep(50 * time.Millisecond)

	proxyURL := "http://127.0.0.1:" + thinkingProxy.PortString()
	client := &http.Client{Timeout: 5 * time.Second}

	t.Run("regular claude request passes through unchanged", func(t *testing.T) {
		body := `{"model":"claude-sonnet-4-5-20250929","max_tokens":1000,"messages":[{"role":"user","content":"Hello"}]}`

		resp, err := client.Post(proxyURL+"/v1/messages", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Status = %d, want 200", resp.StatusCode)
		}

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)

		// Model should be unchanged
		if result["received_model"] != "claude-sonnet-4-5-20250929" {
			t.Errorf("received_model = %v, want claude-sonnet-4-5-20250929", result["received_model"])
		}

		// No thinking parameter should be added
		if result["has_thinking"] == true {
			t.Error("thinking parameter should not be present")
		}

		// No anthropic-beta header for non-thinking request
		if beta := result["anthropic_beta"].(string); strings.Contains(beta, "interleaved-thinking") {
			t.Error("should not have interleaved-thinking beta header")
		}
	})

	t.Run("thinking suffix triggers transformation", func(t *testing.T) {
		body := `{"model":"claude-sonnet-4-5-20250929-thinking-8000","max_tokens":1000,"messages":[{"role":"user","content":"Hello"}]}`

		resp, err := client.Post(proxyURL+"/v1/messages", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Status = %d, want 200", resp.StatusCode)
		}

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)

		// Model should have suffix stripped
		if result["received_model"] != "claude-sonnet-4-5-20250929" {
			t.Errorf("received_model = %v, want claude-sonnet-4-5-20250929", result["received_model"])
		}

		// Thinking parameter should be added
		if result["has_thinking"] != true {
			t.Error("thinking parameter should be present")
		}

		// anthropic-beta header should include interleaved-thinking
		beta, ok := result["anthropic_beta"].(string)
		if !ok || !strings.Contains(beta, "interleaved-thinking") {
			t.Errorf("anthropic_beta = %v, should contain interleaved-thinking", result["anthropic_beta"])
		}
	})

	t.Run("non-POST requests pass through", func(t *testing.T) {
		resp, err := client.Get(proxyURL + "/health")
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		// Should reach backend (which returns 200 for any path)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Status = %d, want 200", resp.StatusCode)
		}
	})

	t.Run("non-claude models pass through unchanged", func(t *testing.T) {
		body := `{"model":"gpt-4","max_tokens":1000,"messages":[{"role":"user","content":"Hello"}]}`

		resp, err := client.Post(proxyURL+"/v1/messages", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		defer resp.Body.Close()

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)

		if result["received_model"] != "gpt-4" {
			t.Errorf("received_model = %v, want gpt-4", result["received_model"])
		}

		if result["has_thinking"] == true {
			t.Error("thinking parameter should not be present for non-claude model")
		}
	})
}

// TestProxyBackendUnavailable tests behavior when backend is not reachable
func TestProxyBackendUnavailable(t *testing.T) {
	proxyCfg := proxy.ProxyConfig{
		Config:         proxy.DefaultConfig(),
		BindAddress:    "127.0.0.1",
		BackendHost:    "127.0.0.1",
		BackendTimeout: 100 * time.Millisecond, // Short timeout for test
	}

	// Point to a port where nothing is listening
	thinkingProxy := proxy.NewThinkingProxy(0, 59999, proxyCfg)
	if err := thinkingProxy.Start(); err != nil {
		t.Fatalf("Failed to start proxy: %v", err)
	}
	defer thinkingProxy.Stop()

	time.Sleep(50 * time.Millisecond)

	proxyURL := "http://127.0.0.1:" + thinkingProxy.PortString()
	client := &http.Client{Timeout: 5 * time.Second}

	resp, err := client.Post(proxyURL+"/v1/messages", "application/json", strings.NewReader(`{"model":"claude-sonnet-4-5-20250929"}`))
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	// Should return 502 Bad Gateway when backend is unavailable
	if resp.StatusCode != http.StatusBadGateway {
		t.Errorf("Status = %d, want 502", resp.StatusCode)
	}
}

// TestProxyStartupShutdown tests clean startup and shutdown
func TestProxyStartupShutdown(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	backendPort := extractPort(backend.URL)

	proxyCfg := proxy.ProxyConfig{
		Config:      proxy.DefaultConfig(),
		BindAddress: "127.0.0.1",
		BackendHost: "127.0.0.1",
	}

	thinkingProxy := proxy.NewThinkingProxy(0, backendPort, proxyCfg)

	// Start
	if err := thinkingProxy.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if !thinkingProxy.IsRunning() {
		t.Error("Proxy should be running after Start")
	}

	// Make a request to verify it's working
	proxyURL := "http://127.0.0.1:" + thinkingProxy.PortString()
	resp, err := http.Get(proxyURL + "/test")
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Status = %d, want 200", resp.StatusCode)
	}

	// Stop
	thinkingProxy.Stop()

	if thinkingProxy.IsRunning() {
		t.Error("Proxy should not be running after Stop")
	}

	// Requests should fail after stop
	_, err = http.Get(proxyURL + "/test")
	if err == nil {
		t.Error("Request should fail after proxy stopped")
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
