package proxy

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	interleavedThinkingBeta = "interleaved-thinking-2025-05-14"
)

// ProxyConfig holds all proxy configuration including limits.
type ProxyConfig struct {
	Config
	BindAddress            string
	BackendHost            string
	AmpEnabled             bool
	AmpUpstreamURL         string
	AmpRestrictToLocalhost bool
	MaxBodySize            int64
	ReadTimeout            time.Duration
	WriteTimeout           time.Duration
	BackendTimeout         time.Duration
	VercelEnabled          bool
	VercelAPIKey           string
}

// ThinkingProxy is an HTTP proxy that intercepts requests to add extended thinking
// parameters for Claude models based on model name suffixes.
type ThinkingProxy struct {
	mu          sync.RWMutex
	listener    net.Listener
	proxyPort   int
	backendPort int
	cfg         ProxyConfig
	running     bool
}

// NewThinkingProxy creates a new thinking proxy.
func NewThinkingProxy(proxyPort, backendPort int, cfg ProxyConfig) *ThinkingProxy {
	// Set defaults if not specified
	if cfg.BindAddress == "" {
		cfg.BindAddress = "127.0.0.1"
	}
	if cfg.BackendHost == "" {
		cfg.BackendHost = "127.0.0.1"
	}
	if cfg.MaxBodySize == 0 {
		cfg.MaxBodySize = 100 * 1024 * 1024 // 100MB
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = 30 * time.Second
	}
	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = 5 * time.Minute
	}
	if cfg.BackendTimeout == 0 {
		cfg.BackendTimeout = 10 * time.Second
	}

	return &ThinkingProxy{
		proxyPort:   proxyPort,
		backendPort: backendPort,
		cfg:         cfg,
	}
}

// Start begins listening for connections.
func (p *ThinkingProxy) Start() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.running {
		return fmt.Errorf("proxy already running")
	}

	addr := fmt.Sprintf("%s:%d", p.cfg.BindAddress, p.proxyPort)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	p.listener = listener
	p.running = true

	// Update proxyPort with actual assigned port (important when port 0 is used)
	if tcpAddr, ok := listener.Addr().(*net.TCPAddr); ok {
		p.proxyPort = tcpAddr.Port
	}

	log.Printf("[ThinkingProxy] Listening on %s", listener.Addr().String())

	go p.acceptLoop()

	return nil
}

// Stop stops the proxy.
func (p *ThinkingProxy) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.running {
		return
	}

	p.running = false
	if p.listener != nil {
		p.listener.Close()
		// Don't set p.listener = nil here - acceptLoop may still reference it
	}

	log.Printf("[ThinkingProxy] Stopped")
}

// IsRunning returns whether the proxy is running.
func (p *ThinkingProxy) IsRunning() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.running
}

func (p *ThinkingProxy) acceptLoop() {
	for {
		conn, err := p.listener.Accept()
		if err != nil {
			p.mu.RLock()
			running := p.running
			p.mu.RUnlock()

			if !running {
				return
			}
			log.Printf("[ThinkingProxy] Accept error: %v", err)
			continue
		}

		go p.handleConnection(conn)
	}
}

