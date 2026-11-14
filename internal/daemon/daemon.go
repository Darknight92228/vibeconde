package daemon

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Darknight92228/vibeconde/internal/auth"
	"github.com/Darknight92228/vibeconde/internal/config"
	"github.com/Darknight92228/vibeconde/internal/ipc"
	"github.com/Darknight92228/vibeconde/internal/process"
	"github.com/Darknight92228/vibeconde/internal/proxy"
)

// Version is set at build time.
var Version = "dev"

// Daemon is the main daemon orchestrator.
type Daemon struct {
	mu            sync.RWMutex
	cfg           *config.Config
	procMgr       ProcessManager
	thinkingProxy Proxy
	ipcServer     IPCServer
	authMgr       AuthManager
	loginMgr      LoginManager
	startTime     time.Time
	running       bool
	shutdownCh    chan struct{}
}

// New creates a new daemon instance.
func New(cfg *config.Config) *Daemon {
	d := &Daemon{
		cfg:        cfg,
		shutdownCh: make(chan struct{}),
	}

	procMgr := process.New(cfg)
	procMgr.SetOnStatusChange(d.onProcessStatusChange)
	procMgr.SetOnLogLine(d.onLogLine)
	d.procMgr = procMgr

	// Create ThinkingProxy with config
	proxyCfg := proxy.ProxyConfig{
		Config: proxy.Config{
			HardTokenCap:    cfg.Thinking.HardTokenCap,
			MinimumHeadroom: cfg.Thinking.MinimumHeadroom,
			HeadroomRatio:   cfg.Thinking.HeadroomRatio,
		},
		BindAddress:            cfg.Server.BindAddress,
		BackendHost:            "127.0.0.1",
		AmpEnabled:             cfg.Amp.Enabled,
		AmpUpstreamURL:         cfg.Amp.UpstreamURL,
		AmpRestrictToLocalhost: cfg.Amp.RestrictManagementToLocalhost,
		MaxBodySize:            cfg.Limits.MaxBodySize,
		ReadTimeout:            cfg.Limits.ReadTimeout,
		WriteTimeout:           cfg.Limits.WriteTimeout,
		BackendTimeout:         cfg.Limits.BackendTimeout,
		VercelEnabled:          cfg.Vercel.Enabled,
		VercelAPIKey:           cfg.Vercel.APIKey,
	}
	d.thinkingProxy = proxy.NewThinkingProxy(cfg.Server.ProxyPort, cfg.Server.BackendPort, proxyCfg)

	// Create auth manager with configured auth directory
	authMgr := auth.NewManager(cfg.GetAuthDir())
	authMgr.SetOnAuthChange(d.onAuthChange)
	d.authMgr = authMgr

	// Create login manager
	d.loginMgr = auth.NewLoginManager()

	d.ipcServer = ipc.NewServer(d)

	return d
}

// NewWithDeps creates a daemon with injected dependencies for testing.
func NewWithDeps(cfg *config.Config, deps Deps) *Daemon {
	d := &Daemon{
		cfg:           cfg,
		procMgr:       deps.ProcessMgr,
		thinkingProxy: deps.Proxy,
		ipcServer:     deps.IPCServer,
		authMgr:       deps.AuthMgr,
		loginMgr:      deps.LoginMgr,
		shutdownCh:    make(chan struct{}),
	}

	// Set up callbacks if the dependencies support them
	if deps.ProcessMgr != nil {
		deps.ProcessMgr.SetOnStatusChange(d.onProcessStatusChange)
		deps.ProcessMgr.SetOnLogLine(d.onLogLine)
	}
	if deps.AuthMgr != nil {
		deps.AuthMgr.SetOnAuthChange(d.onAuthChange)
	}

	return d
}

