package process

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Darknight92228/vibeconde/internal/auth"
	"github.com/Darknight92228/vibeconde/internal/config"
	"github.com/Darknight92228/vibeconde/pkg/ringbuffer"
)

// Manager handles the lifecycle of the cli-proxy-api-plus process.
type Manager struct {
	mu         sync.RWMutex
	cfg        *config.Config
	cmd        *exec.Cmd
	logs       *ringbuffer.RingBuffer
	running    bool
	pid        int
	cancelFunc context.CancelFunc
	exited     chan struct{} // closed by waitForExit once cmd has been reaped

	// Callbacks
	OnStatusChange func(running bool)
	OnLogLine      func(line string)
}

// New creates a new process manager.
func New(cfg *config.Config) *Manager {
	return &Manager{
		cfg:  cfg,
		logs: ringbuffer.New(cfg.Logging.MaxLines),
	}
}

// Start launches the cli-proxy-api-plus process.
func (m *Manager) Start() error {
	m.mu.Lock()

	if m.running {
		m.mu.Unlock()
		return fmt.Errorf("process already running")
	}

	// Kill any orphaned processes first
	if m.cfg.Process.KillOrphansOnStart {
		m.killOrphansLocked()
	}

	binaryPath := config.BinaryPath()
	if _, err := os.Stat(binaryPath); os.IsNotExist(err) {
		m.mu.Unlock()
		searchPaths := config.BinarySearchPaths()
		return fmt.Errorf("cli-proxy-api-plus binary not found. Searched paths:\n  %s\n\nRun 'make download-binary' or install the binary manually",
			strings.Join(searchPaths, "\n  "))
	}

	// Create a context for cancellation
	ctx, cancel := context.WithCancel(context.Background())
	m.cancelFunc = cancel

	// Build command with config
	m.cmd = exec.CommandContext(ctx, binaryPath, "-config", m.getConfigPath())

	// Set up pipes for stdout/stderr
	stdout, err := m.cmd.StdoutPipe()
	if err != nil {
		m.mu.Unlock()
		cancel()
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := m.cmd.StderrPipe()
	if err != nil {
		m.mu.Unlock()
		cancel()
		return fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	// Start the process
	if err := m.cmd.Start(); err != nil {
		m.mu.Unlock()
		cancel()
		return fmt.Errorf("failed to start process: %w", err)
	}

	m.pid = m.cmd.Process.Pid
	m.running = true
	m.log(fmt.Sprintf("Started cli-proxy-api-plus (PID: %d)", m.pid))

	// Capture output in background
	go m.captureOutput(stdout, "stdout")
	go m.captureOutput(stderr, "stderr")

	// Monitor process exit
	m.exited = make(chan struct{})
	go m.waitForExit(m.cmd, m.exited)

	// Release lock before sleeping
	m.mu.Unlock()

	// Wait briefly to check if process started successfully
	time.Sleep(500 * time.Millisecond)

	// Re-acquire lock to check status
	m.mu.RLock()
	running := m.running
	m.mu.RUnlock()

	if !running {
		return fmt.Errorf("process exited immediately")
	}

	if m.OnStatusChange != nil {
		go m.OnStatusChange(true)
	}

	return nil
}

// Stop gracefully stops the process.
func (m *Manager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running || m.cmd == nil || m.cmd.Process == nil {
		return nil
	}

	m.log("Stopping cli-proxy-api-plus...")

	// Send SIGTERM for graceful shutdown
	if err := m.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		m.log(fmt.Sprintf("Failed to send SIGTERM: %v", err))
	}

	// Wait for graceful shutdown with timeout. waitForExit owns cmd.Wait and
	// closes m.exited after reaping, so Stop never calls Wait itself.
	select {
	case <-m.exited:
		m.log("Process stopped gracefully")
	case <-time.After(m.cfg.Process.GracefulTimeout):
		// Force kill
		m.log("Graceful shutdown timed out, sending SIGKILL")
		if err := m.cmd.Process.Kill(); err != nil {
			m.log(fmt.Sprintf("Failed to kill process: %v", err))
		}
		<-m.exited
	}

	// Cancel the context
	if m.cancelFunc != nil {
		m.cancelFunc()
	}

	m.running = false
	m.pid = 0
	m.cmd = nil

	if m.OnStatusChange != nil {
		go m.OnStatusChange(false)
	}

	return nil
}

// IsRunning returns whether the process is currently running.
func (m *Manager) IsRunning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.running
}

// PID returns the process ID if running, 0 otherwise.
func (m *Manager) PID() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.pid
}

// Logs returns the recent log lines.
func (m *Manager) Logs(n int) []string {
	return m.logs.Lines(n)
}

// AllLogs returns all available log lines.
func (m *Manager) AllLogs() []string {
	return m.logs.All()
}

func (m *Manager) captureOutput(r io.Reader, source string) {
	scanner := bufio.NewScanner(r)
	// Increase buffer size for long lines
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		m.log(fmt.Sprintf("[%s] %s", source, line))
	}

	if err := scanner.Err(); err != nil {
		m.log(fmt.Sprintf("[%s] Scanner error: %v", source, err))
	}
}

