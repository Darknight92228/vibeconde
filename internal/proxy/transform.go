package proxy

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

// Config holds the thinking proxy configuration.
type Config struct {
	HardTokenCap    int
	MinimumHeadroom int
	HeadroomRatio   float64
}

// DefaultConfig returns the default thinking proxy configuration.
func DefaultConfig() Config {
	return Config{
		HardTokenCap:    32000,
		MinimumHeadroom: 1024,
		HeadroomRatio:   0.1,
	}
}

// thinkingPattern matches model names ending with -thinking-NUMBER
var thinkingPattern = regexp.MustCompile(`^(claude-.*)-thinking-(\d+)$`)

// TransformResult holds the result of transforming a request body.
type TransformResult struct {
	Body            []byte
	ThinkingEnabled bool
	Modified        bool
}

// TransformRequestBody processes a JSON request body to handle thinking suffixes.
// It modifies model names with -thinking-NUMBER suffixes by:
// 1. Stripping the suffix from the model name
// 2. Adding a "thinking" parameter with the budget_tokens
// 3. Ensuring max_tokens or max_output_tokens > budget_tokens
func TransformRequestBody(body []byte, cfg Config) TransformResult {
	var req map[string]interface{}
	if err := json.Unmarshal(body, &req); err != nil {
		return TransformResult{Body: body}
	}

	model, ok := req["model"].(string)
	if !ok || !strings.HasPrefix(model, "claude-") {
		return TransformResult{Body: body}
	}

	matches := thinkingPattern.FindStringSubmatch(model)
	if matches == nil {
		return TransformResult{Body: body}
	}

	// Extract clean model and budget
	cleanModel := matches[1]
	budgetStr := matches[2]
	budget, err := strconv.Atoi(budgetStr)

	// Always update the model name to remove suffix
	req["model"] = cleanModel

	// Only add thinking parameter if budget is valid and positive
	if err == nil && budget > 0 {
		effectiveBudget := budget
		if effectiveBudget >= cfg.HardTokenCap {
			effectiveBudget = cfg.HardTokenCap - 1
		}

		// Add thinking parameter
		req["thinking"] = map[string]interface{}{
			"type":          "enabled",
			"budget_tokens": effectiveBudget,
		}

		// Ensure max token limits are greater than the thinking budget
		tokenHeadroom := int(float64(effectiveBudget) * cfg.HeadroomRatio)
		if tokenHeadroom < cfg.MinimumHeadroom {
			tokenHeadroom = cfg.MinimumHeadroom
		}

		desiredMaxTokens := effectiveBudget + tokenHeadroom
		requiredMaxTokens := desiredMaxTokens
		if requiredMaxTokens > cfg.HardTokenCap {
			requiredMaxTokens = cfg.HardTokenCap
		}
		if requiredMaxTokens <= effectiveBudget {
			requiredMaxTokens = effectiveBudget + 1
			if requiredMaxTokens > cfg.HardTokenCap {
				requiredMaxTokens = cfg.HardTokenCap
			}
		}

		_, hasMaxOutputTokens := req["max_output_tokens"]
		adjusted := false

		if currentMaxTokens, ok := req["max_tokens"].(float64); ok {
			if int(currentMaxTokens) <= effectiveBudget {
				req["max_tokens"] = requiredMaxTokens
			}
			adjusted = true
		}

		if currentMaxOutputTokens, ok := req["max_output_tokens"].(float64); ok {
			if int(currentMaxOutputTokens) <= effectiveBudget {
				req["max_output_tokens"] = requiredMaxTokens
			}
			adjusted = true
		}

		if !adjusted {
			if hasMaxOutputTokens {
				req["max_output_tokens"] = requiredMaxTokens
			} else {
				req["max_tokens"] = requiredMaxTokens
			}
		}

		modifiedBody, err := json.Marshal(req)
		if err != nil {
			return TransformResult{Body: body}
		}

		return TransformResult{
			Body:            modifiedBody,
			ThinkingEnabled: true,
			Modified:        true,
		}
	}

	// Invalid budget - just strip the suffix
	modifiedBody, err := json.Marshal(req)
	if err != nil {
		return TransformResult{Body: body}
	}

	return TransformResult{
		Body:     modifiedBody,
		Modified: true,
	}
}

// RewriteAmpPath rewrites Amp CLI paths to add /api/ prefix.
func RewriteAmpPath(path string) (string, bool) {
	if strings.HasPrefix(path, "/auth/cli-login") {
		return "/api" + path, true
	}
	if strings.HasPrefix(path, "/provider/") {
		return "/api" + path, true
	}
	return path, false
}

// IsAmpManagementPath checks if a path is an Amp management API path (not provider routes).
// Management routes: /api/auth, /api/user, /api/meta, /api/threads, /api/telemetry, /api/internal
// Provider routes like /api/provider/* should pass through to CLIProxyAPI.
func IsAmpManagementPath(path string) bool {
	return strings.HasPrefix(path, "/api/") && !strings.HasPrefix(path, "/api/provider/")
}

// GetAmpPathWithoutPrefix strips the /api prefix for forwarding to ampcode.com.
func GetAmpPathWithoutPrefix(path string) string {
	if strings.HasPrefix(path, "/api/") {
		return path[4:]
	}
	if path == "/api" {
		return "/"
	}
	return path
}