// Run starts the daemon and blocks until shutdown.
func (d *Daemon) Run() error {
	// Check for existing instance
	if err := d.checkExistingInstance(); err != nil {
		return err
	}

	// Write PID file
	if err := d.writePIDFile(); err != nil {
		return err
	}
	defer d.removePIDFile()

	// Start the ThinkingProxy (HTTP proxy on port 8317) first. Failing here
	// exits non-zero so a service manager retries; a bind address such as a
	// Docker bridge IP may not exist yet right after boot.
	if err := d.thinkingProxy.Start(); err != nil {
		return fmt.Errorf("failed to start thinking proxy: %w", err)
	}
	defer d.thinkingProxy.Stop()

	d.mu.Lock()
	d.running = true
	d.startTime = time.Now()
	d.mu.Unlock()

	// Start IPC server
	if err := d.ipcServer.Start(); err != nil {
		return fmt.Errorf("failed to start IPC server: %w", err)
	}
	defer d.ipcServer.Stop()

	// Start auth manager (file watcher)
	if err := d.authMgr.Start(); err != nil {
		log.Printf("Warning: Failed to start auth manager: %v", err)
	}
	defer d.authMgr.Stop()

	// Start the proxy process (CLIProxyAPI)
	if err := d.procMgr.Start(); err != nil {
		log.Printf("Warning: Failed to start proxy process: %v", err)
		// Continue running - user can start manually
	}

	log.Printf("VibeConde daemon started (version %s)", Version)
	log.Printf("  ThinkingProxy: http://127.0.0.1:%d", d.cfg.Server.ProxyPort)
	log.Printf("  Backend: http://127.0.0.1:%d", d.cfg.Server.BackendPort)

	// Set up signal handling
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	// Main loop
	for {
		select {
		case sig := <-sigCh:
			switch sig {
			case syscall.SIGHUP:
				log.Println("Received SIGHUP, reloading config...")
				d.reloadConfig()
			case syscall.SIGINT, syscall.SIGTERM:
				log.Printf("Received %v, shutting down...", sig)
				d.shutdown()
				return nil
			}
		case <-d.shutdownCh:
			return nil
		}
	}
}

