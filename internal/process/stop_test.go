package process

import (
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/Darknight92228/vibeconde/internal/config"
)

// attach wires a started child into m the same way Start does, returning the
// exited channel. Keeps the test independent of the bundled binary.
func attach(t *testing.T, m *Manager, cmd *exec.Cmd) chan struct{} {
	t.Helper()
	if err := cmd.Start(); err != nil {
		t.Fatalf("start child: %v", err)
	}
	exited := make(chan struct{})
	m.mu.Lock()
	m.cmd = cmd
	m.pid = cmd.Process.Pid
	m.running = true
	m.exited = exited
	m.mu.Unlock()
	go m.waitForExit(cmd, exited)
	return exited
}

func TestStopTerminatesChild(t *testing.T) {
	cfg := config.Default()
	cfg.Process.GracefulTimeout = 2 * time.Second
	m := New(cfg)

	exited := attach(t, m, exec.Command("sleep", "30"))

	if err := m.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if m.IsRunning() {
		t.Error("still running after Stop")
	}
	select {
	case <-exited:
	default:
		t.Error("waitForExit did not reap child during Stop")
	}
}

// Stop and an unexpected exit race on the same child. Under -race this used to
// flag unlocked m.cmd access and a second cmd.Wait.
func TestStopRacesNaturalExit(t *testing.T) {
	for i := 0; i < 20; i++ {
		cfg := config.Default()
		cfg.Process.GracefulTimeout = time.Second
		m := New(cfg)

		attach(t, m, exec.Command("true"))

		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); _ = m.Stop() }()
		go func() { defer wg.Done(); _ = m.IsRunning(); _ = m.PID() }()
		wg.Wait()

		if m.IsRunning() {
			t.Fatalf("iteration %d: running after Stop", i)
		}
	}
}
