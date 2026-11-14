package daemon

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Darknight92228/vibeconde/internal/auth"
	"github.com/Darknight92228/vibeconde/internal/config"
	"github.com/Darknight92228/vibeconde/internal/ipc"
)

// Mock implementations

type mockProcessManager struct {
	running        bool
	pid            int
	logs           []string
	startErr       error
	stopErr        error
	onStatusChange func(bool)
	onLogLine      func(string)
}

func (m *mockProcessManager) Start() error {
	if m.startErr != nil {
		return m.startErr
	}
	m.running = true
	m.pid = 1234
	return nil
}

func (m *mockProcessManager) Stop() error {
	if m.stopErr != nil {
		return m.stopErr
	}
	m.running = false
	m.pid = 0
	return nil
}

func (m *mockProcessManager) IsRunning() bool { return m.running }
func (m *mockProcessManager) PID() int        { return m.pid }
func (m *mockProcessManager) Logs(n int) []string {
	if n <= 0 || n > len(m.logs) {
		return m.logs
	}
	return m.logs[len(m.logs)-n:]
}

func (m *mockProcessManager) SetOnStatusChange(callback func(bool)) {
	m.onStatusChange = callback
}

func (m *mockProcessManager) SetOnLogLine(callback func(string)) {
	m.onLogLine = callback
}

type mockProxy struct {
	running  bool
	startErr error
}

func (m *mockProxy) Start() error {
	if m.startErr != nil {
		return m.startErr
	}
	m.running = true
	return nil
}

func (m *mockProxy) Stop()           { m.running = false }
func (m *mockProxy) IsRunning() bool { return m.running }

type mockIPCServer struct {
	running       bool
	startErr      error
	notifications []*ipc.Notification
}

func (m *mockIPCServer) Start() error {
	if m.startErr != nil {
		return m.startErr
	}
	m.running = true
	return nil
}

func (m *mockIPCServer) Stop() { m.running = false }
func (m *mockIPCServer) Broadcast(notification *ipc.Notification) {
	m.notifications = append(m.notifications, notification)
}

type mockAuthManager struct {
	accounts     map[auth.ServiceType]*auth.ServiceAccounts
	deleteErr    error
	onAuthChange func()
}

func (m *mockAuthManager) Start() error { return nil }
func (m *mockAuthManager) Stop()        {}
func (m *mockAuthManager) AllAccounts() map[auth.ServiceType]*auth.ServiceAccounts {
	if m.accounts == nil {
		return make(map[auth.ServiceType]*auth.ServiceAccounts)
	}
	return m.accounts
}

func (m *mockAuthManager) TotalAccounts() int {
	total := 0
	for _, sa := range m.accounts {
		total += len(sa.Accounts)
	}
	return total
}

func (m *mockAuthManager) DeleteAccountByEmail(svc auth.ServiceType, identifier string) error {
	return m.deleteErr
}

func (m *mockAuthManager) SetOnAuthChange(callback func()) {
	m.onAuthChange = callback
}

type mockLoginManager struct {
	result   *auth.LoginResult
	loginErr error
}

func (m *mockLoginManager) CancelLogin() {}

func (m *mockLoginManager) StartLogin(opts auth.LoginOptions) (*auth.LoginResult, error) {
	if m.loginErr != nil {
		return nil, m.loginErr
	}
	if m.result != nil {
		return m.result, nil
	}
	return &auth.LoginResult{Success: true, Message: "Login started"}, nil
}

// Tests

func TestNewWithDeps(t *testing.T) {
	cfg := config.Default()
	procMgr := &mockProcessManager{}
	proxy := &mockProxy{}
	ipcSrv := &mockIPCServer{}
	authMgr := &mockAuthManager{}
	loginMgr := &mockLoginManager{}

	d := NewWithDeps(cfg, Deps{
		ProcessMgr: procMgr,
		Proxy:      proxy,
		IPCServer:  ipcSrv,
		AuthMgr:    authMgr,
		LoginMgr:   loginMgr,
	})

	if d.cfg != cfg {
		t.Error("cfg not set")
	}
	if d.procMgr != procMgr {
		t.Error("procMgr not set")
	}
	if d.thinkingProxy != proxy {
		t.Error("proxy not set")
	}
}