// HandleMethod implements ipc.Handler.
func (d *Daemon) HandleMethod(method string, params json.RawMessage) (interface{}, error) {
	switch method {
	case "status":
		return d.handleStatus()
	case "start":
		return d.handleStart()
	case "stop":
		return d.handleStop()
	case "logs":
		return d.handleLogs(params)
	case "accounts":
		return d.handleAccounts()
	case "login":
		return d.handleLogin(params)
	case "logout":
		return d.handleLogout(params)
	case "zai_add":
		return d.handleZAIAdd(params)
	case "zai_list":
		return d.handleZAIList()
	case "zai_remove":
		return d.handleZAIRemove(params)
	case "provider_list":
		return d.handleProviderList()
	case "provider_set":
		return d.handleProviderSet(params)
	case "provider_key_add":
		return d.handleProviderKeyAdd(params)
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

func (d *Daemon) handleStatus() (*ipc.StatusResult, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := &ipc.StatusResult{
		Running:     d.procMgr.IsRunning(),
		PID:         d.procMgr.PID(),
		ProxyPort:   d.cfg.Server.ProxyPort,
		BackendPort: d.cfg.Server.BackendPort,
		Version:     Version,
	}

	if result.Running {
		result.Uptime = int64(time.Since(d.startTime).Seconds())
	}

	return result, nil
}

func (d *Daemon) handleStart() (bool, error) {
	if d.procMgr.IsRunning() {
		return true, nil // Already running
	}

	if err := d.procMgr.Start(); err != nil {
		return false, err
	}

	return true, nil
}

func (d *Daemon) handleStop() (bool, error) {
	if !d.procMgr.IsRunning() {
		return true, nil // Already stopped
	}

	if err := d.procMgr.Stop(); err != nil {
		return false, err
	}

	return true, nil
}

func (d *Daemon) handleLogs(params json.RawMessage) (*ipc.LogsResult, error) {
	var p ipc.LogsParams
	if params != nil {
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, err
		}
	}

	lines := p.Lines
	if lines <= 0 {
		lines = 100
	}

	return &ipc.LogsResult{
		Lines: d.procMgr.Logs(lines),
	}, nil
}

func (d *Daemon) handleAccounts() (*ipc.AccountsResult, error) {
	allAccounts := d.authMgr.AllAccounts()

	result := &ipc.AccountsResult{
		Services:      make(map[string]*ipc.ServiceAccounts),
		TotalAccounts: d.authMgr.TotalAccounts(),
	}

	for svc, sa := range allAccounts {
		ipcAccounts := make([]*ipc.Account, 0, len(sa.Accounts))
		for _, acc := range sa.Accounts {
			ipcAcc := &ipc.Account{
				ID:       acc.ID,
				Email:    acc.Email,
				Login:    acc.Login,
				Type:     string(acc.Type),
				FilePath: acc.FilePath,
				IsActive: !acc.IsExpired(),
			}
			if acc.Expired != nil {
				ipcAcc.Expired = acc.Expired.Format("2006-01-02T15:04:05Z")
			}
			ipcAccounts = append(ipcAccounts, ipcAcc)
		}

		result.Services[string(svc)] = &ipc.ServiceAccounts{
			Type:         string(svc),
			DisplayName:  svc.DisplayName(),
			Accounts:     ipcAccounts,
			ActiveCount:  sa.ActiveCount(),
			ExpiredCount: sa.ExpiredCount(),
		}
	}

	return result, nil
}

func (d *Daemon) handleLogin(params json.RawMessage) (*ipc.LoginResult, error) {
	var p ipc.LoginParams
	if params != nil {
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
	}

	if p.Service == "" {
		return nil, fmt.Errorf("service is required")
	}

	svcType, ok := auth.ParseServiceType(p.Service)
	if !ok {
		return nil, fmt.Errorf("unknown service: %s", p.Service)
	}

	// Z.AI uses API key storage, not OAuth
	if svcType == auth.ServiceZAI {
		if p.APIKey == "" {
			return nil, fmt.Errorf("api_key is required for Z.AI login (use: vibeconde login zai --api-key <key>)")
		}
		path, err := auth.SaveZAIAPIKey(d.cfg.GetAuthDir(), p.APIKey)
		if err != nil {
			return &ipc.LoginResult{Success: false, Message: err.Error()}, nil
		}
		d.restartBackendForConfig()
		return &ipc.LoginResult{
			Success: true,
			Message: fmt.Sprintf("Z.AI API key saved (%s). Backend config refreshed.", filepath.Base(path)),
		}, nil
	}

	// Check if Qwen requires email
	if svcType == auth.ServiceQwen && p.Email == "" {
		return nil, fmt.Errorf("email is required for Qwen login")
	}

	result, err := d.loginMgr.StartLogin(auth.LoginOptions{
		Service: svcType,
		Email:   p.Email,
	})
	if err != nil {
		return &ipc.LoginResult{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &ipc.LoginResult{
		Success:    result.Success,
		Message:    result.Message,
		DeviceCode: result.DeviceCode,
	}, nil
}

func (d *Daemon) handleZAIAdd(params json.RawMessage) (*ipc.LoginResult, error) {
	var p ipc.ZAIAddParams
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, fmt.Errorf("invalid params: %w", err)
	}
	return d.handleLogin(mustMarshal(ipc.LoginParams{Service: "zai", APIKey: p.APIKey}))
}

func (d *Daemon) handleZAIList() (*ipc.ZAIListResult, error) {
	authDir := d.cfg.GetAuthDir()
	entries, err := os.ReadDir(authDir)
	if err != nil {
		if os.IsNotExist(err) {
			return &ipc.ZAIListResult{Keys: []ipc.ZAIKeyInfo{}}, nil
		}
		return nil, err
	}
	var keys []ipc.ZAIKeyInfo
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, "zai-") || !strings.HasSuffix(name, ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(authDir, name))
		if err != nil {
			continue
		}
		var payload struct {
			Email string `json:"email"`
		}
		_ = json.Unmarshal(data, &payload)
		keys = append(keys, ipc.ZAIKeyInfo{ID: name, Email: payload.Email})
	}
	return &ipc.ZAIListResult{Keys: keys}, nil
}

