package auth

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Manager handles authentication status and file monitoring.
type Manager struct {
	mu              sync.RWMutex
	authDir         string
	serviceAccounts map[ServiceType]*ServiceAccounts
	watcher         *fsnotify.Watcher
	stopCh          chan struct{}

	// Callbacks
	OnAuthChange func()
}

// NewManager creates a new auth manager.
// authDir is the directory to monitor for auth files. If empty, uses the default AuthDir().
func NewManager(authDir string) *Manager {
	if authDir == "" {
		authDir = AuthDir()
	}
	m := &Manager{
		authDir:         authDir,
		serviceAccounts: make(map[ServiceType]*ServiceAccounts),
		stopCh:          make(chan struct{}),
	}

	// Initialize empty accounts for all service types
	for _, svc := range AllServices() {
		m.serviceAccounts[svc] = &ServiceAccounts{Type: svc}
	}

	return m
}

// Start begins monitoring the auth directory.
func (m *Manager) Start() error {
	// Initial scan
	m.Refresh()

	// Set up file watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	m.watcher = watcher

	// Ensure auth directory exists
	if err := os.MkdirAll(m.authDir, 0700); err != nil {
		watcher.Close()
		return err
	}

	// Add watch
	if err := watcher.Add(m.authDir); err != nil {
		watcher.Close()
		return err
	}

	log.Printf("[Auth] Watching directory: %s", m.authDir)

	// Start watch loop
	go m.watchLoop()

	return nil
}

// Stop stops the file watcher.
func (m *Manager) Stop() {
	close(m.stopCh)
	if m.watcher != nil {
		m.watcher.Close()
	}
}

// Refresh rescans the auth directory.
func (m *Manager) Refresh() {
	// Build new accounts map
	newAccounts := make(map[ServiceType][]*Account)
	for _, svc := range AllServices() {
		newAccounts[svc] = []*Account{}
	}

	entries, err := os.ReadDir(m.authDir)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("[Auth] Error reading auth directory: %v", err)
		}
		// Update with empty accounts
		m.mu.Lock()
		for _, svc := range AllServices() {
			m.serviceAccounts[svc] = &ServiceAccounts{Type: svc}
		}
		m.mu.Unlock()
		return
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		filePath := filepath.Join(m.authDir, entry.Name())
		account := m.parseAuthFile(filePath)
		if account != nil {
			newAccounts[account.Type] = append(newAccounts[account.Type], account)
		}
	}

	// Update accounts
	m.mu.Lock()
	for svc, accounts := range newAccounts {
		m.serviceAccounts[svc] = &ServiceAccounts{
			Type:     svc,
			Accounts: accounts,
		}
	}
	m.mu.Unlock()

	// Count total accounts
	total := 0
	for _, accounts := range newAccounts {
		total += len(accounts)
	}
	log.Printf("[Auth] Found %d auth files", total)
}

// parseAuthFile parses a single auth JSON file.
func (m *Manager) parseAuthFile(filePath string) *Account {
	data, err := os.ReadFile(filePath)
	if err != nil {
		log.Printf("[Auth] Error reading %s: %v", filePath, err)
		return nil
	}

	var authData struct {
		Type    string `json:"type"`
		Email   string `json:"email"`
		Login   string `json:"login"`
		Expired string `json:"expired"`
	}

	if err := json.Unmarshal(data, &authData); err != nil {
		log.Printf("[Auth] Error parsing %s: %v", filePath, err)
		return nil
	}

	if authData.Type == "" {
		return nil
	}

	svcType, ok := ParseServiceType(strings.ToLower(authData.Type))
	if !ok {
		log.Printf("[Auth] Unknown service type '%s' in %s", authData.Type, filePath)
		return nil
	}

	account := &Account{
		ID:       filepath.Base(filePath),
		Email:    authData.Email,
		Login:    authData.Login,
		Type:     svcType,
		FilePath: filePath,
	}

	// Parse expiration date
	if authData.Expired != "" {
		// Try multiple date formats
		formats := []string{
			"2006-01-02T15:04:05.000Z",
			"2006-01-02T15:04:05Z",
			time.RFC3339,
			time.RFC3339Nano,
		}
		for _, format := range formats {
			if t, err := time.Parse(format, authData.Expired); err == nil {
				account.Expired = &t
				break
			}
		}
	}

	log.Printf("[Auth] Found %s account: %s", svcType.DisplayName(), account.DisplayName())
	return account
}

