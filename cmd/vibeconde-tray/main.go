//go:build cgo

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/gen2brain/beeep"
	"github.com/getlantern/systray"

	"github.com/Darknight92228/vibeconde/internal/ipc"
)

var (
	version = "dev"
)

// TrayApp represents the system tray application.
type TrayApp struct {
	mu sync.RWMutex

	// Menu items
	mStatus     *systray.MenuItem
	mStartStop  *systray.MenuItem
	mAccounts   *systray.MenuItem
	mAddAccount *systray.MenuItem
	mCopyURL    *systray.MenuItem
	mOpenLogs   *systray.MenuItem
	mQuit       *systray.MenuItem

	// Account submenus
	accountMenus map[string]*systray.MenuItem

	// State
	proxyRunning bool
	daemonOnline bool
	client       *ipc.Client

	// Shutdown
	done chan struct{}
}

func main() {
	systray.Run(onReady, onExit)
}

func onReady() {
	app := &TrayApp{
		accountMenus: make(map[string]*systray.MenuItem),
		done:         make(chan struct{}),
	}

	// Set up the tray icon
	systray.SetIcon(getIcon(false))
	systray.SetTitle("VibeConde")
	systray.SetTooltip(fmt.Sprintf("VibeConde %s - AI Service Proxy", version))

	// Create menu items
	app.mStatus = systray.AddMenuItem("Status: Connecting...", "Current status")
	app.mStatus.Disable()

	app.mStartStop = systray.AddMenuItem("Start Proxy", "Start or stop the proxy")

	systray.AddSeparator()

	app.mAccounts = systray.AddMenuItem("Accounts", "Manage accounts")
	app.mAddAccount = systray.AddMenuItem("Add Account...", "Login to a service")

	systray.AddSeparator()

	app.mCopyURL = systray.AddMenuItem("Copy Proxy URL", "Copy http://127.0.0.1:8317 to clipboard")
	app.mOpenLogs = systray.AddMenuItem("View Logs", "Open log viewer")

	systray.AddSeparator()

	app.mQuit = systray.AddMenuItem("Quit", "Quit VibeConde")

	// Start the main loop
	go app.run()
}

func onExit() {
	// Cleanup
}

func (app *TrayApp) run() {
	// Try to connect to daemon
	app.connectToDaemon()

	// Start periodic status check
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-app.done:
			return

		case <-ticker.C:
			app.refreshStatus()

		case <-app.mStartStop.ClickedCh:
			app.toggleProxy()

		case <-app.mAddAccount.ClickedCh:
			app.showAddAccountMenu()

		case <-app.mCopyURL.ClickedCh:
			app.copyProxyURL()

		case <-app.mOpenLogs.ClickedCh:
			app.openLogs()

		case <-app.mQuit.ClickedCh:
			app.quit()
			return
		}
	}
}

func (app *TrayApp) connectToDaemon() {
	client, err := ipc.Connect()
	if err != nil {
		app.mu.Lock()
		app.daemonOnline = false
		app.client = nil
		app.mu.Unlock()
		app.updateUI()

		// Try to start daemon
		go app.tryStartDaemon()
		return
	}

	app.mu.Lock()
	app.client = client
	app.daemonOnline = true
	app.mu.Unlock()

	// Start listening for notifications
	go app.listenNotifications()

	// Initial status refresh
	app.refreshStatus()
}

func (app *TrayApp) tryStartDaemon() {
	// Try systemd first
	cmd := exec.Command("systemctl", "--user", "start", "vibeconde")
	if err := cmd.Run(); err == nil {
		time.Sleep(2 * time.Second)
		app.connectToDaemon()
		return
	}

	// Try direct start
	daemonPath, err := exec.LookPath("vibeconded")
	if err != nil {
		// Try common locations
		paths := []string{
			"/usr/local/bin/vibeconded",
			"/usr/bin/vibeconded",
			os.ExpandEnv("$HOME/.local/bin/vibeconded"),
		}
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				daemonPath = p
				break
			}
		}
	}

	if daemonPath == "" {
		app.notify("VibeConde", "Daemon not found. Please install vibeconded.")
		return
	}

	cmd = exec.Command(daemonPath)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		app.notify("VibeConde", fmt.Sprintf("Failed to start daemon: %v", err))
		return
	}
	cmd.Process.Release()

	time.Sleep(2 * time.Second)
	app.connectToDaemon()
}

func (app *TrayApp) listenNotifications() {
	app.mu.RLock()
	client := app.client
	app.mu.RUnlock()

	if client == nil {
		return
	}

	notifications := client.Notifications()
	for notif := range notifications {
		switch notif.Method {
		case "status_changed":
			var params ipc.StatusChangedParams
			if err := json.Unmarshal(notif.Params, &params); err == nil {
				app.mu.Lock()
				app.proxyRunning = params.Running
				app.mu.Unlock()
				app.updateUI()

				if params.Running {
					app.notify("VibeConde", "Proxy started")
				} else {
					app.notify("VibeConde", "Proxy stopped")
				}
			}

		case "auth_changed":
			app.refreshAccounts()
		}
	}

	// Connection closed, try to reconnect
	app.mu.Lock()
	app.daemonOnline = false
	app.client = nil
	app.mu.Unlock()
	app.updateUI()

	time.Sleep(2 * time.Second)
	app.connectToDaemon()
}

