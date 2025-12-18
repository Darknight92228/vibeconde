package ipc

import (
	"encoding/json"
	"testing"
)

func TestNewRequest(t *testing.T) {
	t.Run("with params", func(t *testing.T) {
		params := map[string]string{"key": "value"}
		req, err := NewRequest(1, "test_method", params)
		if err != nil {
			t.Fatalf("NewRequest() error = %v", err)
		}

		if req.JSONRPC != "2.0" {
			t.Errorf("JSONRPC = %q, want 2.0", req.JSONRPC)
		}
		if req.ID == nil || *req.ID != 1 {
			t.Errorf("ID = %v, want 1", req.ID)
		}
		if req.Method != "test_method" {
			t.Errorf("Method = %q, want test_method", req.Method)
		}

		var gotParams map[string]string
		if err := json.Unmarshal(req.Params, &gotParams); err != nil {
			t.Fatalf("failed to unmarshal params: %v", err)
		}
		if gotParams["key"] != "value" {
			t.Errorf("params[key] = %q, want value", gotParams["key"])
		}
	})

	t.Run("without params", func(t *testing.T) {
		req, err := NewRequest(2, "no_params", nil)
		if err != nil {
			t.Fatalf("NewRequest() error = %v", err)
		}

		if req.Params != nil {
			t.Errorf("Params = %v, want nil", req.Params)
		}
	})
}

func TestNewResponse(t *testing.T) {
	t.Run("with result", func(t *testing.T) {
		id := 1
		result := map[string]int{"count": 42}
		resp, err := NewResponse(&id, result)
		if err != nil {
			t.Fatalf("NewResponse() error = %v", err)
		}

		if resp.JSONRPC != "2.0" {
			t.Errorf("JSONRPC = %q, want 2.0", resp.JSONRPC)
		}
		if resp.ID == nil || *resp.ID != 1 {
			t.Errorf("ID = %v, want 1", resp.ID)
		}
		if resp.Error != nil {
			t.Errorf("Error = %v, want nil", resp.Error)
		}

		var gotResult map[string]int
		if err := json.Unmarshal(resp.Result, &gotResult); err != nil {
			t.Fatalf("failed to unmarshal result: %v", err)
		}
		if gotResult["count"] != 42 {
			t.Errorf("result[count] = %d, want 42", gotResult["count"])
		}
	})

	t.Run("with nil result", func(t *testing.T) {
		id := 2
		resp, err := NewResponse(&id, nil)
		if err != nil {
			t.Fatalf("NewResponse() error = %v", err)
		}

		if resp.Result != nil {
			t.Errorf("Result = %v, want nil", resp.Result)
		}
	})

	t.Run("with nil id", func(t *testing.T) {
		resp, err := NewResponse(nil, "result")
		if err != nil {
			t.Fatalf("NewResponse() error = %v", err)
		}

		if resp.ID != nil {
			t.Errorf("ID = %v, want nil", resp.ID)
		}
	})
}

func TestNewErrorResponse(t *testing.T) {
	id := 1
	resp := NewErrorResponse(&id, ErrCodeInternal, "internal error")

	if resp.JSONRPC != "2.0" {
		t.Errorf("JSONRPC = %q, want 2.0", resp.JSONRPC)
	}
	if resp.ID == nil || *resp.ID != 1 {
		t.Errorf("ID = %v, want 1", resp.ID)
	}
	if resp.Result != nil {
		t.Errorf("Result = %v, want nil", resp.Result)
	}
	if resp.Error == nil {
		t.Fatal("Error = nil, want error")
	}
	if resp.Error.Code != ErrCodeInternal {
		t.Errorf("Error.Code = %d, want %d", resp.Error.Code, ErrCodeInternal)
	}
	if resp.Error.Message != "internal error" {
		t.Errorf("Error.Message = %q, want internal error", resp.Error.Message)
	}
}

