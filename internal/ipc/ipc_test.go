package ipc

import (
	"bufio"
	"encoding/json"
	"net"
	"testing"
	"time"
)

// mockHandler implements Handler for testing
type mockHandler struct {
	methods map[string]func(json.RawMessage) (interface{}, error)
}

func (h *mockHandler) HandleMethod(method string, params json.RawMessage) (interface{}, error) {
	if fn, ok := h.methods[method]; ok {
		return fn(params)
	}
	return nil, nil
}

func TestServerClientCommunication(t *testing.T) {
	// Create a pipe to simulate network connection
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	// Set up mock handler
	handler := &mockHandler{
		methods: map[string]func(json.RawMessage) (interface{}, error){
			"status": func(params json.RawMessage) (interface{}, error) {
				return &StatusResult{
					Running:     true,
					PID:         1234,
					ProxyPort:   8317,
					BackendPort: 8318,
					Version:     "test",
				}, nil
			},
		},
	}

	// Process request in goroutine (simulating server)
	go func() {
		scanner := bufio.NewScanner(serverConn)
		for scanner.Scan() {
			var req Request
			if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
				continue
			}

			result, _ := handler.HandleMethod(req.Method, req.Params)
			resp, _ := NewResponse(req.ID, result)
			data, _ := json.Marshal(resp)
			serverConn.Write(append(data, '\n'))
		}
	}()

	// Send request from client side
	req, err := NewRequest(1, "status", nil)
	if err != nil {
		t.Fatalf("NewRequest error: %v", err)
	}

	data, _ := json.Marshal(req)
	clientConn.Write(append(data, '\n'))

	// Read response
	clientConn.SetReadDeadline(time.Now().Add(time.Second))
	scanner := bufio.NewScanner(clientConn)
	if !scanner.Scan() {
		t.Fatal("no response received")
	}

	var resp Response
	if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response error: %v", err)
	}

	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}

	var result StatusResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		t.Fatalf("unmarshal result error: %v", err)
	}

	if !result.Running {
		t.Error("expected Running=true")
	}
	if result.PID != 1234 {
		t.Errorf("PID = %d, want 1234", result.PID)
	}
}

func TestServerErrorResponse(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	// Process invalid JSON-RPC version
	go func() {
		scanner := bufio.NewScanner(serverConn)
		for scanner.Scan() {
			var req Request
			if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
				resp := NewErrorResponse(nil, ErrCodeParse, "Parse error")
				data, _ := json.Marshal(resp)
				serverConn.Write(append(data, '\n'))
				continue
			}

			if req.JSONRPC != "2.0" {
				resp := NewErrorResponse(req.ID, ErrCodeInvalidRequest, "Invalid JSON-RPC version")
				data, _ := json.Marshal(resp)
				serverConn.Write(append(data, '\n'))
				continue
			}
		}
	}()

	// Send request with wrong version
	badReq := map[string]interface{}{
		"jsonrpc": "1.0",
		"id":      1,
		"method":  "status",
	}
	data, _ := json.Marshal(badReq)
	clientConn.Write(append(data, '\n'))

	// Read error response
	clientConn.SetReadDeadline(time.Now().Add(time.Second))
	scanner := bufio.NewScanner(clientConn)
	if !scanner.Scan() {
		t.Fatal("no response received")
	}

	var resp Response
	if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response error: %v", err)
	}

	if resp.Error == nil {
		t.Fatal("expected error response")
	}
	if resp.Error.Code != ErrCodeInvalidRequest {
		t.Errorf("error code = %d, want %d", resp.Error.Code, ErrCodeInvalidRequest)
	}
}

func TestBroadcastNotification(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	// Send notification from server side
	go func() {
		notif, _ := NewNotification("status_changed", &StatusChangedParams{
			Running: true,
			PID:     5678,
		})
		data, _ := json.Marshal(notif)
		serverConn.Write(append(data, '\n'))
	}()

	// Receive notification on client side
	clientConn.SetReadDeadline(time.Now().Add(time.Second))
	scanner := bufio.NewScanner(clientConn)
	if !scanner.Scan() {
		t.Fatal("no notification received")
	}

	var notif Notification
	if err := json.Unmarshal(scanner.Bytes(), &notif); err != nil {
		t.Fatalf("unmarshal notification error: %v", err)
	}

	if notif.Method != "status_changed" {
		t.Errorf("method = %q, want status_changed", notif.Method)
	}

	var params StatusChangedParams
	if err := json.Unmarshal(notif.Params, &params); err != nil {
		t.Fatalf("unmarshal params error: %v", err)
	}

	if !params.Running {
		t.Error("expected Running=true")
	}
	if params.PID != 5678 {
		t.Errorf("PID = %d, want 5678", params.PID)
	}
}

func TestClientConnectDisconnect(t *testing.T) {
	// Create a mock client to test state management
	clientConn, serverConn := net.Pipe()

	client := &Client{
		conn:          clientConn,
		encoder:       json.NewEncoder(clientConn),
		scanner:       bufio.NewScanner(clientConn),
		pending:       make(map[int]chan *Response),
		notifications: make(chan *Notification, 100),
	}

	// Should be connected
	if !client.IsConnected() {
		t.Error("should be connected initially")
	}

	// Close server side
	serverConn.Close()

	// Close client
	if err := client.Close(); err != nil {
		t.Errorf("Close error: %v", err)
	}

	if client.IsConnected() {
		t.Error("should not be connected after Close")
	}

	// Double close should be safe
	if err := client.Close(); err != nil {
		t.Errorf("second Close error: %v", err)
	}
}