func (app *TrayApp) refreshStatus() {
	app.mu.RLock()
	client := app.client
	app.mu.RUnlock()

	if client == nil {
		app.connectToDaemon()
		return
	}

	var result ipc.StatusResult
	if err := client.Call("status", nil, &result); err != nil {
		app.mu.Lock()
		app.daemonOnline = false
		app.client.Close()
		app.client = nil
		app.mu.Unlock()
		app.updateUI()
		return
	}

	app.mu.Lock()
	app.daemonOnline = true
	app.proxyRunning = result.Running
	app.mu.Unlock()

	app.updateUI()
	app.refreshAccounts()
}

func (app *TrayApp) refreshAccounts() {
	app.mu.RLock()
	client := app.client
	app.mu.RUnlock()

	if client == nil {
		return
	}

	var result ipc.AccountsResult
	if err := client.Call("accounts", nil, &result); err != nil {
		return
	}

	// Update accounts menu
	app.updateAccountsMenu(result)
}

func (app *TrayApp) updateAccountsMenu(accounts ipc.AccountsResult) {
	// For now, just update the tooltip with account count
	if accounts.TotalAccounts == 0 {
		app.mAccounts.SetTitle("Accounts (none)")
	} else {
		app.mAccounts.SetTitle(fmt.Sprintf("Accounts (%d)", accounts.TotalAccounts))
	}
}

func (app *TrayApp) updateUI() {
	app.mu.RLock()
	daemonOnline := app.daemonOnline
	proxyRunning := app.proxyRunning
	app.mu.RUnlock()

	if !daemonOnline {
		systray.SetIcon(getIcon(false))
		systray.SetTooltip("VibeConde - Daemon offline")
		app.mStatus.SetTitle("Status: Daemon offline")
		app.mStartStop.SetTitle("Start Daemon")
		app.mStartStop.Enable()
		return
	}

	if proxyRunning {
		systray.SetIcon(getIcon(true))
		systray.SetTooltip("VibeConde - Running")
		app.mStatus.SetTitle("Status: Running")
		app.mStartStop.SetTitle("Stop Proxy")
	} else {
		systray.SetIcon(getIcon(false))
		systray.SetTooltip("VibeConde - Stopped")
		app.mStatus.SetTitle("Status: Stopped")
		app.mStartStop.SetTitle("Start Proxy")
	}
	app.mStartStop.Enable()
}

func (app *TrayApp) toggleProxy() {
	app.mu.RLock()
	client := app.client
	daemonOnline := app.daemonOnline
	proxyRunning := app.proxyRunning
	app.mu.RUnlock()

	if !daemonOnline {
		go app.tryStartDaemon()
		return
	}

	if client == nil {
		return
	}

	var result bool
	var err error

	if proxyRunning {
		err = client.Call("stop", nil, &result)
	} else {
		err = client.Call("start", nil, &result)
	}

	if err != nil {
		app.notify("VibeConde", fmt.Sprintf("Error: %v", err))
	}
}

func (app *TrayApp) showAddAccountMenu() {
	// Launch terminal with login command selection
	services := []string{"claude", "codex", "copilot", "gemini", "kimi", "qwen", "antigravity", "xai", "meta", "zai"}

	// Use zenity or kdialog if available for a simple selection
	if path, err := exec.LookPath("zenity"); err == nil {
		cmd := exec.Command(path, "--list", "--title=Add Account",
			"--text=Select a service to login:",
			"--column=Service", "--column=Description",
			"claude", "Claude Code",
			"codex", "Codex",
			"copilot", "GitHub Copilot",
			"gemini", "Google Gemini",
			"kimi", "Kimi",
			"qwen", "Qwen",
			"antigravity", "Antigravity",
			"xai", "xAI / Grok CLI",
			"meta", "Meta / Muse Spark",
			"zai", "Z.AI GLM")
		output, err := cmd.Output()
		if err == nil {
			service := strings.TrimSpace(string(output))
			if service != "" {
				go app.startLogin(service)
			}
		}
		return
	}

	// Fallback: show notification with instructions
	app.notify("Add Account",
		fmt.Sprintf("Run in terminal:\nvibeconde login <service>\n\nServices: %s",
			strings.Join(services, ", ")))
}

func (app *TrayApp) startLogin(service string) {
	app.mu.RLock()
	client := app.client
	app.mu.RUnlock()

	if client == nil {
		app.notify("VibeConde", "Daemon not connected")
		return
	}

	params := ipc.LoginParams{Service: service}
	var result ipc.LoginResult
	if err := client.Call("login", params, &result); err != nil {
		app.notify("Login Error", err.Error())
		return
	}

	if result.Success {
		app.notify("Login Started", result.Message)
	} else {
		app.notify("Login Failed", result.Message)
	}
}

