package proxy

import (
	"encoding/json"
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

// TransformResult holds the result of transforming a request body.
type TransformResult struct {
	Body            []byte
	ThinkingEnabled bool
	Modified        bool
}

// TransformRequestBody processes a JSON request body to handle thinking suffixes.
// It mirrors vibeproxy ThinkingProxy.processThinkingParameter:
// 1. Strip -thinking-NUMBER from Claude / gemini-claude model names
// 2. Add thinking parameter (adaptive for Opus 4.6/4.7, budget_tokens otherwise)
// 3. Ensure max_tokens / max_output_tokens > budget when using budget_tokens
// 4. Pass through models ending in -thinking or using -thinking(budget) with beta header only
func TransformRequestBody(body []byte, cfg Config) TransformResult {
	var req map[string]interface{}
	if err := json.Unmarshal(body, &req); err != nil {
		return TransformResult{Body: body}
	}

	model, ok := req["model"].(string)
	if !ok {
		return TransformResult{Body: body}
	}

	isClaude := strings.HasPrefix(model, "claude-")
	isGeminiClaude := strings.HasPrefix(model, "gemini-claude-")
	if !isClaude && !isGeminiClaude {
		return TransformResult{Body: body}
	}

	thinkingPrefix := "-thinking-"
	if idx := strings.LastIndex(model, thinkingPrefix); idx >= 0 && idx+len(thinkingPrefix) < len(model) {
		budgetStr := model[idx+len(thinkingPrefix):]

		var cleanModel string
		if isGeminiClaude {
			// Preserve "-thinking", drop trailing "-" before the number
			// e.g. gemini-claude-opus-4-6-thinking-10000 -> gemini-claude-opus-4-6-thinking
			cleanModel = model[:idx+len("-thinking")]
		} else {
			cleanModel = model[:idx]
		}
		req["model"] = cleanModel

		budget, err := strconv.Atoi(budgetStr)
		if err == nil && budget > 0 {
			effectiveBudget := budget
			if effectiveBudget >= cfg.HardTokenCap {
				effectiveBudget = cfg.HardTokenCap - 1
			}

			// Opus 4.6+ requires adaptive thinking; older models use enabled+budget_tokens
			if isAdaptiveThinkingModel(cleanModel) {
				req["thinking"] = map[string]interface{}{
					"type": "adaptive",
				}
			} else {
				req["thinking"] = map[string]interface{}{
					"type":          "enabled",
					"budget_tokens": effectiveBudget,
				}
			}

			ensureMaxTokens(req, effectiveBudget, cfg)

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

		// Invalid / zero budget — strip suffix only
		modifiedBody, err := json.Marshal(req)
		if err != nil {
			return TransformResult{Body: body}
		}
		return TransformResult{
			Body:     modifiedBody,
			Modified: true,
		}
	}

	// Model ends with -thinking or uses -thinking(budget) — enable beta, pass body through
	if strings.HasSuffix(model, "-thinking") || strings.Contains(model, "-thinking(") {
		return TransformResult{
			Body:            body,
			ThinkingEnabled: true,
			Modified:        false,
		}
	}

	return TransformResult{Body: body}
}

func isAdaptiveThinkingModel(model string) bool {
	// Opus 4.6+ and the Claude 5 / Fable line require adaptive thinking
	// (budget_tokens is rejected). Match dash and dot ids.
	return strings.Contains(model, "opus-4-6") ||
		strings.Contains(model, "opus-4.6") ||
		strings.Contains(model, "opus-4-7") ||
		strings.Contains(model, "opus-4.7") ||
		strings.Contains(model, "opus-4-8") ||
		strings.Contains(model, "opus-4.8") ||
		strings.Contains(model, "opus-5") ||
		strings.Contains(model, "fable-5")
}

func ensureMaxTokens(req map[string]interface{}, effectiveBudget int, cfg Config) {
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
}

// StripCacheControl removes cache_control fields that cause 400 errors via the OAuth route.
func StripCacheControl(body []byte) ([]byte, bool) {
	var req map[string]interface{}
	if err := json.Unmarshal(body, &req); err != nil {
		return body, false
	}

	modified := false

	var stripFromArray func(items []interface{})
	stripFromArray = func(items []interface{}) {
		for _, item := range items {
			obj, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if _, has := obj["cache_control"]; has {
				delete(obj, "cache_control")
				modified = true
			}
			if nested, ok := obj["content"].([]interface{}); ok {
				stripFromArray(nested)
			}
		}
	}

	for _, key := range []string{"system", "messages", "tools"} {
		if arr, ok := req[key].([]interface{}); ok {
			stripFromArray(arr)
		}
	}

	if !modified {
		return body, false
	}

	out, err := json.Marshal(req)
	if err != nil {
		return body, false
	}
	return out, true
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