func (m *Manager) waitForExit(cmd *exec.Cmd, exited chan struct{}) {
	err := cmd.Wait()
	// Signal Stop before taking m.mu: Stop holds m.mu while it waits on exited.
	close(exited)

	m.mu.Lock()
	wasRunning := m.running
	m.running = false
	m.pid = 0
	m.mu.Unlock()

	if err != nil {
		m.log(fmt.Sprintf("Process exited with error: %v", err))
	} else {
		m.log("Process exited normally")
	}

	if wasRunning && m.OnStatusChange != nil {
		m.OnStatusChange(false)
	}
}

func (m *Manager) log(line string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	entry := fmt.Sprintf("[%s] %s", timestamp, line)
	m.logs.Write(entry)

	if m.OnLogLine != nil {
		m.OnLogLine(entry)
	}
}

func (m *Manager) killOrphansLocked() {
	m.log("Checking for orphaned cli-proxy-api-plus processes...")

	// Get current user's UID for scoping
	uid := os.Getuid()

	// Use the exact binary path for precise matching to avoid killing unrelated processes
	// that might have "cli-proxy-api-plus" somewhere in their command line
	binaryPath := config.BinaryPath()

	// Use pgrep to find matching processes first
	pgrepCmd := exec.Command("pgrep", "-u", fmt.Sprintf("%d", uid), "-f", binaryPath)
	output, err := pgrepCmd.Output()
	if err != nil {
		// pgrep returns exit code 1 if no processes found
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			m.log("No orphaned processes found")
			return
		}
		// Other errors - try fallback with executable name match
		m.log(fmt.Sprintf("pgrep failed: %v, trying fallback", err))
	}

	// Parse PIDs from pgrep output and kill them individually
	pids := strings.Fields(strings.TrimSpace(string(output)))
	if len(pids) == 0 {
		m.log("No orphaned processes found")
		return
	}

	m.log(fmt.Sprintf("Found %d orphaned process(es), sending SIGTERM...", len(pids)))

	// Send SIGTERM to each process
	for _, pidStr := range pids {
		pid, err := strconv.Atoi(pidStr)
		if err != nil {
			continue
		}
		proc, err := os.FindProcess(pid)
		if err != nil {
			continue
		}
		if err := proc.Signal(syscall.SIGTERM); err != nil {
			m.log(fmt.Sprintf("Failed to send SIGTERM to PID %d: %v", pid, err))
		}
	}

	// Wait for graceful shutdown
	time.Sleep(2 * time.Second)

	// Check which processes are still running and force kill them
	for _, pidStr := range pids {
		pid, err := strconv.Atoi(pidStr)
		if err != nil {
			continue
		}
		proc, err := os.FindProcess(pid)
		if err != nil {
			continue
		}
		// Check if process is still running by sending signal 0
		if err := proc.Signal(syscall.Signal(0)); err == nil {
			// Process still running, send SIGKILL
			m.log(fmt.Sprintf("Process %d still running after SIGTERM, sending SIGKILL", pid))
			proc.Signal(syscall.SIGKILL)
		}
	}
}

func (m *Manager) getConfigPath() string {
	bundledConfig := m.bundledConfigPath()
	userConfig := config.ConfigDir() + "/proxy-config.yaml"
	authDir := m.cfg.GetAuthDir()

	zaiKeys, _ := auth.LoadActiveZAIAPIKeys(authDir)
	customCreds, _ := auth.LoadCustomProviderCredentials(authDir)

	mergedPath, err := config.ComposeAndWriteMergedConfig(
		bundledConfig,
		userConfig,
		authDir,
		m.cfg.Providers.Enabled,
		zaiKeys,
		auth.ToProviderAuthRecords(customCreds),
	)
	if err != nil {
		m.log(fmt.Sprintf("Warning: failed to compose merged config (%v); falling back to bundled", err))
		if _, statErr := os.Stat(bundledConfig); statErr == nil {
			return bundledConfig
		}
		if _, statErr := os.Stat(userConfig); statErr == nil {
			return userConfig
		}
		return bundledConfig
	}
	return mergedPath
}

func (m *Manager) bundledConfigPath() string {
	dataConfig := config.DataDir() + "/config.yaml"
	if _, err := os.Stat(dataConfig); err == nil {
		return dataConfig
	}
	assetConfig := "assets/cli-proxy-api-plus/config.yaml"
	if _, err := os.Stat(assetConfig); err == nil {
		return assetConfig
	}
	return dataConfig
}

// SetOnStatusChange sets the callback for status changes.
func (m *Manager) SetOnStatusChange(callback func(running bool)) {
	m.OnStatusChange = callback
}

// SetOnLogLine sets the callback for log lines.
func (m *Manager) SetOnLogLine(callback func(line string)) {
	m.OnLogLine = callback
}