func (app *TrayApp) copyProxyURL() {
	url := "http://127.0.0.1:8317"
	if err := copyToClipboard(url); err != nil {
		app.notify("VibeConde", fmt.Sprintf("Failed to copy: %v", err))
		return
	}
	app.notify("VibeConde", "Proxy URL copied to clipboard")
}

func (app *TrayApp) openLogs() {
	// Try to open a terminal with logs
	terminals := []struct {
		name string
		args []string
	}{
		{"gnome-terminal", []string{"--", "vibeconde", "logs", "-f"}},
		{"konsole", []string{"-e", "vibeconde", "logs", "-f"}},
		{"xfce4-terminal", []string{"-e", "vibeconde logs -f"}},
		{"xterm", []string{"-e", "vibeconde", "logs", "-f"}},
	}

	for _, t := range terminals {
		if path, err := exec.LookPath(t.name); err == nil {
			cmd := exec.Command(path, t.args...)
			cmd.Start()
			return
		}
	}

	app.notify("VibeConde", "No terminal found. Run: vibeconde logs -f")
}

func (app *TrayApp) quit() {
	app.mu.Lock()
	if app.client != nil {
		app.client.Close()
	}
	close(app.done)
	app.mu.Unlock()

	systray.Quit()
}

func (app *TrayApp) notify(title, message string) {
	if err := beeep.Notify(title, message, ""); err != nil {
		log.Printf("Notification error: %v", err)
	}
}

func copyToClipboard(text string) error {
	// Try xclip
	if path, err := exec.LookPath("xclip"); err == nil {
		cmd := exec.Command(path, "-selection", "clipboard")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}

	// Try wl-copy
	if path, err := exec.LookPath("wl-copy"); err == nil {
		cmd := exec.Command(path)
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}

	// Try xsel
	if path, err := exec.LookPath("xsel"); err == nil {
		cmd := exec.Command(path, "--clipboard", "--input")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}

	return fmt.Errorf("no clipboard utility found")
}

// getIcon returns the tray icon based on status.
// For now, return a simple colored icon.
func getIcon(active bool) []byte {
	// Simple 16x16 ICO-like PNG
	// Active = green, Inactive = gray
	if active {
		return greenIcon
	}
	return grayIcon
}

// Simple 16x16 PNG icons (base64 would be better, but inline bytes work)
var greenIcon = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
	0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x10, 0x00, 0x00, 0x00, 0x10,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0xf3, 0xff, 0x61, 0x00, 0x00, 0x00,
	0x4a, 0x49, 0x44, 0x41, 0x54, 0x38, 0x8d, 0x63, 0x54, 0x59, 0xb0, 0xe0,
	0x3f, 0x03, 0x03, 0xc3, 0x7f, 0x06, 0x22, 0x00, 0x23, 0x23, 0x03, 0x31,
	0x9a, 0x49, 0xd2, 0x4c, 0xb2, 0x66, 0x86, 0x21, 0x68, 0x00, 0x31, 0x00,
	0x23, 0xb1, 0x9a, 0x19, 0x87, 0x88, 0x01, 0xa3, 0xc9, 0x80, 0x01, 0x64,
	0x19, 0x30, 0x9a, 0x18, 0x86, 0x70, 0x00, 0x19, 0x30, 0x0e, 0x1e, 0x17,
	0x90, 0x13, 0x26, 0x8a, 0x03, 0x00, 0x3c, 0xe3, 0x1c, 0xc1, 0xde, 0x77,
	0x90, 0x40, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae, 0x42,
	0x60, 0x82,
}

var grayIcon = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
	0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x10, 0x00, 0x00, 0x00, 0x10,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0xf3, 0xff, 0x61, 0x00, 0x00, 0x00,
	0x3b, 0x49, 0x44, 0x41, 0x54, 0x38, 0x8d, 0x63, 0x60, 0x60, 0x60, 0xf8,
	0xcf, 0xc0, 0xc0, 0xf0, 0x9f, 0x81, 0x08, 0xc0, 0xc8, 0xc8, 0x40, 0x8c,
	0x66, 0x92, 0x35, 0x93, 0xac, 0x99, 0x61, 0x08, 0x1a, 0x40, 0x0c, 0xc0,
	0x48, 0xac, 0x66, 0xc6, 0x21, 0x62, 0xc0, 0x68, 0x32, 0x60, 0x00, 0x59,
	0x06, 0x8c, 0x26, 0x86, 0x21, 0x1c, 0x40, 0x06, 0x00, 0x53, 0x20, 0x0d,
	0x01, 0x30, 0x93, 0x98, 0xbe, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
	0x44, 0xae, 0x42, 0x60, 0x82,
}