func (d *Daemon) handleZAIRemove(params json.RawMessage) (bool, error) {
	var p ipc.ZAIRemoveParams
	if err := json.Unmarshal(params, &p); err != nil {
		return false, fmt.Errorf("invalid params: %w", err)
	}
	if p.Identifier == "" {
		return false, fmt.Errorf("identifier is required")
	}
	if err := auth.DeleteZAIAPIKey(d.cfg.GetAuthDir(), p.Identifier); err != nil {
		return false, err
	}
	d.restartBackendForConfig()
	return true, nil
}

func (d *Daemon) handleProviderList() (*ipc.ProviderListResult, error) {
	providers := map[string]bool{}
	for key := range config.OAuthProviderKeys {
		enabled := true
		if d.cfg.Providers.Enabled != nil {
			if v, ok := d.cfg.Providers.Enabled[key]; ok {
				enabled = v
			}
		}
		providers[key] = enabled
	}
	// Include managed Z.AI
	zaiEnabled := true
	if d.cfg.Providers.Enabled != nil {
		if v, ok := d.cfg.Providers.Enabled[config.ManagedZAIProviderName]; ok {
			zaiEnabled = v
		}
	}
	providers[config.ManagedZAIProviderName] = zaiEnabled
	return &ipc.ProviderListResult{Providers: providers}, nil
}

func (d *Daemon) handleProviderSet(params json.RawMessage) (bool, error) {
	var p ipc.ProviderSetParams
	if err := json.Unmarshal(params, &p); err != nil {
		return false, fmt.Errorf("invalid params: %w", err)
	}
	if p.Provider == "" {
		return false, fmt.Errorf("provider is required")
	}
	if d.cfg.Providers.Enabled == nil {
		d.cfg.Providers.Enabled = map[string]bool{}
	}
	d.cfg.Providers.Enabled[p.Provider] = p.Enabled
	if err := d.cfg.Save(); err != nil {
		return false, err
	}
	d.restartBackendForConfig()
	return true, nil
}

func (d *Daemon) handleProviderKeyAdd(params json.RawMessage) (*ipc.LoginResult, error) {
	var p ipc.ProviderKeyAddParams
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, fmt.Errorf("invalid params: %w", err)
	}
	cred, err := auth.SaveCustomProviderCredential(d.cfg.GetAuthDir(), p.ProviderID, p.APIKey, p.Label)
	if err != nil {
		return &ipc.LoginResult{Success: false, Message: err.Error()}, nil
	}
	d.restartBackendForConfig()
	return &ipc.LoginResult{
		Success: true,
		Message: fmt.Sprintf("Saved API key for provider %s (%s)", cred.ProviderID, filepath.Base(cred.FilePath)),
	}, nil
}

func (d *Daemon) restartBackendForConfig() {
	if !d.procMgr.IsRunning() {
		return
	}
	log.Printf("Refreshing backend config (restarting CLIProxyAPI)...")
	_ = d.procMgr.Stop()
	if err := d.procMgr.Start(); err != nil {
		log.Printf("Warning: failed to restart backend after config change: %v", err)
	}
}

func mustMarshal(v interface{}) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return data
}

func (d *Daemon) handleLogout(params json.RawMessage) (bool, error) {
	var p ipc.LogoutParams
	if params != nil {
		if err := json.Unmarshal(params, &p); err != nil {
			return false, fmt.Errorf("invalid params: %w", err)
		}
	}

	if p.Service == "" {
		return false, fmt.Errorf("service is required")
	}

	svcType, ok := auth.ParseServiceType(p.Service)
	if !ok {
		return false, fmt.Errorf("unknown service: %s", p.Service)
	}

	if p.AccountID == "" {
		return false, fmt.Errorf("account_id is required")
	}

	if err := d.authMgr.DeleteAccountByEmail(svcType, p.AccountID); err != nil {
		return false, fmt.Errorf("failed to delete account: %w", err)
	}

	return true, nil
}

