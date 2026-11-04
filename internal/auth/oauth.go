package auth

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Darknight92228/vibeconde/internal/config"
)

// LoginOptions contains options for the login flow.
type LoginOptions struct {
	Service ServiceType
	Email   string // Required for Qwen
}

// LoginResult contains the result of a login attempt.
type LoginResult struct {
	Success     bool
	Message     string
	DeviceCode  string // For Copilot
	InProgress  bool   // True if login is still in progress
}

// LoginManager handles OAuth login flows.
type LoginManager struct {
	mu            sync.Mutex
	activeProcess *exec.Cmd
	cancelFunc    context.CancelFunc
	exited        chan struct{} // closed once activeProcess has been reaped
}

// loginPromptTimeout bounds how long StartLogin waits for the backend to print
// the login URL. Device flows need a network round trip before they can print.
const loginPromptTimeout = 15 * time.Second

// NewLoginManager creates a new login manager.
func NewLoginManager() *LoginManager {
	return &LoginManager{}
}

// StartLogin initiates a login flow for the given service.
func (lm *LoginManager) StartLogin(opts LoginOptions) (*LoginResult, error) {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	// Cancel any existing login process and let it release its callback port
	if lm.cancelFunc != nil {
		lm.cancelFunc()
		<-lm.exited
		lm.activeProcess = nil
		lm.cancelFunc = nil
	}

	binaryPath := config.BinaryPath()
	if _, err := os.Stat(binaryPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("cli-proxy-api-plus binary not found")
	}

	configPath := lm.getConfigPath()

	// Refuse flows the bundled backend dropped, instead of surfacing a raw
	// Go "flag provided but not defined" error.
	if flag := opts.Service.LoginFlag(); flag != "" {
		if defined, probed := backendDefinesFlag(binaryPath, flag); probed && !defined {
			return nil, fmt.Errorf("%s login is not supported by the bundled backend (it does not define %s)", opts.Service, flag)
		}
	}

	// Build arguments
	args := []string{"--config", configPath, opts.Service.LoginFlag()}

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, binaryPath, args...)

	// Set up pipes
	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	// Share one pipe so stderr is read as it arrives, in order with stdout.
	cmd.Stderr = cmd.Stdout

	// Start the process
	log.Printf("[Auth] Starting login: %s %s", binaryPath, strings.Join(args, " "))
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to start login process: %w", err)
	}

	exited := make(chan struct{})
	lm.activeProcess, lm.cancelFunc, lm.exited = cmd, cancel, exited

	// Capture output
	var outputBuf strings.Builder
	var outputMu sync.Mutex
	readOutput := func() string {
		outputMu.Lock()
		defer outputMu.Unlock()
		return outputBuf.String()
	}

	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			log.Printf("[Auth] Output: %s", line)
			outputMu.Lock()
			outputBuf.WriteString(line)
			outputBuf.WriteString("\n")
			outputMu.Unlock()
		}

		// Wait closes the pipe, so it must follow the last read.
		err := cmd.Wait()
		// Signal before taking lm.mu: StartLogin holds it while waiting on exited.
		close(exited)

		lm.mu.Lock()
		if lm.activeProcess == cmd {
			lm.activeProcess = nil
			lm.cancelFunc = nil
		}
		lm.mu.Unlock()

		if err != nil {
			log.Printf("[Auth] Login process exited with error: %v", err)
		} else {
			log.Printf("[Auth] Login process completed successfully")
		}
	}()

	// Handle service-specific stdin requirements
	switch opts.Service {
	case ServiceGemini:
		// Send newline after 3 seconds to accept default project
		go func() {
			time.Sleep(3 * time.Second)
			select {
			case <-ctx.Done():
				return
			default:
				if cmd.Process != nil {
					log.Printf("[Auth] Sending newline for Gemini default project")
					stdin.Write([]byte("\n"))
				}
			}
		}()

	case ServiceQwen:
		// Send email after 10 seconds
		if opts.Email != "" {
			go func() {
				time.Sleep(10 * time.Second)
				select {
				case <-ctx.Done():
					return
				default:
					if cmd.Process != nil {
						log.Printf("[Auth] Sending Qwen email: %s", opts.Email)
						stdin.Write([]byte(opts.Email + "\n"))
					}
				}
			}()
		}
	}

	// Wait until the backend prints what the user needs, exits, or stalls.
	name := opts.Service.DisplayName()
	needsCode := opts.Service.usesDeviceCode()
	deadline := time.After(loginPromptTimeout)
	poll := time.NewTicker(100 * time.Millisecond)
	defer poll.Stop()

	var loginURL, code string
	for waiting := true; waiting; {
		select {
		case <-exited:
			waiting = false
		case <-deadline:
			waiting = false
		case <-poll.C:
		}
		output := readOutput()
		loginURL = extractLoginURL(output)
		if needsCode {
			code = extractUserCode(output)
		}
		if loginURL != "" && (code != "" || !needsCode) {
			waiting = false
		}
	}

	if loginURL == "" {
		output := strings.TrimSpace(readOutput())
		select {
		case <-exited:
			return nil, fmt.Errorf("%s login exited before printing a URL:\n%s", name, output)
		default:
		}
		return &LoginResult{
			Success:    true,
			Message:    name + " login started, but no URL has appeared yet.\n\nBackend output so far:\n" + output,
			InProgress: true,
		}, nil
	}

	if code != "" {
		copyToClipboard(code)
	}
	return &LoginResult{
		Success:    true,
		Message:    loginMessage(name, loginURL, code),
		DeviceCode: code,
		InProgress: true,
	}, nil
}