func TestHandleStatus(t *testing.T) {
	cfg := config.Default()
	procMgr := &mockProcessManager{running: true, pid: 5678}

	d := NewWithDeps(cfg, Deps{
		ProcessMgr: procMgr,
		Proxy:      &mockProxy{},
		IPCServer:  &mockIPCServer{},
		AuthMgr:    &mockAuthManager{},
		LoginMgr:   &mockLoginManager{},
	})
	d.startTime = time.Now().Add(-10 * time.Second)

	result, err := d.HandleMethod("status", nil)
	if err != nil {
		t.Fatalf("HandleMethod error: %v", err)
	}

	status, ok := result.(*ipc.StatusResult)
	if !ok {
		t.Fatalf("result is not StatusResult: %T", result)
	}

	if !status.Running {
		t.Error("expected Running=true")
	}
	if status.PID != 5678 {
		t.Errorf("PID = %d, want 5678", status.PID)
	}
	if status.ProxyPort != cfg.Server.ProxyPort {
		t.Errorf("ProxyPort = %d, want %d", status.ProxyPort, cfg.Server.ProxyPort)
	}
}

func TestHandleStart(t *testing.T) {
	t.Run("start when stopped", func(t *testing.T) {
		cfg := config.Default()
		procMgr := &mockProcessManager{running: false}

		d := NewWithDeps(cfg, Deps{
			ProcessMgr: procMgr,
			Proxy:      &mockProxy{},
			IPCServer:  &mockIPCServer{},
			AuthMgr:    &mockAuthManager{},
			LoginMgr:   &mockLoginManager{},
		})

		result, err := d.HandleMethod("start", nil)
		if err != nil {
			t.Fatalf("HandleMethod error: %v", err)
		}

		if result != true {
			t.Error("expected true")
		}
		if !procMgr.running {
			t.Error("process should be running")
		}
	})

	t.Run("start when already running", func(t *testing.T) {
		cfg := config.Default()
		procMgr := &mockProcessManager{running: true}

		d := NewWithDeps(cfg, Deps{
			ProcessMgr: procMgr,
			Proxy:      &mockProxy{},
			IPCServer:  &mockIPCServer{},
			AuthMgr:    &mockAuthManager{},
			LoginMgr:   &mockLoginManager{},
		})

		result, err := d.HandleMethod("start", nil)
		if err != nil {
			t.Fatalf("HandleMethod error: %v", err)
		}

		if result != true {
			t.Error("expected true")
		}
	})
}

func TestHandleStop(t *testing.T) {
	t.Run("stop when running", func(t *testing.T) {
		cfg := config.Default()
		procMgr := &mockProcessManager{running: true}

		d := NewWithDeps(cfg, Deps{
			ProcessMgr: procMgr,
			Proxy:      &mockProxy{},
			IPCServer:  &mockIPCServer{},
			AuthMgr:    &mockAuthManager{},
			LoginMgr:   &mockLoginManager{},
		})

		result, err := d.HandleMethod("stop", nil)
		if err != nil {
			t.Fatalf("HandleMethod error: %v", err)
		}

		if result != true {
			t.Error("expected true")
		}
		if procMgr.running {
			t.Error("process should be stopped")
		}
	})

	t.Run("stop when already stopped", func(t *testing.T) {
		cfg := config.Default()
		procMgr := &mockProcessManager{running: false}

		d := NewWithDeps(cfg, Deps{
			ProcessMgr: procMgr,
			Proxy:      &mockProxy{},
			IPCServer:  &mockIPCServer{},
			AuthMgr:    &mockAuthManager{},
			LoginMgr:   &mockLoginManager{},
		})

		result, err := d.HandleMethod("stop", nil)
		if err != nil {
			t.Fatalf("HandleMethod error: %v", err)
		}

		if result != true {
			t.Error("expected true")
		}
	})
}

func TestHandleLogs(t *testing.T) {
	cfg := config.Default()
	procMgr := &mockProcessManager{
		logs: []string{"line1", "line2", "line3"},
	}

	d := NewWithDeps(cfg, Deps{
		ProcessMgr: procMgr,
		Proxy:      &mockProxy{},
		IPCServer:  &mockIPCServer{},
		AuthMgr:    &mockAuthManager{},
		LoginMgr:   &mockLoginManager{},
	})

	t.Run("with lines param", func(t *testing.T) {
		params, _ := json.Marshal(ipc.LogsParams{Lines: 2})
		result, err := d.HandleMethod("logs", params)
		if err != nil {
			t.Fatalf("HandleMethod error: %v", err)
		}

		logs, ok := result.(*ipc.LogsResult)
		if !ok {
			t.Fatalf("result is not LogsResult: %T", result)
		}

		if len(logs.Lines) != 2 {
			t.Errorf("got %d lines, want 2", len(logs.Lines))
		}
	})

	t.Run("default lines", func(t *testing.T) {
		result, err := d.HandleMethod("logs", nil)
		if err != nil {
			t.Fatalf("HandleMethod error: %v", err)
		}

		logs, ok := result.(*ipc.LogsResult)
		if !ok {
			t.Fatalf("result is not LogsResult: %T", result)
		}

		// Default is 100, but we only have 3
		if len(logs.Lines) != 3 {
			t.Errorf("got %d lines, want 3", len(logs.Lines))
		}
	})
}