func (p *ThinkingProxy) handleConnection(conn net.Conn) {
	defer conn.Close()

	// Set read deadline for initial request
	conn.SetReadDeadline(time.Now().Add(p.cfg.ReadTimeout))

	// Read the full request
	req, err := http.ReadRequest(bufio.NewReader(conn))
	if err != nil {
		if err != io.EOF && !isTimeoutError(err) {
			log.Printf("[ThinkingProxy] Failed to read request: %v", err)
		}
		return
	}

	// Read body with size limit
	var bodyBytes []byte
	if req.Body != nil {
		limitedReader := io.LimitReader(req.Body, p.cfg.MaxBodySize+1)
		bodyBytes, err = io.ReadAll(limitedReader)
		req.Body.Close()
		if err != nil {
			log.Printf("[ThinkingProxy] Failed to read body: %v", err)
			p.sendError(conn, http.StatusBadRequest, "Failed to read body")
			return
		}
		if int64(len(bodyBytes)) > p.cfg.MaxBodySize {
			log.Printf("[ThinkingProxy] Request body too large: %d bytes", len(bodyBytes))
			p.sendError(conn, http.StatusRequestEntityTooLarge, "Request body too large")
			return
		}
	}

	// Clear read deadline for response phase
	conn.SetReadDeadline(time.Time{})
	conn.SetWriteDeadline(time.Now().Add(p.cfg.WriteTimeout))

	// Rewrite Amp CLI paths
	path := req.URL.Path
	if rewritten, changed := RewriteAmpPath(path); changed {
		log.Printf("[ThinkingProxy] Rewriting path: %s -> %s", path, rewritten)
		path = rewritten
		req.URL.Path = rewritten
	}

	// Check if this is an Amp management API request
	if IsAmpManagementPath(path) {
		if !p.cfg.AmpEnabled {
			log.Printf("[ThinkingProxy] Amp forwarding disabled, rejecting request to: %s", path)
			p.sendError(conn, http.StatusForbidden, "Amp forwarding is disabled")
			return
		}
		// Enforce localhost-only restriction if configured
		if p.cfg.AmpRestrictToLocalhost && !isLocalhostConnection(conn) {
			log.Printf("[ThinkingProxy] Amp request from non-localhost client rejected: %s", conn.RemoteAddr())
			p.sendError(conn, http.StatusForbidden, "Amp management API is restricted to localhost")
			return
		}
		ampPath := GetAmpPathWithoutPrefix(path)
		log.Printf("[ThinkingProxy] Amp management request, forwarding: %s", ampPath)
		p.forwardToAmp(conn, req, ampPath, bodyBytes)
		return
	}

	// Transform body for POST requests
	var thinkingEnabled bool
	var matchedCopilotAlias bool
	if req.Method == "POST" && len(bodyBytes) > 0 {
		if rewritten, matched := RewriteModelAlias(bodyBytes); matched {
			bodyBytes = rewritten
			matchedCopilotAlias = true
			log.Printf("[ThinkingProxy] Rewrote Copilot model alias")
		}

		result := TransformRequestBody(bodyBytes, p.cfg.Config)
		bodyBytes = result.Body
		thinkingEnabled = result.ThinkingEnabled
		if result.Modified {
			log.Printf("[ThinkingProxy] Transformed request body, thinking enabled: %v", thinkingEnabled)
		}

		if stripped, ok := StripCacheControl(bodyBytes); ok {
			bodyBytes = stripped
			log.Printf("[ThinkingProxy] Stripped cache_control fields from request body")
		}
	}

	// Route Claude requests through Vercel AI Gateway when configured
	if p.cfg.VercelEnabled && strings.TrimSpace(p.cfg.VercelAPIKey) != "" &&
		req.Method == "POST" && isClaudeModelRequest(bodyBytes) && !matchedCopilotAlias {
		log.Printf("[ThinkingProxy] Routing Claude request via Vercel AI Gateway")
		p.forwardToVercel(conn, req, bodyBytes, thinkingEnabled)
		return
	}

	// Forward to backend
	p.forwardToBackend(conn, req, bodyBytes, thinkingEnabled)
}

