package auth

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewManager(t *testing.T) {
	t.Run("with empty authDir uses default", func(t *testing.T) {
		m := NewManager("")
		if m.authDir == "" {
			t.Error("authDir should not be empty")
		}
	})

	t.Run("with custom authDir", func(t *testing.T) {
		m := NewManager("/custom/path")
		if m.authDir != "/custom/path" {
			t.Errorf("authDir = %q, want /custom/path", m.authDir)
		}
	})

	t.Run("initializes empty accounts for all services", func(t *testing.T) {
		m := NewManager("")
		for _, svc := range AllServices() {
			if _, ok := m.serviceAccounts[svc]; !ok {
				t.Errorf("missing service account for %s", svc)
			}
		}
	})
}

func TestManagerRefresh(t *testing.T) {
	tmpDir := t.TempDir()
	m := NewManager(tmpDir)

	t.Run("empty directory", func(t *testing.T) {
		m.Refresh()
		if m.TotalAccounts() != 0 {
			t.Errorf("TotalAccounts = %d, want 0", m.TotalAccounts())
		}
	})

	t.Run("with valid auth file", func(t *testing.T) {
		authData := map[string]string{
			"type":  "claude",
			"email": "test@example.com",
		}
		data, _ := json.Marshal(authData)
		if err := os.WriteFile(filepath.Join(tmpDir, "test.json"), data, 0600); err != nil {
			t.Fatal(err)
		}

		m.Refresh()

		if m.TotalAccounts() != 1 {
			t.Errorf("TotalAccounts = %d, want 1", m.TotalAccounts())
		}

		accounts := m.Accounts(ServiceClaude)
		if len(accounts) != 1 {
			t.Fatalf("Claude accounts = %d, want 1", len(accounts))
		}
		if accounts[0].Email != "test@example.com" {
			t.Errorf("Email = %q, want test@example.com", accounts[0].Email)
		}
	})

	t.Run("ignores non-json files", func(t *testing.T) {
		if err := os.WriteFile(filepath.Join(tmpDir, "readme.txt"), []byte("text"), 0600); err != nil {
			t.Fatal(err)
		}

		m.Refresh()

		// Should still be 1 from previous test
		if m.TotalAccounts() != 1 {
			t.Errorf("TotalAccounts = %d, want 1", m.TotalAccounts())
		}
	})

	t.Run("ignores directories", func(t *testing.T) {
		if err := os.MkdirAll(filepath.Join(tmpDir, "subdir.json"), 0755); err != nil {
			t.Fatal(err)
		}

		m.Refresh()
		if m.TotalAccounts() != 1 {
			t.Errorf("TotalAccounts = %d, want 1", m.TotalAccounts())
		}
	})

	t.Run("handles malformed json", func(t *testing.T) {
		if err := os.WriteFile(filepath.Join(tmpDir, "bad.json"), []byte("not json"), 0600); err != nil {
			t.Fatal(err)
		}

		m.Refresh()
		// Should still be 1 - bad file is ignored
		if m.TotalAccounts() != 1 {
			t.Errorf("TotalAccounts = %d, want 1", m.TotalAccounts())
		}
	})

	t.Run("handles unknown service type", func(t *testing.T) {
		authData := map[string]string{
			"type":  "unknown_service",
			"email": "test@example.com",
		}
		data, _ := json.Marshal(authData)
		if err := os.WriteFile(filepath.Join(tmpDir, "unknown.json"), data, 0600); err != nil {
			t.Fatal(err)
		}

		m.Refresh()
		// Should still be 1 - unknown service is ignored
		if m.TotalAccounts() != 1 {
			t.Errorf("TotalAccounts = %d, want 1", m.TotalAccounts())
		}
	})
}