// watchLoop handles file system events.
func (m *Manager) watchLoop() {
	// Debounce timer to avoid rapid-fire refreshes
	var debounceTimer *time.Timer
	debounceDelay := 500 * time.Millisecond

	for {
		select {
		case <-m.stopCh:
			if debounceTimer != nil {
				debounceTimer.Stop()
			}
			return

		case event, ok := <-m.watcher.Events:
			if !ok {
				return
			}

			// Only care about JSON files
			if !strings.HasSuffix(event.Name, ".json") {
				continue
			}

			// Debounce: reset timer on each event
			if debounceTimer != nil {
				debounceTimer.Stop()
			}
			debounceTimer = time.AfterFunc(debounceDelay, func() {
				log.Printf("[Auth] File change detected: %s", filepath.Base(event.Name))
				m.Refresh()
				if m.OnAuthChange != nil {
					m.OnAuthChange()
				}
			})

		case err, ok := <-m.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("[Auth] Watcher error: %v", err)
		}
	}
}

// Accounts returns all accounts for a service type.
func (m *Manager) Accounts(svc ServiceType) []*Account {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if sa, ok := m.serviceAccounts[svc]; ok {
		return sa.Accounts
	}
	return nil
}

// AllAccounts returns accounts for all services.
// Returns a deep copy to prevent data races.
func (m *Manager) AllAccounts() map[ServiceType]*ServiceAccounts {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Return a deep copy
	result := make(map[ServiceType]*ServiceAccounts)
	for k, v := range m.serviceAccounts {
		// Deep copy ServiceAccounts
		saCopy := &ServiceAccounts{
			Type:     v.Type,
			Accounts: make([]*Account, len(v.Accounts)),
		}
		for i, acc := range v.Accounts {
			// Deep copy Account
			accCopy := &Account{
				ID:       acc.ID,
				Email:    acc.Email,
				Login:    acc.Login,
				Type:     acc.Type,
				FilePath: acc.FilePath,
			}
			if acc.Expired != nil {
				expCopy := *acc.Expired
				accCopy.Expired = &expCopy
			}
			saCopy.Accounts[i] = accCopy
		}
		result[k] = saCopy
	}
	return result
}

// HasAccounts returns whether any accounts exist for a service.
func (m *Manager) HasAccounts(svc ServiceType) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if sa, ok := m.serviceAccounts[svc]; ok {
		return sa.HasAccounts()
	}
	return false
}

// DeleteAccount removes an account by deleting its auth file.
func (m *Manager) DeleteAccount(account *Account) error {
	// Security: Validate the file path is within the auth directory
	// This prevents symlink attacks that could delete arbitrary files
	cleanPath := filepath.Clean(account.FilePath)
	cleanAuthDir := filepath.Clean(m.authDir)

	// Check that the file is within the auth directory
	if !strings.HasPrefix(cleanPath, cleanAuthDir+string(filepath.Separator)) {
		log.Printf("[Auth] Security: Refusing to delete file outside auth directory: %s", account.FilePath)
		return fmt.Errorf("invalid file path: outside auth directory")
	}

	// Check if the path is a symlink - refuse to delete symlinks
	fileInfo, err := os.Lstat(cleanPath)
	if err != nil {
		return fmt.Errorf("failed to stat file: %w", err)
	}
	if fileInfo.Mode()&os.ModeSymlink != 0 {
		log.Printf("[Auth] Security: Refusing to delete symlink: %s", account.FilePath)
		return fmt.Errorf("refusing to delete symlink")
	}

	if err := os.Remove(cleanPath); err != nil {
		return err
	}
	log.Printf("[Auth] Deleted auth file: %s", cleanPath)
	// Refresh will happen automatically via file watcher
	return nil
}

// DeleteAccountByEmail removes an account by service type and email/login.
func (m *Manager) DeleteAccountByEmail(svc ServiceType, identifier string) error {
	m.mu.RLock()
	sa, ok := m.serviceAccounts[svc]
	m.mu.RUnlock()

	if !ok {
		return os.ErrNotExist
	}

	for _, acc := range sa.Accounts {
		if acc.Email == identifier || acc.Login == identifier || acc.ID == identifier {
			return m.DeleteAccount(acc)
		}
	}

	return os.ErrNotExist
}

// TotalAccounts returns the total number of accounts across all services.
func (m *Manager) TotalAccounts() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	total := 0
	for _, sa := range m.serviceAccounts {
		total += len(sa.Accounts)
	}
	return total
}

// SetOnAuthChange sets the callback for auth changes.
func (m *Manager) SetOnAuthChange(callback func()) {
	m.OnAuthChange = callback
}