func (p *ThinkingProxy) forwardToBackend(clientConn net.Conn, req *http.Request, body []byte, thinkingEnabled bool) {
	// Connect to backend with timeout
	backendAddr := net.JoinHostPort(p.cfg.BackendHost, strconv.Itoa(p.backendPort))
	dialer := net.Dialer{Timeout: p.cfg.BackendTimeout}
	backendConn, err := dialer.Dial("tcp", backendAddr)
	if err != nil {
		log.Printf("[ThinkingProxy] Failed to connect to backend: %v", err)
		p.sendError(clientConn, http.StatusBadGateway, "Bad Gateway")
		return
	}
	defer backendConn.Close()

	// Set backend timeouts
	backendConn.SetWriteDeadline(time.Now().Add(p.cfg.BackendTimeout))

	// Build request
	var reqBuf bytes.Buffer
	fmt.Fprintf(&reqBuf, "%s %s %s\r\n", req.Method, req.URL.RequestURI(), req.Proto)

	// Write headers, excluding some that we override
	excludeHeaders := map[string]bool{
		"content-length":    true,
		"host":              true,
		"transfer-encoding": true,
	}

	var existingBetaHeader string
	for name, values := range req.Header {
		lowerName := strings.ToLower(name)
		if excludeHeaders[lowerName] {
			continue
		}
		if lowerName == "anthropic-beta" {
			existingBetaHeader = strings.Join(values, ",")
			continue
		}
		for _, value := range values {
			fmt.Fprintf(&reqBuf, "%s: %s\r\n", name, value)
		}
	}

	// Add/merge anthropic-beta header when thinking is enabled
	if thinkingEnabled {
		betaValue := interleavedThinkingBeta
		if existingBetaHeader != "" {
			if !strings.Contains(existingBetaHeader, interleavedThinkingBeta) {
				betaValue = existingBetaHeader + "," + interleavedThinkingBeta
			} else {
				betaValue = existingBetaHeader
			}
		}
		fmt.Fprintf(&reqBuf, "anthropic-beta: %s\r\n", betaValue)
		log.Printf("[ThinkingProxy] Added interleaved thinking beta header")
	} else if existingBetaHeader != "" {
		fmt.Fprintf(&reqBuf, "anthropic-beta: %s\r\n", existingBetaHeader)
	}

	// Override host and connection headers
	fmt.Fprintf(&reqBuf, "Host: %s:%d\r\n", p.cfg.BackendHost, p.backendPort)
	fmt.Fprintf(&reqBuf, "Connection: close\r\n")
	fmt.Fprintf(&reqBuf, "Content-Length: %d\r\n", len(body))
	fmt.Fprintf(&reqBuf, "\r\n")

	// Send headers
	if _, err := backendConn.Write(reqBuf.Bytes()); err != nil {
		log.Printf("[ThinkingProxy] Failed to send headers to backend: %v", err)
		return
	}

	// Send body
	if len(body) > 0 {
		if _, err := backendConn.Write(body); err != nil {
			log.Printf("[ThinkingProxy] Failed to send body to backend: %v", err)
			return
		}
	}

	// Clear write deadline for streaming response - important for long-running streams
	backendConn.SetWriteDeadline(time.Time{})
	clientConn.SetWriteDeadline(time.Time{}) // Clear client deadline too for streaming

	// Set read deadline on backend - this will be refreshed during copy
	backendConn.SetReadDeadline(time.Now().Add(p.cfg.WriteTimeout))

	// Stream response back to client with deadline refresh
	if err := copyWithDeadlineRefresh(clientConn, backendConn, p.cfg.WriteTimeout); err != nil {
		if err != io.EOF && !isTimeoutError(err) {
			log.Printf("[ThinkingProxy] Error streaming response: %v", err)
		}
	}
}

// sensitiveHeaders are headers that should not be forwarded to external services
var sensitiveHeaders = map[string]bool{
	"authorization":       true,
	"x-api-key":           true,
	"anthropic-api-key":   true,
	"openai-api-key":      true,
	"cookie":              true,
	"x-forwarded-for":     true,
	"x-real-ip":           true,
}