func TestManagerParseAuthFile(t *testing.T) {
	tmpDir := t.TempDir()
	m := NewManager(tmpDir)

	t.Run("valid claude auth", func(t *testing.T) {
		authData := map[string]string{
			"type":  "claude",
			"email": "user@example.com",
		}
		data, _ := json.Marshal(authData)
		filePath := filepath.Join(tmpDir, "claude_auth.json")
		os.WriteFile(filePath, data, 0600)

		acc := m.parseAuthFile(filePath)
		if acc == nil {
			t.Fatal("expected non-nil account")
		}
		if acc.Type != ServiceClaude {
			t.Errorf("Type = %v, want claude", acc.Type)
		}
		if acc.Email != "user@example.com" {
			t.Errorf("Email = %q, want user@example.com", acc.Email)
		}
	})

	t.Run("copilot with login field", func(t *testing.T) {
		authData := map[string]string{
			"type":  "github-copilot",
			"login": "github_user",
		}
		data, _ := json.Marshal(authData)
		filePath := filepath.Join(tmpDir, "copilot_auth.json")
		os.WriteFile(filePath, data, 0600)

		acc := m.parseAuthFile(filePath)
		if acc == nil {
			t.Fatal("expected non-nil account")
		}
		if acc.Type != ServiceCopilot {
			t.Errorf("Type = %v, want github-copilot", acc.Type)
		}
		if acc.Login != "github_user" {
			t.Errorf("Login = %q, want github_user", acc.Login)
		}
	})

	t.Run("with expiration date", func(t *testing.T) {
		authData := map[string]string{
			"type":    "claude",
			"email":   "user@example.com",
			"expired": "2025-12-31T23:59:59Z",
		}
		data, _ := json.Marshal(authData)
		filePath := filepath.Join(tmpDir, "expired_auth.json")
		os.WriteFile(filePath, data, 0600)

		acc := m.parseAuthFile(filePath)
		if acc == nil {
			t.Fatal("expected non-nil account")
		}
		if acc.Expired == nil {
			t.Error("expected non-nil expiration")
		} else {
			expected := time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC)
			if !acc.Expired.Equal(expected) {
				t.Errorf("Expired = %v, want %v", acc.Expired, expected)
			}
		}
	})

	t.Run("missing type field", func(t *testing.T) {
		authData := map[string]string{
			"email": "user@example.com",
		}
		data, _ := json.Marshal(authData)
		filePath := filepath.Join(tmpDir, "no_type.json")
		os.WriteFile(filePath, data, 0600)

		acc := m.parseAuthFile(filePath)
		if acc != nil {
			t.Error("expected nil account for missing type")
		}
	})

	t.Run("nonexistent file", func(t *testing.T) {
		acc := m.parseAuthFile("/nonexistent/path.json")
		if acc != nil {
			t.Error("expected nil account for nonexistent file")
		}
	})
}

func TestManagerDeleteAccount(t *testing.T) {
	tmpDir := t.TempDir()
	m := NewManager(tmpDir)

	t.Run("delete valid account", func(t *testing.T) {
		filePath := filepath.Join(tmpDir, "to_delete.json")
		os.WriteFile(filePath, []byte(`{"type":"claude","email":"test@example.com"}`), 0600)

		acc := &Account{FilePath: filePath}
		if err := m.DeleteAccount(acc); err != nil {
			t.Fatalf("DeleteAccount error: %v", err)
		}

		if _, err := os.Stat(filePath); !os.IsNotExist(err) {
			t.Error("file should have been deleted")
		}
	})

	t.Run("reject path outside auth dir", func(t *testing.T) {
		otherDir := t.TempDir()
		filePath := filepath.Join(otherDir, "outside.json")
		os.WriteFile(filePath, []byte(`{}`), 0600)

		acc := &Account{FilePath: filePath}
		err := m.DeleteAccount(acc)
		if err == nil {
			t.Error("expected error for path outside auth dir")
		}

		// File should still exist
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Error("file should not have been deleted")
		}
	})

	t.Run("reject symlink", func(t *testing.T) {
		realFile := filepath.Join(tmpDir, "real.json")
		os.WriteFile(realFile, []byte(`{}`), 0600)

		symlinkPath := filepath.Join(tmpDir, "symlink.json")
		os.Symlink(realFile, symlinkPath)

		acc := &Account{FilePath: symlinkPath}
		err := m.DeleteAccount(acc)
		if err == nil {
			t.Error("expected error for symlink")
		}

		// Both files should still exist
		if _, err := os.Stat(realFile); os.IsNotExist(err) {
			t.Error("real file should not have been deleted")
		}
	})

	t.Run("reject path traversal attempt", func(t *testing.T) {
		otherDir := t.TempDir()
		targetFile := filepath.Join(otherDir, "target.json")
		os.WriteFile(targetFile, []byte(`{}`), 0600)

		// Try path traversal
		traversalPath := filepath.Join(tmpDir, "..", filepath.Base(otherDir), "target.json")
		acc := &Account{FilePath: traversalPath}
		err := m.DeleteAccount(acc)
		if err == nil {
			t.Error("expected error for path traversal")
		}
	})
}