func TestHandleAccounts(t *testing.T) {
	cfg := config.Default()
	now := time.Now()
	authMgr := &mockAuthManager{
		accounts: map[auth.ServiceType]*auth.ServiceAccounts{
			auth.ServiceClaude: {
				Type: auth.ServiceClaude,
				Accounts: []*auth.Account{
					{ID: "acc1", Email: "user@example.com", Type: auth.ServiceClaude},
				},
			},
		},
	}
	_ = now // unused but shows we could test expiration

	d := NewWithDeps(cfg, Deps{
		ProcessMgr: &mockProcessManager{},
		Proxy:      &mockProxy{},
		IPCServer:  &mockIPCServer{},
		AuthMgr:    authMgr,
		LoginMgr:   &mockLoginManager{},
	})

	result, err := d.HandleMethod("accounts", nil)
	if err != nil {
		t.Fatalf("HandleMethod error: %v", err)
	}

	accounts, ok := result.(*ipc.AccountsResult)
	if !ok {
		t.Fatalf("result is not AccountsResult: %T", result)
	}

	if accounts.TotalAccounts != 1 {
		t.Errorf("TotalAccounts = %d, want 1", accounts.TotalAccounts)
	}

	claude, ok := accounts.Services["claude"]
	if !ok {
		t.Fatal("missing claude service")
	}
	if len(claude.Accounts) != 1 {
		t.Errorf("claude accounts = %d, want 1", len(claude.Accounts))
	}
}

func TestHandleLogin(t *testing.T) {
	cfg := config.Default()

	t.Run("successful login", func(t *testing.T) {
		loginMgr := &mockLoginManager{
			result: &auth.LoginResult{Success: true, Message: "Browser opened"},
		}

		d := NewWithDeps(cfg, Deps{
			ProcessMgr: &mockProcessManager{},
			Proxy:      &mockProxy{},
			IPCServer:  &mockIPCServer{},
			AuthMgr:    &mockAuthManager{},
			LoginMgr:   loginMgr,
		})

		params, _ := json.Marshal(ipc.LoginParams{Service: "claude"})
		result, err := d.HandleMethod("login", params)
		if err != nil {
			t.Fatalf("HandleMethod error: %v", err)
		}

		login, ok := result.(*ipc.LoginResult)
		if !ok {
			t.Fatalf("result is not LoginResult: %T", result)
		}

		if !login.Success {
			t.Error("expected Success=true")
		}
	})

	t.Run("missing service", func(t *testing.T) {
		d := NewWithDeps(cfg, Deps{
			ProcessMgr: &mockProcessManager{},
			Proxy:      &mockProxy{},
			IPCServer:  &mockIPCServer{},
			AuthMgr:    &mockAuthManager{},
			LoginMgr:   &mockLoginManager{},
		})

		params, _ := json.Marshal(ipc.LoginParams{})
		_, err := d.HandleMethod("login", params)
		if err == nil {
			t.Error("expected error for missing service")
		}
	})

	t.Run("qwen requires email", func(t *testing.T) {
		d := NewWithDeps(cfg, Deps{
			ProcessMgr: &mockProcessManager{},
			Proxy:      &mockProxy{},
			IPCServer:  &mockIPCServer{},
			AuthMgr:    &mockAuthManager{},
			LoginMgr:   &mockLoginManager{},
		})

		params, _ := json.Marshal(ipc.LoginParams{Service: "qwen"})
		_, err := d.HandleMethod("login", params)
		if err == nil {
			t.Error("expected error for qwen without email")
		}
	})
}