func (p *ThinkingProxy) forwardToAmp(clientConn net.Conn, req *http.Request, path string, body []byte) {
	// Parse upstream URL from config
	host, port, useTLS, err := parseUpstreamURL(p.cfg.AmpUpstreamURL)
	if err != nil {
		log.Printf("[ThinkingProxy] Invalid Amp upstream URL: %v", err)
		p.sendError(clientConn, http.StatusInternalServerError, "Invalid Amp upstream configuration")
		return
	}

	upstreamAddr := net.JoinHostPort(host, port)
	dialer := net.Dialer{Timeout: p.cfg.BackendTimeout}

	var conn net.Conn
	if useTLS {
		rawConn, err := dialer.Dial("tcp", upstreamAddr)
		if err != nil {
			log.Printf("[ThinkingProxy] Failed to connect to %s: %v", upstreamAddr, err)
			p.sendError(clientConn, http.StatusBadGateway, fmt.Sprintf("Bad Gateway - Could not connect to %s", host))
			return
		}
		tlsConfig := &tls.Config{
			ServerName: host,
		}
		conn = tls.Client(rawConn, tlsConfig)
	} else {
		var err error
		conn, err = dialer.Dial("tcp", upstreamAddr)
		if err != nil {
			log.Printf("[ThinkingProxy] Failed to connect to %s: %v", upstreamAddr, err)
			p.sendError(clientConn, http.StatusBadGateway, fmt.Sprintf("Bad Gateway - Could not connect to %s", host))
			return
		}
	}
	defer conn.Close()

	// Set timeouts
	conn.SetWriteDeadline(time.Now().Add(p.cfg.BackendTimeout))

	// Build request
	var reqBuf bytes.Buffer
	fmt.Fprintf(&reqBuf, "%s %s %s\r\n", req.Method, path, req.Proto)

	// Write headers, excluding sensitive and override headers
	excludeHeaders := map[string]bool{
		"content-length":    true,
		"host":              true,
		"connection":        true,
		"transfer-encoding": true,
	}

	for name, values := range req.Header {
		lowerName := strings.ToLower(name)
		if excludeHeaders[lowerName] || sensitiveHeaders[lowerName] {
			if sensitiveHeaders[lowerName] {
				log.Printf("[ThinkingProxy] Scrubbing sensitive header: %s", name)
			}
			continue
		}
		for _, value := range values {
			fmt.Fprintf(&reqBuf, "%s: %s\r\n", name, value)
		}
	}

	fmt.Fprintf(&reqBuf, "Host: %s\r\n", host)
	fmt.Fprintf(&reqBuf, "Connection: close\r\n")
	fmt.Fprintf(&reqBuf, "Content-Length: %d\r\n", len(body))
	fmt.Fprintf(&reqBuf, "\r\n")

	// Send request
	if _, err := conn.Write(reqBuf.Bytes()); err != nil {
		log.Printf("[ThinkingProxy] Failed to send to %s: %v", host, err)
		return
	}
	if len(body) > 0 {
		if _, err := conn.Write(body); err != nil {
			log.Printf("[ThinkingProxy] Failed to send body to %s: %v", host, err)
			return
		}
	}

	// Clear write deadline, set read deadline
	conn.SetWriteDeadline(time.Time{})
	conn.SetReadDeadline(time.Now().Add(p.cfg.WriteTimeout))

	// Read and forward response, rewriting Location headers
	reader := bufio.NewReader(conn)
	resp, err := http.ReadResponse(reader, req)
	if err != nil {
		log.Printf("[ThinkingProxy] Failed to read response from %s: %v", host, err)
		return
	}
	defer resp.Body.Close()

	// Build response - safely extract status text
	statusText := http.StatusText(resp.StatusCode)
	if statusText == "" {
		statusText = "Unknown"
	}

	var respBuf bytes.Buffer
	fmt.Fprintf(&respBuf, "%s %d %s\r\n", resp.Proto, resp.StatusCode, statusText)

	for name, values := range resp.Header {
		for _, value := range values {
			// Rewrite Location headers to add /api/ prefix
			if strings.EqualFold(name, "Location") && strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "/api/") {
				value = "/api" + value
			}
			fmt.Fprintf(&respBuf, "%s: %s\r\n", name, value)
		}
	}
	fmt.Fprintf(&respBuf, "\r\n")

	// Send headers
	if _, err := clientConn.Write(respBuf.Bytes()); err != nil {
		log.Printf("[ThinkingProxy] Failed to send response headers: %v", err)
		return
	}

	// Clear client write deadline for streaming - prevents timeout on long responses
	clientConn.SetWriteDeadline(time.Time{})

	// Stream body with deadline refresh on reads from upstream
	if err := copyWithDeadlineRefresh(clientConn, resp.Body, p.cfg.WriteTimeout); err != nil {
		if err != io.EOF && !isTimeoutError(err) {
			log.Printf("[ThinkingProxy] Error streaming Amp response: %v", err)
		}
	}
}

