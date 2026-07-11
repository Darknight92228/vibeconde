package auth

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const zaiAuthType = "zai"

// SaveZAIAPIKey writes a Z.AI API key auth file into the auth directory.
func SaveZAIAPIKey(authDir, apiKey string) (string, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return "", fmt.Errorf("api key is required")
	}
	if err := os.MkdirAll(authDir, 0700); err != nil {
		return "", err
	}

	filename := fmt.Sprintf("zai-%s.json", randomID(4))
	path := filepath.Join(authDir, filename)
	payload := map[string]interface{}{
		"type":    zaiAuthType,
		"email":   maskAPIKey(apiKey),
		"api_key": apiKey,
		"created": time.Now().UTC().Format(time.RFC3339),
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return "", err
	}
	return path, nil
}

// LoadActiveZAIAPIKeys returns non-disabled Z.AI API keys from authDir.
func LoadActiveZAIAPIKeys(authDir string) ([]string, error) {
	entries, err := os.ReadDir(authDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var keys []string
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
			Type     string `json:"type"`
			APIKey   string `json:"api_key"`
			Disabled bool   `json:"disabled"`
		}
		if err := json.Unmarshal(data, &payload); err != nil {
			continue
		}
		if payload.Type != zaiAuthType || payload.Disabled || payload.APIKey == "" {
			continue
		}
		keys = append(keys, payload.APIKey)
	}
	return keys, nil
}

// DeleteZAIAPIKey removes a Z.AI key file by filename or masked email match.
func DeleteZAIAPIKey(authDir, identifier string) error {
	entries, err := os.ReadDir(authDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, "zai-") || !strings.HasSuffix(name, ".json") {
			continue
		}
		path := filepath.Join(authDir, name)
		if name == identifier || strings.TrimSuffix(name, ".json") == identifier {
			return os.Remove(path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var payload struct {
			Email string `json:"email"`
		}
		if err := json.Unmarshal(data, &payload); err != nil {
			continue
		}
		if payload.Email == identifier {
			return os.Remove(path)
		}
	}
	return fmt.Errorf("z.ai key not found: %s", identifier)
}

func maskAPIKey(apiKey string) string {
	if len(apiKey) <= 12 {
		return apiKey
	}
	return apiKey[:8] + "..." + apiKey[len(apiKey)-4:]
}

func randomID(nBytes int) string {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