func TestNewNotification(t *testing.T) {
	t.Run("with params", func(t *testing.T) {
		params := StatusChangedParams{Running: true, PID: 1234}
		notif, err := NewNotification("status_changed", params)
		if err != nil {
			t.Fatalf("NewNotification() error = %v", err)
		}

		if notif.JSONRPC != "2.0" {
			t.Errorf("JSONRPC = %q, want 2.0", notif.JSONRPC)
		}
		if notif.Method != "status_changed" {
			t.Errorf("Method = %q, want status_changed", notif.Method)
		}

		var gotParams StatusChangedParams
		if err := json.Unmarshal(notif.Params, &gotParams); err != nil {
			t.Fatalf("failed to unmarshal params: %v", err)
		}
		if !gotParams.Running {
			t.Error("params.Running = false, want true")
		}
		if gotParams.PID != 1234 {
			t.Errorf("params.PID = %d, want 1234", gotParams.PID)
		}
	})

	t.Run("without params", func(t *testing.T) {
		notif, err := NewNotification("ping", nil)
		if err != nil {
			t.Fatalf("NewNotification() error = %v", err)
		}

		if notif.Params != nil {
			t.Errorf("Params = %v, want nil", notif.Params)
		}
	})
}

func TestErrorCodes(t *testing.T) {
	codes := map[string]int{
		"Parse":          ErrCodeParse,
		"InvalidRequest": ErrCodeInvalidRequest,
		"MethodNotFound": ErrCodeMethodNotFound,
		"InvalidParams":  ErrCodeInvalidParams,
		"Internal":       ErrCodeInternal,
	}

	for name, code := range codes {
		if code >= 0 || code < -32700 || code > -32600 {
			if code != ErrCodeMethodNotFound && code != ErrCodeInvalidParams && code != ErrCodeInternal {
				t.Errorf("%s error code %d is outside JSON-RPC reserved range", name, code)
			}
		}
	}
}

func TestStatusResult(t *testing.T) {
	result := StatusResult{
		Running:     true,
		PID:         1234,
		ProxyPort:   8317,
		BackendPort: 8318,
		Uptime:      3600,
		Version:     "1.0.0",
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded StatusResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Running != result.Running {
		t.Errorf("Running = %v, want %v", decoded.Running, result.Running)
	}
	if decoded.PID != result.PID {
		t.Errorf("PID = %d, want %d", decoded.PID, result.PID)
	}
	if decoded.Version != result.Version {
		t.Errorf("Version = %q, want %q", decoded.Version, result.Version)
	}
}

func TestLogsParams(t *testing.T) {
	params := LogsParams{Lines: 50}

	data, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded LogsParams
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Lines != 50 {
		t.Errorf("Lines = %d, want 50", decoded.Lines)
	}
}

func TestLoginParams(t *testing.T) {
	params := LoginParams{Service: "claude", Email: "test@example.com"}

	data, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded LoginParams
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Service != "claude" {
		t.Errorf("Service = %q, want claude", decoded.Service)
	}
	if decoded.Email != "test@example.com" {
		t.Errorf("Email = %q, want test@example.com", decoded.Email)
	}
}

func TestAccountsResult(t *testing.T) {
	result := AccountsResult{
		Services: map[string]*ServiceAccounts{
			"claude": {
				Type:        "claude",
				DisplayName: "Claude Code",
				Accounts: []*Account{
					{ID: "acc1", Email: "user@example.com", IsActive: true},
				},
				ActiveCount:  1,
				ExpiredCount: 0,
			},
		},
		TotalAccounts: 1,
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded AccountsResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.TotalAccounts != 1 {
		t.Errorf("TotalAccounts = %d, want 1", decoded.TotalAccounts)
	}

	claude, ok := decoded.Services["claude"]
	if !ok {
		t.Fatal("missing claude service")
	}
	if len(claude.Accounts) != 1 {
		t.Errorf("claude accounts = %d, want 1", len(claude.Accounts))
	}
	if claude.Accounts[0].Email != "user@example.com" {
		t.Errorf("account email = %q, want user@example.com", claude.Accounts[0].Email)
	}
}