func (p *ThinkingProxy) sendError(conn net.Conn, statusCode int, message string) {
	statusText := http.StatusText(statusCode)
	if statusText == "" {
		statusText = "Error"
	}

	bodyLen := len(message)
	response := fmt.Sprintf(
		"HTTP/1.1 %d %s\r\n"+
			"Content-Type: text/plain\r\n"+
			"Content-Length: %d\r\n"+
			"Connection: close\r\n"+
			"\r\n%s",
		statusCode, statusText, bodyLen, message,
	)

	conn.Write([]byte(response))
}

// GetProxyPort returns the port the proxy listens on.
func (p *ThinkingProxy) GetProxyPort() int {
	return p.proxyPort
}

// PortString returns the proxy port as a string for use in URLs.
func (p *ThinkingProxy) PortString() string {
	return strconv.Itoa(p.proxyPort)
}

// isTimeoutError checks if an error is a timeout error
func isTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	netErr, ok := err.(net.Error)
	return ok && netErr.Timeout()
}

// isLocalhostConnection checks if the connection originated from localhost
func isLocalhostConnection(conn net.Conn) bool {
	if conn == nil {
		return false
	}
	remoteAddr := conn.RemoteAddr()
	if remoteAddr == nil {
		return false
	}

	host, _, err := net.SplitHostPort(remoteAddr.String())
	if err != nil {
		// Try without port (unlikely for TCP)
		host = remoteAddr.String()
	}

	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}

	return ip.IsLoopback()
}

// parseUpstreamURL parses an upstream URL and returns host, port, and whether to use TLS
func parseUpstreamURL(rawURL string) (host string, port string, useTLS bool, err error) {
	if rawURL == "" {
		return "ampcode.com", "443", true, nil
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", "", false, fmt.Errorf("invalid upstream URL: %w", err)
	}

	useTLS = u.Scheme == "https"
	host = u.Hostname()
	port = u.Port()

	if port == "" {
		if useTLS {
			port = "443"
		} else {
			port = "80"
		}
	}

	return host, port, useTLS, nil
}

// deadlineConn wraps a net.Conn and allows setting deadlines
type deadlineConn interface {
	SetReadDeadline(t time.Time) error
	SetWriteDeadline(t time.Time) error
}

// copyWithDeadlineRefresh copies from src to dst while refreshing deadlines
// This prevents long-running streaming connections from being cut off by stale deadlines
func copyWithDeadlineRefresh(dst io.Writer, src io.Reader, timeout time.Duration) error {
	buf := make([]byte, 32*1024) // 32KB buffer

	srcConn, srcHasDeadline := src.(deadlineConn)
	dstConn, dstHasDeadline := dst.(deadlineConn)

	for {
		// Refresh read deadline before each read
		if srcHasDeadline {
			srcConn.SetReadDeadline(time.Now().Add(timeout))
		}

		n, readErr := src.Read(buf)
		if n > 0 {
			// Refresh write deadline before each write
			if dstHasDeadline {
				dstConn.SetWriteDeadline(time.Now().Add(timeout))
			}

			_, writeErr := dst.Write(buf[:n])
			if writeErr != nil {
				return writeErr
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				return nil
			}
			return readErr
		}
	}
}

