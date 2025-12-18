package proxy

import (
	"net"
	"testing"
	"time"
)

func TestParseUpstreamURL(t *testing.T) {
	tests := []struct {
		name      string
		rawURL    string
		wantHost  string
		wantPort  string
		wantTLS   bool
		wantError bool
	}{
		{
			name:     "empty URL defaults to ampcode.com",
			rawURL:   "",
			wantHost: "ampcode.com",
			wantPort: "443",
			wantTLS:  true,
		},
		{
			name:     "https URL with default port",
			rawURL:   "https://example.com",
			wantHost: "example.com",
			wantPort: "443",
			wantTLS:  true,
		},
		{
			name:     "https URL with custom port",
			rawURL:   "https://example.com:8443",
			wantHost: "example.com",
			wantPort: "8443",
			wantTLS:  true,
		},
		{
			name:     "http URL with default port",
			rawURL:   "http://localhost",
			wantHost: "localhost",
			wantPort: "80",
			wantTLS:  false,
		},
		{
			name:     "http URL with custom port",
			rawURL:   "http://localhost:9000",
			wantHost: "localhost",
			wantPort: "9000",
			wantTLS:  false,
		},
		{
			name:      "invalid URL",
			rawURL:    "://invalid",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host, port, useTLS, err := parseUpstreamURL(tt.rawURL)
			if tt.wantError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if host != tt.wantHost {
				t.Errorf("host = %q, want %q", host, tt.wantHost)
			}
			if port != tt.wantPort {
				t.Errorf("port = %q, want %q", port, tt.wantPort)
			}
			if useTLS != tt.wantTLS {
				t.Errorf("useTLS = %v, want %v", useTLS, tt.wantTLS)
			}
		})
	}
}

func TestIsLocalhostConnection(t *testing.T) {
	tests := []struct {
		name string
		addr string
		want bool
	}{
		{"IPv4 loopback", "127.0.0.1:12345", true},
		{"IPv6 loopback", "[::1]:12345", true},
		{"remote IPv4", "192.168.1.1:12345", false},
		{"remote IPv6", "[2001:db8::1]:12345", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockConn{remoteAddr: tt.addr}
			got := isLocalhostConnection(conn)
			if got != tt.want {
				t.Errorf("isLocalhostConnection() = %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("nil connection", func(t *testing.T) {
		if isLocalhostConnection(nil) {
			t.Error("expected false for nil connection")
		}
	})

	t.Run("nil remote addr", func(t *testing.T) {
		conn := &mockConn{remoteAddr: ""}
		if isLocalhostConnection(conn) {
			t.Error("expected false for nil remote addr")
		}
	})
}

func TestIsTimeoutError(t *testing.T) {
	t.Run("nil error", func(t *testing.T) {
		if isTimeoutError(nil) {
			t.Error("expected false for nil error")
		}
	})

	t.Run("timeout error", func(t *testing.T) {
		err := &mockNetError{timeout: true}
		if !isTimeoutError(err) {
			t.Error("expected true for timeout error")
		}
	})

	t.Run("non-timeout error", func(t *testing.T) {
		err := &mockNetError{timeout: false}
		if isTimeoutError(err) {
			t.Error("expected false for non-timeout error")
		}
	})
}

func TestNewThinkingProxy(t *testing.T) {
	cfg := ProxyConfig{
		Config: Config{
			HardTokenCap:    32000,
			MinimumHeadroom: 1024,
		},
	}

	proxy := NewThinkingProxy(8317, 8318, cfg)

	if proxy.proxyPort != 8317 {
		t.Errorf("proxyPort = %d, want 8317", proxy.proxyPort)
	}
	if proxy.backendPort != 8318 {
		t.Errorf("backendPort = %d, want 8318", proxy.backendPort)
	}
	if proxy.cfg.BindAddress != "127.0.0.1" {
		t.Errorf("BindAddress = %q, want 127.0.0.1", proxy.cfg.BindAddress)
	}
	if proxy.cfg.BackendHost != "127.0.0.1" {
		t.Errorf("BackendHost = %q, want 127.0.0.1", proxy.cfg.BackendHost)
	}
	if proxy.cfg.MaxBodySize != 100*1024*1024 {
		t.Errorf("MaxBodySize = %d, want %d", proxy.cfg.MaxBodySize, 100*1024*1024)
	}
}

func TestThinkingProxyStartStop(t *testing.T) {
	cfg := ProxyConfig{
		BindAddress: "127.0.0.1",
	}
	proxy := NewThinkingProxy(0, 8318, cfg) // port 0 for random available port

	if proxy.IsRunning() {
		t.Error("proxy should not be running before Start")
	}

	if err := proxy.Start(); err != nil {
		t.Fatalf("Start() error: %v", err)
	}

	if !proxy.IsRunning() {
		t.Error("proxy should be running after Start")
	}

	// Second start should fail
	if err := proxy.Start(); err == nil {
		t.Error("second Start() should return error")
	}

	proxy.Stop()

	if proxy.IsRunning() {
		t.Error("proxy should not be running after Stop")
	}

	// Stop again should be safe
	proxy.Stop()
}

func TestGetProxyPort(t *testing.T) {
	cfg := ProxyConfig{}
	proxy := NewThinkingProxy(9999, 8318, cfg)

	if proxy.GetProxyPort() != 9999 {
		t.Errorf("GetProxyPort() = %d, want 9999", proxy.GetProxyPort())
	}
	if proxy.PortString() != "9999" {
		t.Errorf("PortString() = %q, want 9999", proxy.PortString())
	}
}

// Mock types for testing

type mockConn struct {
	remoteAddr string
}

func (m *mockConn) Read(b []byte) (n int, err error)   { return 0, nil }
func (m *mockConn) Write(b []byte) (n int, err error)  { return len(b), nil }
func (m *mockConn) Close() error                       { return nil }
func (m *mockConn) LocalAddr() net.Addr                { return nil }
func (m *mockConn) SetDeadline(t time.Time) error      { return nil }
func (m *mockConn) SetReadDeadline(t time.Time) error  { return nil }
func (m *mockConn) SetWriteDeadline(t time.Time) error { return nil }

func (m *mockConn) RemoteAddr() net.Addr {
	if m.remoteAddr == "" {
		return nil
	}
	addr, _ := net.ResolveTCPAddr("tcp", m.remoteAddr)
	return addr
}

type mockNetError struct {
	timeout bool
}

func (m *mockNetError) Error() string   { return "mock error" }
func (m *mockNetError) Timeout() bool   { return m.timeout }
func (m *mockNetError) Temporary() bool { return false }