func TestHandleLogout(t *testing.T) {
	cfg := config.Default()

	t.Run("successful logout", func(t *testing.T) {
		d := NewWithDeps(cfg, Deps{
			ProcessMgr: &mockProcessManager{},
			Proxy:      &mockProxy{},
			IPCServer:  &mockIPCServer{},
			AuthMgr:    &mockAuthManager{},
			LoginMgr:   &mockLoginManager{},
		})

		params, _ := json.Marshal(ipc.LogoutParams{Service: "claude", AccountID: "acc1"})
		result, err := d.HandleMethod("logout", params)
		if err != nil {
			t.Fatalf("HandleMethod error: %v", err)
		}

		if result != true {
			t.Error("expected true")
		}
	})

	t.Run("missing service", func(t *testing.T) {
		d := NewWithDeps(cfg, Deps{
			ProcessMgr: &mockProcessManager{},
			Proxy:      &mockProxy{},
			IPCServer:  &mockIPCServer{},
			AuthMgr:    &mockAuthManager{},
			LoginMgr:   &mockLoginManager{},
		})

		params, _ := json.Marshal(ipc.LogoutParams{AccountID: "acc1"})
		_, err := d.HandleMethod("logout", params)
		if err == nil {
			t.Error("expected error for missing service")
		}
	})

	t.Run("missing account_id", func(t *testing.T) {
		d := NewWithDeps(cfg, Deps{
			ProcessMgr: &mockProcessManager{},
			Proxy:      &mockProxy{},
			IPCServer:  &mockIPCServer{},
			AuthMgr:    &mockAuthManager{},
			LoginMgr:   &mockLoginManager{},
		})

		params, _ := json.Marshal(ipc.LogoutParams{Service: "claude"})
		_, err := d.HandleMethod("logout", params)
		if err == nil {
			t.Error("expected error for missing account_id")
		}
	})
}

func TestHandleUnknownMethod(t *testing.T) {
	cfg := config.Default()
	d := NewWithDeps(cfg, Deps{
		ProcessMgr: &mockProcessManager{},
		Proxy:      &mockProxy{},
		IPCServer:  &mockIPCServer{},
		AuthMgr:    &mockAuthManager{},
		LoginMgr:   &mockLoginManager{},
	})

	_, err := d.HandleMethod("unknown_method", nil)
	if err == nil {
		t.Error("expected error for unknown method")
	}
}

func TestCallbackBroadcasts(t *testing.T) {
	cfg := config.Default()
	ipcSrv := &mockIPCServer{}
	procMgr := &mockProcessManager{}

	_ = NewWithDeps(cfg, Deps{
		ProcessMgr: procMgr,
		Proxy:      &mockProxy{},
		IPCServer:  ipcSrv,
		AuthMgr:    &mockAuthManager{},
		LoginMgr:   &mockLoginManager{},
	})

	// Trigger status change callback
	if procMgr.onStatusChange != nil {
		procMgr.onStatusChange(true)
	}

	// Check that notification was broadcast
	found := false
	for _, n := range ipcSrv.notifications {
		if n.Method == "status_changed" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected status_changed notification")
	}
}

func TestShutdown(t *testing.T) {
	cfg := config.Default()
	procMgr := &mockProcessManager{running: true}
	proxy := &mockProxy{running: true}

	d := NewWithDeps(cfg, Deps{
		ProcessMgr: procMgr,
		Proxy:      proxy,
		IPCServer:  &mockIPCServer{},
		AuthMgr:    &mockAuthManager{},
		LoginMgr:   &mockLoginManager{},
	})
	d.running = true

	d.shutdown()

	if d.running {
		t.Error("daemon should not be running after shutdown")
	}
	if proxy.running {
		t.Error("proxy should be stopped after shutdown")
	}
	if procMgr.running {
		t.Error("process should be stopped after shutdown")
	}
}

// A proxy that cannot listen (for example a bind address that is not up yet)
// must make Run fail, so a service manager restarts the daemon, and nothing
// else may have been started.
func TestRunFailsWhenProxyCannotListen(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	procMgr := &mockProcessManager{}
	ipcSrv := &mockIPCServer{}
	d := NewWithDeps(config.Default(), Deps{
		ProcessMgr: procMgr,
		Proxy:      &mockProxy{startErr: errors.New("cannot assign requested address")},
		IPCServer:  ipcSrv,
		AuthMgr:    &mockAuthManager{},
		LoginMgr:   &mockLoginManager{},
	})

	if err := d.Run(); err == nil {
		t.Fatal("Run succeeded although the proxy could not listen")
	}
	if procMgr.running || ipcSrv.running {
		t.Error("backend or IPC server started although the proxy could not listen")
	}
	if _, err := os.Stat(config.PIDFile()); !os.IsNotExist(err) {
		t.Errorf("PID file left behind: %v", err)
	}
}