func isClaudeModelRequest(body []byte) bool {
	var req map[string]interface{}
	if err := json.Unmarshal(body, &req); err != nil {
		return false
	}
	model, _ := req["model"].(string)
	return strings.HasPrefix(model, "claude-") || strings.HasPrefix(model, "gemini-claude-")
}

func (p *ThinkingProxy) forwardToVercel(clientConn net.Conn, req *http.Request, body []byte, thinkingEnabled bool) {
	const vercelHost = "ai-gateway.vercel.sh"

	dialer := &net.Dialer{Timeout: p.cfg.BackendTimeout}
	rawConn, err := tls.DialWithDialer(dialer, "tcp", net.JoinHostPort(vercelHost, "443"), &tls.Config{
		ServerName: vercelHost,
		MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		log.Printf("[ThinkingProxy] Vercel connection failed: %v", err)
		p.sendError(clientConn, http.StatusBadGateway, "Bad Gateway - Could not connect to Vercel AI Gateway")
		return
	}
	defer rawConn.Close()

	var reqBuf bytes.Buffer
	fmt.Fprintf(&reqBuf, "%s /v1/messages %s\r\n", req.Method, req.Proto)

	excludeHeaders := map[string]bool{
		"content-length":    true,
		"host":              true,
		"transfer-encoding": true,
		"authorization":     true,
		"x-api-key":         true,
		"anthropic-api-key": true,
	}

	var existingBetaHeader string
	for name, values := range req.Header {
		lowerName := strings.ToLower(name)
		if excludeHeaders[lowerName] || sensitiveHeaders[lowerName] {
			continue
		}
		if lowerName == "anthropic-beta" {
			existingBetaHeader = strings.Join(values, ",")
			continue
		}
		for _, value := range values {
			fmt.Fprintf(&reqBuf, "%s: %s\r\n", name, value)
		}
	}

	if thinkingEnabled {
		betaValue := interleavedThinkingBeta
		if existingBetaHeader != "" && !strings.Contains(existingBetaHeader, interleavedThinkingBeta) {
			betaValue = existingBetaHeader + "," + interleavedThinkingBeta
		} else if existingBetaHeader != "" {
			betaValue = existingBetaHeader
		}
		fmt.Fprintf(&reqBuf, "anthropic-beta: %s\r\n", betaValue)
	} else if existingBetaHeader != "" {
		fmt.Fprintf(&reqBuf, "anthropic-beta: %s\r\n", existingBetaHeader)
	}

	fmt.Fprintf(&reqBuf, "Host: %s\r\n", vercelHost)
	fmt.Fprintf(&reqBuf, "Authorization: Bearer %s\r\n", p.cfg.VercelAPIKey)
	fmt.Fprintf(&reqBuf, "Connection: close\r\n")
	fmt.Fprintf(&reqBuf, "Content-Length: %d\r\n", len(body))
	fmt.Fprintf(&reqBuf, "\r\n")

	if _, err := rawConn.Write(reqBuf.Bytes()); err != nil {
		log.Printf("[ThinkingProxy] Vercel send error: %v", err)
		p.sendError(clientConn, http.StatusBadGateway, "Bad Gateway")
		return
	}
	if len(body) > 0 {
		if _, err := rawConn.Write(body); err != nil {
			log.Printf("[ThinkingProxy] Vercel body send error: %v", err)
			return
		}
	}

	rawConn.SetWriteDeadline(time.Time{})
	clientConn.SetWriteDeadline(time.Time{})
	rawConn.SetReadDeadline(time.Now().Add(p.cfg.WriteTimeout))

	if err := copyWithDeadlineRefresh(clientConn, rawConn, p.cfg.WriteTimeout); err != nil {
		if err != io.EOF && !isTimeoutError(err) {
			log.Printf("[ThinkingProxy] Error streaming Vercel response: %v", err)
		}
	}
}