func TestManagerDeleteAccountByEmail(t *testing.T) {
	tmpDir := t.TempDir()
	m := NewManager(tmpDir)

	// Create auth file
	filePath := filepath.Join(tmpDir, "claude_acc.json")
	os.WriteFile(filePath, []byte(`{"type":"claude","email":"user@example.com"}`), 0600)
	m.Refresh()

	t.Run("delete by email", func(t *testing.T) {
		err := m.DeleteAccountByEmail(ServiceClaude, "user@example.com")
		if err != nil {
			t.Fatalf("DeleteAccountByEmail error: %v", err)
		}

		if _, err := os.Stat(filePath); !os.IsNotExist(err) {
			t.Error("file should have been deleted")
		}
	})

	t.Run("not found", func(t *testing.T) {
		err := m.DeleteAccountByEmail(ServiceClaude, "nonexistent@example.com")
		if !os.IsNotExist(err) {
			t.Errorf("expected os.ErrNotExist, got %v", err)
		}
	})

	t.Run("wrong service", func(t *testing.T) {
		err := m.DeleteAccountByEmail(ServiceGemini, "user@example.com")
		if !os.IsNotExist(err) {
			t.Errorf("expected os.ErrNotExist, got %v", err)
		}
	})
}

func TestManagerHasAccounts(t *testing.T) {
	tmpDir := t.TempDir()
	m := NewManager(tmpDir)

	if m.HasAccounts(ServiceClaude) {
		t.Error("should have no accounts initially")
	}

	filePath := filepath.Join(tmpDir, "claude.json")
	os.WriteFile(filePath, []byte(`{"type":"claude","email":"test@example.com"}`), 0600)
	m.Refresh()

	if !m.HasAccounts(ServiceClaude) {
		t.Error("should have Claude accounts")
	}

	if m.HasAccounts(ServiceGemini) {
		t.Error("should not have Gemini accounts")
	}
}

func TestManagerAllAccounts(t *testing.T) {
	tmpDir := t.TempDir()
	m := NewManager(tmpDir)

	os.WriteFile(filepath.Join(tmpDir, "claude.json"),
		[]byte(`{"type":"claude","email":"claude@example.com"}`), 0600)
	os.WriteFile(filepath.Join(tmpDir, "gemini.json"),
		[]byte(`{"type":"gemini","email":"gemini@example.com"}`), 0600)
	m.Refresh()

	allAccounts := m.AllAccounts()

	// Verify it's a deep copy
	if claudeAccounts := allAccounts[ServiceClaude]; claudeAccounts != nil {
		if len(claudeAccounts.Accounts) > 0 {
			claudeAccounts.Accounts[0].Email = "modified"
		}
	}

	// Original should be unchanged
	original := m.Accounts(ServiceClaude)
	if len(original) > 0 && original[0].Email == "modified" {
		t.Error("AllAccounts should return a deep copy")
	}
}

func TestManagerStartStop(t *testing.T) {
	tmpDir := t.TempDir()
	m := NewManager(tmpDir)

	if err := m.Start(); err != nil {
		t.Fatalf("Start error: %v", err)
	}

	// Stop should work
	m.Stop()
}
