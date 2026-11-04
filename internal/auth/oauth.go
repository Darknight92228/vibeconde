package auth

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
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
}

// NewLoginManager creates a new login manager.
func NewLoginManager() *LoginManager {
	return &LoginManager{}
}

// StartLogin initiates a login flow for the given service.
func (lm *LoginManager) StartLogin(opts LoginOptions) (*LoginResult, error) {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	// Cancel any existing login process
	if lm.cancelFunc != nil {
		lm.cancelFunc()
		lm.activeProcess = nil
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
	lm.cancelFunc = cancel

	cmd := exec.CommandContext(ctx, binaryPath, args...)
	lm.activeProcess = cmd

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

	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	// Start the process
	log.Printf("[Auth] Starting login: %s %s", binaryPath, strings.Join(args, " "))
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to start login process: %w", err)
	}

	// Capture output
	var outputBuf strings.Builder
	var outputMu sync.Mutex

	go func() {
		scanner := bufio.NewScanner(io.MultiReader(stdout, stderr))
		for scanner.Scan() {
			line := scanner.Text()
			log.Printf("[Auth] Output: %s", line)
			outputMu.Lock()
			outputBuf.WriteString(line)
			outputBuf.WriteString("\n")
			outputMu.Unlock()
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

	case ServiceCopilot:
		// For Copilot, we need to capture the device code
		go func() {
			// Wait a bit for output
			time.Sleep(2 * time.Second)

			outputMu.Lock()
			output := outputBuf.String()
			outputMu.Unlock()

			// Extract device code
			code := extractDeviceCode(output)
			if code != "" {
				log.Printf("[Auth] Copilot device code: %s", code)
				// Copy to clipboard
				copyToClipboard(code)
			}
		}()

	case ServiceXAI:
		// xAI Grok CLI uses device authorization; surface user_code when printed
		go func() {
			time.Sleep(2 * time.Second)
			outputMu.Lock()
			output := outputBuf.String()
			outputMu.Unlock()
			code := extractXAIUserCode(output)
			if code != "" {
				log.Printf("[Auth] xAI user code: %s", code)
				copyToClipboard(code)
			}
		}()
	}

	// Wait for process in background
	go func() {
		err := cmd.Wait()
		lm.mu.Lock()
		lm.activeProcess = nil
		lm.cancelFunc = nil
		lm.mu.Unlock()

		if err != nil {
			log.Printf("[Auth] Login process exited with error: %v", err)
		} else {
			log.Printf("[Auth] Login process completed successfully")
		}
	}()

	// Wait briefly to check if process started successfully
	time.Sleep(500 * time.Millisecond)

	outputMu.Lock()
	output := outputBuf.String()
	outputMu.Unlock()

	// Check if it's a Copilot login and extract device code
	if opts.Service == ServiceCopilot {
		code := extractDeviceCode(output)
		if code != "" {
			copyToClipboard(code)
			return &LoginResult{
				Success:    true,
				Message:    fmt.Sprintf("Browser opened for GitHub authentication.\n\nDevice code copied to clipboard: %s\n\nPaste it in your browser to complete authentication.", code),
				DeviceCode: code,
				InProgress: true,
			}, nil
		}
	}

	// xAI / Grok and Meta / Muse device flows — wait for verification URL / user_code
	if opts.Service == ServiceXAI || opts.Service == ServiceMeta {
		name, extractVerifyURL := opts.Service.DisplayName(), extractXAIVerifyURL
		if opts.Service == ServiceMeta {
			extractVerifyURL = extractMetaVerifyURL
		}
		deadline := time.Now().Add(8 * time.Second)
		var code, verifyURL string
		for time.Now().Before(deadline) {
			outputMu.Lock()
			output = outputBuf.String()
			outputMu.Unlock()
			code = extractXAIUserCode(output)
			verifyURL = extractVerifyURL(output)
			// Meta has no URL fallback and prints the URL before the code.
			if (code != "" && verifyURL != "") || (opts.Service == ServiceXAI && (code != "" || verifyURL != "")) {
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		if opts.Service == ServiceXAI && verifyURL == "" && code != "" {
			verifyURL = "https://accounts.x.ai/oauth2/device?user_code=" + code
		}
		if code != "" || verifyURL != "" {
			if code != "" {
				copyToClipboard(code)
			}
			msg := name + " authentication started.\n\n"
			if verifyURL != "" {
				msg += "Open this URL in your browser:\n" + verifyURL + "\n\n"
			}
			if code != "" {
				msg += "User code: " + code + " (copied to clipboard if available)\n\n"
			}
			msg += "Approve the login, then run: vibeconde accounts"
			return &LoginResult{
				Success:    true,
				Message:    msg,
				DeviceCode: code,
				InProgress: true,
			}, nil
		}
		return &LoginResult{
			Success:    true,
			Message:    name + " authentication started.\n\nWaiting for device code…\nIf no URL appears, check daemon logs: vibeconde logs -f",
			InProgress: true,
		}, nil
	}

	// Check if browser was opened
	if strings.Contains(output, "Opening browser") || strings.Contains(output, "Attempting to open URL") {
		return &LoginResult{
			Success:    true,
			Message:    "Browser opened for authentication.\n\nPlease complete the login in your browser.",
			InProgress: true,
		}, nil
	}

	// If process is still running, assume it's working
	if cmd.Process != nil && cmd.ProcessState == nil {
		return &LoginResult{
			Success:    true,
			Message:    "Authentication started.\n\nPlease complete the login in your browser.",
			InProgress: true,
		}, nil
	}

	return &LoginResult{
		Success:    true,
		Message:    "Authentication process started.",
		InProgress: true,
	}, nil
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

// extractDeviceCode extracts the GitHub device code from Copilot login output.
func extractDeviceCode(output string) string {
	// Look for patterns like "enter the code: XXXX-XXXX" or "code: XXXX-XXXX"
	patterns := []string{
		`enter the code:\s*([A-Z0-9]{4}-[A-Z0-9]{4})`,
		`code:\s*([A-Z0-9]{4}-[A-Z0-9]{4})`,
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

// extractXAIUserCode extracts the xAI device-flow user_code from login output.
func extractXAIUserCode(output string) string {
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

// extractXAIVerifyURL extracts the xAI device verification URL from login output.
func extractXAIVerifyURL(output string) string {
	re := regexp.MustCompile(`https://accounts\.x\.ai/oauth2/device\?user_code=[A-Z0-9-]+`)
	return re.FindString(output)
}

// extractMetaVerifyURL extracts the Meta device verification URL from login output.
func extractMetaVerifyURL(output string) string {
	re := regexp.MustCompile(`https://auth\.meta\.com/oauth/device/\S*`)
	return re.FindString(output)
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
