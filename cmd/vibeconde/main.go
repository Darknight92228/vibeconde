package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/Darknight92228/vibeconde/internal/config"
	"github.com/Darknight92228/vibeconde/internal/ipc"
	"github.com/spf13/cobra"
)

var (
	version = "dev"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "vibeconde",
		Short: "VibeConde CLI - Control the VibeConde daemon",
		Long:  `VibeConde is a proxy server for AI services like Claude, ChatGPT, Gemini, and more.`,
	}

	rootCmd.AddCommand(
		startCmd(),
		stopCmd(),
		statusCmd(),
		logsCmd(),
		accountsCmd(),
		loginCmd(),
		logoutCmd(),
		providerCmd(),
		zaiCmd(),
		versionCmd(),
	)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func startCmd() *cobra.Command {
	var foreground bool

	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start the VibeConde daemon",
		RunE: func(cmd *cobra.Command, args []string) error {
			if foreground {
				return startForeground()
			}
			return startDaemon()
		},
	}

	cmd.Flags().BoolVarP(&foreground, "foreground", "f", false, "Run in foreground (don't daemonize)")

	return cmd
}

func stopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop the proxy (the daemon keeps running)",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := ipc.Connect()
			if err != nil {
				// Try to kill any running daemon by PID file
				return stopByPID()
			}
			defer client.Close()

			var result bool
			if err := client.Call("stop", nil, &result); err != nil {
				return fmt.Errorf("failed to stop daemon: %w", err)
			}

			fmt.Println("Proxy stopped (the daemon keeps running)")
			return nil
		},
	}
}

func statusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show daemon status",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := ipc.Connect()
			if err != nil {
				fmt.Println("Status: Not running")
				fmt.Printf("  (Could not connect to daemon: %v)\n", err)
				return nil
			}
			defer client.Close()

			var result ipc.StatusResult
			if err := client.Call("status", nil, &result); err != nil {
				return fmt.Errorf("failed to get status: %w", err)
			}

			if result.Running {
				fmt.Println("Status: Running")
				fmt.Printf("  PID: %d\n", result.PID)
				fmt.Printf("  Proxy Port: %d\n", result.ProxyPort)
				fmt.Printf("  Backend Port: %d\n", result.BackendPort)
				fmt.Printf("  Uptime: %s\n", formatDuration(time.Duration(result.Uptime)*time.Second))
				fmt.Printf("  Version: %s\n", result.Version)
			} else {
				fmt.Println("Status: Stopped (daemon running but proxy not started)")
			}

			return nil
		},
	}
}

func logsCmd() *cobra.Command {
	var follow bool
	var lines int

	cmd := &cobra.Command{
		Use:   "logs",
		Short: "View daemon logs",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := ipc.Connect()
			if err != nil {
				return fmt.Errorf("failed to connect to daemon: %w", err)
			}
			defer client.Close()

			// Get initial logs
			var result ipc.LogsResult
			params := ipc.LogsParams{Lines: lines}
			if err := client.Call("logs", params, &result); err != nil {
				return fmt.Errorf("failed to get logs: %w", err)
			}

			for _, line := range result.Lines {
				fmt.Println(line)
			}

			if !follow {
				return nil
			}

			// Follow mode - subscribe to log entries
			fmt.Println("--- Following logs (Ctrl+C to stop) ---")
			notifications := client.Notifications()
			for notif := range notifications {
				if notif.Method == "log_entry" {
					var params ipc.LogEntryParams
					if err := json.Unmarshal(notif.Params, &params); err == nil {
						fmt.Println(params.Line)
					}
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "Follow log output")
	cmd.Flags().IntVarP(&lines, "lines", "n", 50, "Number of lines to show")

	return cmd
}

func accountsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "accounts",
		Short: "List authenticated accounts",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := ipc.Connect()
			if err != nil {
				return fmt.Errorf("failed to connect to daemon: %w", err)
			}
			defer client.Close()

			var result ipc.AccountsResult
			if err := client.Call("accounts", nil, &result); err != nil {
				return fmt.Errorf("failed to get accounts: %w", err)
			}

			if result.TotalAccounts == 0 {
				fmt.Println("No authenticated accounts")
				fmt.Println("\nUse 'vibeconde login <service>' to add an account")
				fmt.Println("Available services: claude, codex, copilot, gemini, kimi, qwen, antigravity, xai, meta, zai")
				return nil
			}

			fmt.Printf("Authenticated Accounts (%d total)\n", result.TotalAccounts)
			fmt.Println(strings.Repeat("-", 50))

			for _, svc := range []string{"claude", "codex", "github-copilot", "gemini", "kimi", "qwen", "antigravity", "xai", "meta", "zai"} {
				sa, ok := result.Services[svc]
				if !ok || len(sa.Accounts) == 0 {
					continue
				}

				fmt.Printf("\n%s:\n", sa.DisplayName)
				for _, acc := range sa.Accounts {
					status := "active"
					if !acc.IsActive {
						status = "expired"
					}
					name := acc.Email
					if name == "" {
						name = acc.Login
					}
					if name == "" {
						name = acc.ID
					}
					fmt.Printf("  - %s (%s)\n", name, status)
				}
			}

			return nil
		},
	}
}