func (d *Daemon) onProcessStatusChange(running bool) {
	notif, err := ipc.NewNotification("status_changed", &ipc.StatusChangedParams{
		Running: running,
		PID:     d.procMgr.PID(),
	})
	if err == nil {
		d.ipcServer.Broadcast(notif)
	}
}

func (d *Daemon) onLogLine(line string) {
	notif, err := ipc.NewNotification("log_entry", &ipc.LogEntryParams{
		Line: line,
	})
	if err == nil {
		d.ipcServer.Broadcast(notif)
	}
}

func (d *Daemon) onAuthChange() {
	notif, err := ipc.NewNotification("auth_changed", &ipc.AuthChangedParams{
		TotalAccounts: d.authMgr.TotalAccounts(),
	})
	if err == nil {
		d.ipcServer.Broadcast(notif)
	}
}

func (d *Daemon) checkExistingInstance() error {
	pidFile := config.PIDFile()
	data, err := os.ReadFile(pidFile)
	if os.IsNotExist(err) {
		return nil // No existing instance
	}
	if err != nil {
		return fmt.Errorf("failed to read PID file: %w", err)
	}

	pid, err := strconv.Atoi(string(data))
	if err != nil {
		// Invalid PID file, remove it
		os.Remove(pidFile)
		return nil
	}

	// Check if process is still running
	proc, err := os.FindProcess(pid)
	if err != nil {
		os.Remove(pidFile)
		return nil
	}

	// On Unix, FindProcess always succeeds. Check if process exists by sending signal 0.
	if err := proc.Signal(syscall.Signal(0)); err != nil {
		// Process doesn't exist
		os.Remove(pidFile)
		return nil
	}

	return fmt.Errorf("daemon already running (PID %d)", pid)
}

func (d *Daemon) writePIDFile() error {
	if err := config.EnsureDir(config.RuntimePath()); err != nil {
		return fmt.Errorf("failed to create runtime directory: %w", err)
	}

	pidFile := config.PIDFile()
	pid := os.Getpid()

	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(pid)), 0644); err != nil {
		return fmt.Errorf("failed to write PID file: %w", err)
	}

	return nil
}

func (d *Daemon) removePIDFile() {
	os.Remove(config.PIDFile())
}

// reloadConfig reloads the configuration file.
// NOTE: This only updates the in-memory config reference. Changes to the following
// settings require a full daemon restart to take effect:
//   - Server ports (proxy_port, backend_port)
//   - Bind address
//   - Proxy limits (timeouts, body size)
//   - Amp settings (enabled, upstream_url, restrict_to_localhost)
//   - Auth directory
//
// The following may take effect on next use without restart:
//   - Thinking token caps and headroom settings (applied per-request)
//   - Logging level (if wired up)
func (d *Daemon) reloadConfig() {
	newCfg, err := config.Load()
	if err != nil {
		log.Printf("Failed to reload config: %v", err)
		return
	}

	d.mu.Lock()
	d.cfg = newCfg
	d.mu.Unlock()

	log.Println("Config reloaded (note: port/bind/limit changes require restart)")
}

func (d *Daemon) shutdown() {
	d.mu.Lock()
	if !d.running {
		d.mu.Unlock()
		return
	}
	d.running = false
	d.mu.Unlock()

	// An orphaned login would keep holding its callback port
	d.loginMgr.CancelLogin()

	// Stop the ThinkingProxy
	d.thinkingProxy.Stop()

	// Stop the proxy process
	if err := d.procMgr.Stop(); err != nil {
		log.Printf("Error stopping proxy: %v", err)
	}

	close(d.shutdownCh)
}