// callbackPort returns the local port a login URL redirects back to, or ""
// when the login finishes without a local callback.
func callbackPort(loginURL string) string {
	login, err := url.Parse(loginURL)
	if err != nil {
		return ""
	}
	redirect, err := url.Parse(login.Query().Get("redirect_uri"))
	if err != nil || redirect.Hostname() != "localhost" {
		return ""
	}
	return redirect.Port()
}

// loginMessage is the text shown to the user once the login URL is known.
func loginMessage(name, loginURL, code string) string {
	msg := name + " authentication started.\n\nOpen this URL in your browser:\n" + loginURL + "\n\n"
	if code != "" {
		msg += "User code: " + code + " (copied to clipboard if available)\n\n"
	}
	if port := callbackPort(loginURL); port != "" {
		msg += "On a remote server? The browser must reach this machine's port " + port +
			", so first run this on your own computer:\n" +
			"ssh -L " + port + ":127.0.0.1:" + port + " USER@SERVER\n\n"
	}
	return msg + "Approve the login, then run: vibeconde accounts"
}

// CancelLogin cancels any active login process.
func (lm *LoginManager) CancelLogin() {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if lm.cancelFunc != nil {
		lm.cancelFunc()
		lm.activeProcess = nil
		lm.cancelFunc = nil
	}
}

// IsLoginInProgress returns whether a login is currently in progress.
func (lm *LoginManager) IsLoginInProgress() bool {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	return lm.activeProcess != nil
}

func (lm *LoginManager) getConfigPath() string {
	// First check for bundled config next to binary
	bundledConfig := config.DataDir() + "/config.yaml"
	if _, err := os.Stat(bundledConfig); err == nil {
		return bundledConfig
	}

	// Fall back to user config directory
	userConfig := config.ConfigDir() + "/proxy-config.yaml"
	if _, err := os.Stat(userConfig); err == nil {
		return userConfig
	}

	// Return default location (may not exist)
	return bundledConfig
}

// usesDeviceCode reports whether the service's login shows a code the user
// must confirm. Others must not be searched for one: their OAuth URLs carry
// random strings that can look like a code.
func (s ServiceType) usesDeviceCode() bool {
	switch s {
	case ServiceCopilot, ServiceKimi, ServiceXAI, ServiceMeta:
		return true
	default:
		return false
	}
}

// extractUserCode extracts the device-flow user code from login output.
func extractUserCode(output string) string {
	patterns := []string{
		`(?i)user[_ ]?code[:\s=]+([A-Z0-9]{4,}-?[A-Z0-9]{0,4})`,
		`(?i)enter (?:this )?code[:\s]+([A-Z0-9]{4,}-?[A-Z0-9]{0,4})`,
		`user_code=([A-Z0-9]{4,}-?[A-Z0-9]{0,4})`,
		`([A-Z0-9]{4}-[A-Z0-9]{4})`,
	}
	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(output)
		if len(matches) >= 2 {
			return matches[1]
		}
	}
	return ""
}

var loginURLPattern = regexp.MustCompile(`https://\S+`)

// extractLoginURL returns the first URL the backend printed for the user.
// Every provider prints one, so this needs no per-service format. Lines
// starting with "[" are backend log entries, not prompts.
func extractLoginURL(output string) string {
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(line, "[") {
			continue
		}
		if found := loginURLPattern.FindString(line); found != "" {
			return found
		}
	}
	return ""
}

// copyToClipboard copies text to the system clipboard.
func copyToClipboard(text string) {
	// Try xclip first (X11)
	if path, err := exec.LookPath("xclip"); err == nil {
		cmd := exec.Command(path, "-selection", "clipboard")
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err == nil {
			log.Printf("[Auth] Copied to clipboard via xclip")
			return
		}
	}

	// Try wl-copy (Wayland)
	if path, err := exec.LookPath("wl-copy"); err == nil {
		cmd := exec.Command(path)
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err == nil {
			log.Printf("[Auth] Copied to clipboard via wl-copy")
			return
		}
	}

	// Try xsel
	if path, err := exec.LookPath("xsel"); err == nil {
		cmd := exec.Command(path, "--clipboard", "--input")
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err == nil {
			log.Printf("[Auth] Copied to clipboard via xsel")
			return
		}
	}

	log.Printf("[Auth] Could not copy to clipboard - no clipboard utility found")
}
