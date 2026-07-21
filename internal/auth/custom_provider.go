package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Darknight92228/vibeconde/internal/config"
)

const customProviderAuthType = "openai-compat"

var unsafeFilenameChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// CustomProviderCredential is a stored OpenAI-compatible provider API key.
type CustomProviderCredential struct {
	ProviderID string
	APIKey     string
	Label      string
	FilePath   string
	IsDisabled bool
}

// SaveCustomProviderCredential stores an API key for a custom provider.
func SaveCustomProviderCredential(authDir, providerID, apiKey, label string) (*CustomProviderCredential, error) {
	providerID = strings.TrimSpace(providerID)
	apiKey = strings.TrimSpace(apiKey)
	if providerID == "" || apiKey == "" {
		return nil, fmt.Errorf("provider id and api key are required")
	}
	if _, reserved := config.ReservedCustomProviderKeys()[providerID]; reserved && providerID != config.ManagedZAIProviderName {
		return nil, fmt.Errorf("provider %q is reserved", providerID)
	}
	if err := os.MkdirAll(authDir, 0700); err != nil {
		return nil, err
	}

	existing, _ := LoadCustomProviderCredentials(authDir)
	for _, rec := range existing {
		if rec.ProviderID == providerID && rec.APIKey == apiKey {
			if rec.IsDisabled {
				if err := setCustomProviderDisabled(rec.FilePath, false); err != nil {
					return nil, err
				}
				rec.IsDisabled = false
			}
			return &rec, nil
		}
	}

	safeProvider := unsafeFilenameChars.ReplaceAllString(providerID, "-")
	filename := fmt.Sprintf("openai-compat-%s-%s.json", safeProvider, randomID(4))
	path := filepath.Join(authDir, filename)
	if label == "" {
		label = maskAPIKey(apiKey)
	}
	payload := map[string]interface{}{
		"type":        customProviderAuthType,
		"provider_id": providerID,
		"api_key":     apiKey,
		"label":       label,
		"created":     time.Now().UTC().Format(time.RFC3339),
		"disabled":    false,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return nil, err
	}
	return &CustomProviderCredential{
		ProviderID: providerID,
		APIKey:     apiKey,
		Label:      label,
		FilePath:   path,
		IsDisabled: false,
	}, nil
}

// LoadCustomProviderCredentials loads openai-compat credential files.
func LoadCustomProviderCredentials(authDir string) ([]CustomProviderCredential, error) {
	entries, err := os.ReadDir(authDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var out []CustomProviderCredential
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, "openai-compat-") || !strings.HasSuffix(name, ".json") {
			continue
		}
		path := filepath.Join(authDir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var payload struct {
			Type       string `json:"type"`
			ProviderID string `json:"provider_id"`
			APIKey     string `json:"api_key"`
			Label      string `json:"label"`
			Disabled   bool   `json:"disabled"`
		}
		if err := json.Unmarshal(data, &payload); err != nil {
			continue
		}
		if payload.Type != customProviderAuthType || payload.ProviderID == "" || payload.APIKey == "" {
			continue
		}
		out = append(out, CustomProviderCredential{
			ProviderID: payload.ProviderID,
			APIKey:     payload.APIKey,
			Label:      payload.Label,
			FilePath:   path,
			IsDisabled: payload.Disabled,
		})
	}
	return out, nil
}

// ToProviderAuthRecords converts credentials for ConfigComposer.
func ToProviderAuthRecords(creds []CustomProviderCredential) []config.ProviderAuthRecord {
	out := make([]config.ProviderAuthRecord, 0, len(creds))
	for _, c := range creds {
		out = append(out, config.ProviderAuthRecord{
			ProviderID: c.ProviderID,
			APIKey:     c.APIKey,
			IsDisabled: c.IsDisabled,
		})
	}
	return out
}

func setCustomProviderDisabled(path string, disabled bool) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var payload map[string]interface{}
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	payload["disabled"] = disabled
	out, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0600)
}