func loginCmd() *cobra.Command {
	var email string
	var apiKey string

	cmd := &cobra.Command{
		Use:   "login <service>",
		Short: "Login to a service",
		Long: `Login to an AI service. Available services:
  claude      - Claude Code (OAuth)
  codex       - Codex (OAuth)
  copilot     - GitHub Copilot (device code)
  gemini      - Google Gemini (OAuth)
  kimi        - Kimi (OAuth)
  qwen        - Qwen (requires --email)
  antigravity - Antigravity (OAuth)
  xai         - xAI / Grok CLI (OAuth device flow; aliases: grok, xcli)
  meta        - Meta / Muse Spark (OAuth; aliases: muse, muse-code, muse-spark)
  zai         - Z.AI GLM (requires --api-key)`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			service := strings.ToLower(args[0])

			validServices := map[string]bool{
				"claude": true, "codex": true, "copilot": true,
				"gemini": true, "kimi": true, "qwen": true,
				"antigravity": true, "xai": true, "grok": true,
				"xcli": true, "x-cli": true, "grok-cli": true,
				"meta": true, "muse": true, "muse-code": true, "muse-spark": true,
				"zai": true, "glm": true,
			}
			if !validServices[service] {
				return fmt.Errorf("unknown service: %s\nAvailable: claude, codex, copilot, gemini, kimi, qwen, antigravity, xai, meta, zai", service)
			}

			if service == "qwen" && email == "" {
				return fmt.Errorf("qwen login requires --email flag")
			}
			if (service == "zai" || service == "glm") && apiKey == "" {
				return fmt.Errorf("z.ai login requires --api-key flag")
			}

			client, err := ipc.Connect()
			if err != nil {
				return fmt.Errorf("failed to connect to daemon: %w", err)
			}
			defer client.Close()

			params := ipc.LoginParams{
				Service: service,
				Email:   email,
				APIKey:  apiKey,
			}

			var result ipc.LoginResult
			if err := client.Call("login", params, &result); err != nil {
				return fmt.Errorf("login failed: %w", err)
			}

			if !result.Success {
				return fmt.Errorf("login failed: %s", result.Message)
			}

			fmt.Println(result.Message)
			return nil
		},
	}

	cmd.Flags().StringVarP(&email, "email", "e", "", "Email address (required for Qwen)")
	cmd.Flags().StringVar(&apiKey, "api-key", "", "API key (required for Z.AI)")

	return cmd
}

func logoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout <service> [account]",
		Short: "Logout from a service",
		Long: `Logout from an AI service by removing the auth file.
If multiple accounts exist, specify the account email/ID.`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			service := strings.ToLower(args[0])

			validServices := map[string]bool{
				"claude": true, "codex": true, "copilot": true,
				"gemini": true, "kimi": true, "qwen": true,
				"antigravity": true, "xai": true, "grok": true,
				"xcli": true, "x-cli": true, "grok-cli": true,
				"meta": true, "muse": true, "muse-code": true, "muse-spark": true,
				"zai": true,
			}
			if !validServices[service] {
				return fmt.Errorf("unknown service: %s", service)
			}

			client, err := ipc.Connect()
			if err != nil {
				return fmt.Errorf("failed to connect to daemon: %w", err)
			}
			defer client.Close()

			// If no account specified, list accounts and ask which one
			var accountID string
			if len(args) < 2 {
				// Get accounts to find the one to delete
				var accountsResult ipc.AccountsResult
				if err := client.Call("accounts", nil, &accountsResult); err != nil {
					return fmt.Errorf("failed to get accounts: %w", err)
				}

				svcKey := service
				if service == "copilot" {
					svcKey = "github-copilot"
				}
				if service == "grok" || service == "xcli" || service == "x-cli" || service == "grok-cli" {
					svcKey = "xai"
				}
				if service == "muse" || service == "muse-code" || service == "muse-spark" {
					svcKey = "meta"
				}

				sa, ok := accountsResult.Services[svcKey]
				if !ok || len(sa.Accounts) == 0 {
					return fmt.Errorf("no accounts found for %s", service)
				}

				if len(sa.Accounts) == 1 {
					accountID = sa.Accounts[0].ID
				} else {
					fmt.Printf("Multiple accounts for %s:\n", service)
					for i, acc := range sa.Accounts {
						name := acc.Email
						if name == "" {
							name = acc.Login
						}
						if name == "" {
							name = acc.ID
						}
						fmt.Printf("  %d. %s\n", i+1, name)
					}
					return fmt.Errorf("please specify which account to logout: vibeconde logout %s <account>", service)
				}
			} else {
				accountID = args[1]
			}

			params := ipc.LogoutParams{
				Service:   service,
				AccountID: accountID,
			}

			var result bool
			if err := client.Call("logout", params, &result); err != nil {
				return fmt.Errorf("logout failed: %w", err)
			}

			fmt.Printf("Logged out from %s\n", service)
			return nil
		},
	}
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("vibeconde version %s\n", version)
		},
	}
}

func providerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "provider",
		Short: "Manage provider enable/disable state and custom provider keys",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List providers and whether they are enabled",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := ipc.Connect()
			if err != nil {
				return fmt.Errorf("failed to connect to daemon: %w", err)
			}
			defer client.Close()

			var result ipc.ProviderListResult
			if err := client.Call("provider_list", nil, &result); err != nil {
				return err
			}
			fmt.Println("Providers:")
			for name, enabled := range result.Providers {
				state := "enabled"
				if !enabled {
					state = "disabled"
				}
				fmt.Printf("  %-16s %s\n", name, state)
			}
			return nil
		},
	}

	enableCmd := &cobra.Command{
		Use:   "enable <provider>",
		Short: "Enable a provider (claude, codex, gemini, kimi, qwen, github-copilot, antigravity, xai, meta, zai, or custom id)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return setProviderEnabled(args[0], true)
		},
	}

	disableCmd := &cobra.Command{
		Use:   "disable <provider>",
		Short: "Disable a provider via oauth-excluded-models / config composition",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return setProviderEnabled(args[0], false)
		},
	}

	var keyLabel string
	keyAddCmd := &cobra.Command{
		Use:   "key-add <provider-id> <api-key>",
		Short: "Add an API key for a custom openai-compatibility provider",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := ipc.Connect()
			if err != nil {
				return fmt.Errorf("failed to connect to daemon: %w", err)
			}
			defer client.Close()

			params := ipc.ProviderKeyAddParams{
				ProviderID: args[0],
				APIKey:     args[1],
				Label:      keyLabel,
			}
			var result ipc.LoginResult
			if err := client.Call("provider_key_add", params, &result); err != nil {
				return err
			}
			if !result.Success {
				return fmt.Errorf("%s", result.Message)
			}
			fmt.Println(result.Message)
			return nil
		},
	}
	keyAddCmd.Flags().StringVar(&keyLabel, "label", "", "Optional label for the key")

	cmd.AddCommand(listCmd, enableCmd, disableCmd, keyAddCmd)
	return cmd
}

func setProviderEnabled(provider string, enabled bool) error {
	client, err := ipc.Connect()
	if err != nil {
		return fmt.Errorf("failed to connect to daemon: %w", err)
	}
	defer client.Close()

	params := ipc.ProviderSetParams{Provider: provider, Enabled: enabled}
	var result bool
	if err := client.Call("provider_set", params, &result); err != nil {
		return err
	}
	state := "enabled"
	if !enabled {
		state = "disabled"
	}
	fmt.Printf("Provider %s %s\n", provider, state)
	return nil
}

func zaiCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "zai",
		Short: "Manage Z.AI GLM API keys",
	}

	addCmd := &cobra.Command{
		Use:   "add <api-key>",
		Short: "Add a Z.AI API key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := ipc.Connect()
			if err != nil {
				return fmt.Errorf("failed to connect to daemon: %w", err)
			}
			defer client.Close()

			var result ipc.LoginResult
			if err := client.Call("zai_add", ipc.ZAIAddParams{APIKey: args[0]}, &result); err != nil {
				return err
			}
			if !result.Success {
				return fmt.Errorf("%s", result.Message)
			}
			fmt.Println(result.Message)
			return nil
		},
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List stored Z.AI API keys (masked)",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := ipc.Connect()
			if err != nil {
				return fmt.Errorf("failed to connect to daemon: %w", err)
			}
			defer client.Close()

			var result ipc.ZAIListResult
			if err := client.Call("zai_list", nil, &result); err != nil {
				return err
			}
			if len(result.Keys) == 0 {
				fmt.Println("No Z.AI API keys stored")
				return nil
			}
			for _, key := range result.Keys {
				fmt.Printf("  %s  %s\n", key.ID, key.Email)
			}
			return nil
		},
	}

	removeCmd := &cobra.Command{
		Use:   "remove <id-or-masked-email>",
		Short: "Remove a Z.AI API key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := ipc.Connect()
			if err != nil {
				return fmt.Errorf("failed to connect to daemon: %w", err)
			}
			defer client.Close()

			var result bool
			if err := client.Call("zai_remove", ipc.ZAIRemoveParams{Identifier: args[0]}, &result); err != nil {
				return err
			}
			fmt.Println("Removed Z.AI API key")
			return nil
		},
	}

	cmd.AddCommand(addCmd, listCmd, removeCmd)
	return cmd
}

func startDaemon() error {
	// Check if daemon is already running
	client, err := ipc.Connect()
	if err == nil {
		// Daemon is running, check if proxy is running
		var status ipc.StatusResult
		if err := client.Call("status", nil, &status); err != nil {
			client.Close()
			return fmt.Errorf("failed to get status: %w", err)
		}

		if status.Running {
			client.Close()
			fmt.Println("Daemon and proxy are already running")
			return nil
		}

		// Proxy is not running, start it
		var result bool
		if err := client.Call("start", nil, &result); err != nil {
			client.Close()
			return fmt.Errorf("failed to start proxy: %w", err)
		}
		client.Close()
		fmt.Println("Proxy started")
		return nil
	}

	// Try to start via systemd first
	if isSystemdAvailable() {
		cmd := exec.Command("systemctl", "--user", "start", "vibeconde")
		if err := cmd.Run(); err == nil {
			fmt.Println("Started vibeconde via systemd")
			return nil
		}
	}

	// Fall back to direct start
	daemonPath, err := exec.LookPath("vibeconded")
	if err != nil {
		return fmt.Errorf("vibeconded not found in PATH")
	}

	cmd := exec.Command(daemonPath)
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start daemon: %w", err)
	}

	// Detach from parent
	if err := cmd.Process.Release(); err != nil {
		return fmt.Errorf("failed to detach daemon: %w", err)
	}

	// Wait a moment for daemon to start
	time.Sleep(500 * time.Millisecond)

	// Verify it started
	client, err = ipc.Connect()
	if err != nil {
		return fmt.Errorf("daemon failed to start")
	}
	client.Close()

	fmt.Println("Daemon started")
	return nil
}

func startForeground() error {
	daemonPath, err := exec.LookPath("vibeconded")
	if err != nil {
		return fmt.Errorf("vibeconded not found in PATH")
	}

	cmd := exec.Command(daemonPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	return cmd.Run()
}

func stopByPID() error {
	pidFile := config.PIDFile()
	data, err := os.ReadFile(pidFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("Daemon is not running")
			return nil
		}
		return fmt.Errorf("failed to read PID file: %w", err)
	}

	var pid int
	if _, err := fmt.Sscanf(string(data), "%d", &pid); err != nil {
		return fmt.Errorf("invalid PID file")
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		fmt.Println("Daemon is not running")
		os.Remove(pidFile)
		return nil
	}

	if err := proc.Signal(os.Interrupt); err != nil {
		fmt.Println("Daemon is not running")
		os.Remove(pidFile)
		return nil
	}

	fmt.Println("Sent stop signal to daemon")
	return nil
}

func isSystemdAvailable() bool {
	_, err := exec.LookPath("systemctl")
	if err != nil {
		return false
	}

	// Check if we're running under systemd
	cmd := exec.Command("systemctl", "--user", "is-system-running")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	state := strings.TrimSpace(string(output))
	return state == "running" || state == "degraded"
}

func formatDuration(d time.Duration) string {
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm %ds", days, hours, minutes, seconds)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}
