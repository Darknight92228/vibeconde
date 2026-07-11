package proxy

import "encoding/json"

// copilotAliases maps short Factory-friendly Copilot aliases to canonical model IDs.
// Mirrors vibeproxy ModelAliasMapper.
var copilotAliases = map[string]string{
	"ghcp-op-46":   "claude-opus-4.6",
	"ghcp-son-46":  "claude-sonnet-4.6",
	"ghcp-haik-45": "claude-haiku-4.5",
}

// RewriteModelAlias rewrites known Copilot model aliases in a JSON request body.
// Returns the (possibly modified) body and whether an alias was matched.
func RewriteModelAlias(body []byte) (modified []byte, matched bool) {
	var req map[string]interface{}
	if err := json.Unmarshal(body, &req); err != nil {
		return body, false
	}

	model, ok := req["model"].(string)
	if !ok {
		return body, false
	}

	canonical, ok := copilotAliases[model]
	if !ok {
		return body, false
	}

	req["model"] = canonical
	out, err := json.Marshal(req)
	if err != nil {
		return body, false
	}
	return out, true
}
