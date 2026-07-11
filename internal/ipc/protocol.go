package ipc

import "encoding/json"

// JSON-RPC 2.0 protocol types

// Request represents a JSON-RPC request.
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"` // nil for notifications
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// Response represents a JSON-RPC response.
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCError represents a JSON-RPC error.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Standard JSON-RPC error codes
const (
	ErrCodeParse          = -32700
	ErrCodeInvalidRequest = -32600
	ErrCodeMethodNotFound = -32601
	ErrCodeInvalidParams  = -32602
	ErrCodeInternal       = -32603
)

// Notification represents a push notification (no ID).
type Notification struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// NewRequest creates a new JSON-RPC request.
func NewRequest(id int, method string, params interface{}) (*Request, error) {
	var rawParams json.RawMessage
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		rawParams = data
	}
	return &Request{
		JSONRPC: "2.0",
		ID:      &id,
		Method:  method,
		Params:  rawParams,
	}, nil
}

// NewResponse creates a successful JSON-RPC response.
func NewResponse(id *int, result interface{}) (*Response, error) {
	var rawResult json.RawMessage
	if result != nil {
		data, err := json.Marshal(result)
		if err != nil {
			return nil, err
		}
		rawResult = data
	}
	return &Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  rawResult,
	}, nil
}

// NewErrorResponse creates an error JSON-RPC response.
func NewErrorResponse(id *int, code int, message string) *Response {
	return &Response{
		JSONRPC: "2.0",
		ID:      id,
		Error: &RPCError{
			Code:    code,
			Message: message,
		},
	}
}

// NewNotification creates a push notification.
func NewNotification(method string, params interface{}) (*Notification, error) {
	var rawParams json.RawMessage
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		rawParams = data
	}
	return &Notification{
		JSONRPC: "2.0",
		Method:  method,
		Params:  rawParams,
	}, nil
}

// Status result types

// StatusResult is the response to the "status" method.
type StatusResult struct {
	Running     bool   `json:"running"`
	PID         int    `json:"pid,omitempty"`
	ProxyPort   int    `json:"proxy_port"`
	BackendPort int    `json:"backend_port"`
	Uptime      int64  `json:"uptime_seconds,omitempty"`
	Version     string `json:"version"`
}

// LogsParams are the parameters for the "logs" method.
type LogsParams struct {
	Lines int `json:"lines,omitempty"`
}

// LogsResult is the response to the "logs" method.
type LogsResult struct {
	Lines []string `json:"lines"`
}

// LoginParams are the parameters for the "login" method.
type LoginParams struct {
	Service string `json:"service"`
	Email   string `json:"email,omitempty"`   // Only for Qwen
	APIKey  string `json:"api_key,omitempty"` // Only for Z.AI
}

// ZAIAddParams adds a Z.AI API key.
type ZAIAddParams struct {
	APIKey string `json:"api_key"`
}

// ZAIRemoveParams removes a Z.AI API key by id/email/filename.
type ZAIRemoveParams struct {
	Identifier string `json:"identifier"`
}

// ZAIKeyInfo describes a stored Z.AI key (masked).
type ZAIKeyInfo struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// ZAIListResult lists Z.AI keys.
type ZAIListResult struct {
	Keys []ZAIKeyInfo `json:"keys"`
}

// ProviderSetParams enables/disables a provider.
type ProviderSetParams struct {
	Provider string `json:"provider"`
	Enabled  bool   `json:"enabled"`
}

// ProviderListResult lists provider enable states.
type ProviderListResult struct {
	Providers map[string]bool `json:"providers"`
}

// ProviderKeyAddParams adds an API key for a custom openai-compat provider.
type ProviderKeyAddParams struct {
	ProviderID string `json:"provider_id"`
	APIKey     string `json:"api_key"`
	Label      string `json:"label,omitempty"`
}

// LoginResult is the response to the "login" method.
type LoginResult struct {
	Success    bool   `json:"success"`
	Message    string `json:"message,omitempty"`
	DeviceCode string `json:"device_code,omitempty"` // For Copilot
}

// LogoutParams are the parameters for the "logout" method.
type LogoutParams struct {
	Service   string `json:"service"`
	AccountID string `json:"account_id"` // Filename of the credential file
}

// Push notification params

// StatusChangedParams for "status_changed" notification.
type StatusChangedParams struct {
	Running bool `json:"running"`
	PID     int  `json:"pid,omitempty"`
}

// LogEntryParams for "log_entry" notification.
type LogEntryParams struct {
	Line string `json:"line"`
}

// AuthChangedParams for "auth_changed" notification.
type AuthChangedParams struct {
	TotalAccounts int `json:"total_accounts"`
}

// Account represents a single authenticated account.
type Account struct {
	ID       string `json:"id"`
	Email    string `json:"email,omitempty"`
	Login    string `json:"login,omitempty"`
	Type     string `json:"type"`
	Expired  string `json:"expired,omitempty"`
	FilePath string `json:"file_path"`
	IsActive bool   `json:"is_active"`
}

// ServiceAccounts holds all accounts for a service type.
type ServiceAccounts struct {
	Type         string     `json:"type"`
	DisplayName  string     `json:"display_name"`
	Accounts     []*Account `json:"accounts"`
	ActiveCount  int        `json:"active_count"`
	ExpiredCount int        `json:"expired_count"`
}

// AccountsResult is the response to the "accounts" method.
type AccountsResult struct {
	Services      map[string]*ServiceAccounts `json:"services"`
	TotalAccounts int                         `json:"total_accounts"`
}
