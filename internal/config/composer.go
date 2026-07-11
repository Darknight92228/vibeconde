package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// ProviderAuthRecord is a custom-provider API key used when composing runtime config.
type ProviderAuthRecord struct {
	ProviderID string
	APIKey     string
	IsDisabled bool
}

// ComposeRuntimeOptions controls runtime config composition (mirrors vibeproxy ConfigComposer).
type ComposeRuntimeOptions struct {
	BaseRoot                   map[string]interface{}
	ReservedCustomProviderKeys map[string]struct{}
	DisabledCustomProviderIDs  map[string]struct{}
	DisabledOAuthProviderKeys  []string
	ZAIAPIKeys                 []string
	CustomProviderAuthRecords  []ProviderAuthRecord
	IncludeManagedZAIProvider  bool
	ManagedZAIProviderName     string
}

// ComposeRuntimeConfig merges base CLIProxyAPI config with provider enable state and API keys.
func ComposeRuntimeConfig(opts ComposeRuntimeOptions) map[string]interface{} {
	merged := cloneMap(opts.BaseRoot)
	if merged == nil {
		merged = map[string]interface{}{}
	}

	managedName := opts.ManagedZAIProviderName
	if managedName == "" {
		managedName = ManagedZAIProviderName
	}

	if oauthExcluded := buildOAuthExcludedModels(merged["oauth-excluded-models"], opts.DisabledOAuthProviderKeys); oauthExcluded != nil {
		merged["oauth-excluded-models"] = oauthExcluded
	} else {
		delete(merged, "oauth-excluded-models")
	}

	managedCustomIDs := map[string]struct{}{}
	for _, p := range ParseCustomProviders(opts.BaseRoot, opts.ReservedCustomProviderKeys) {
		managedCustomIDs[p.ID] = struct{}{}
	}

	authByProvider := map[string][]map[string]string{}
	for _, rec := range opts.CustomProviderAuthRecords {
		if rec.IsDisabled || rec.APIKey == "" {
			continue
		}
		authByProvider[rec.ProviderID] = append(authByProvider[rec.ProviderID], map[string]string{"api-key": rec.APIKey})
	}

	var mergedCompat []map[string]interface{}
	var managedZAIBase map[string]interface{}

	for _, entry := range asMapSlice(merged["openai-compatibility"]) {
		providerName := normalizedProviderID(entry)
		if providerName == "" {
			continue
		}
		sanitized := stripUIMetadata(cloneMap(entry))
		sanitized["name"] = providerName

		if providerName == managedName {
			managedZAIBase = sanitized
			continue
		}

		if _, managed := managedCustomIDs[providerName]; managed {
			if _, disabled := opts.DisabledCustomProviderIDs[providerName]; disabled {
				continue
			}
			inline := apiKeyEntries(entry)
			authEntries := authByProvider[providerName]
			effective := dedupeAPIKeyEntries(append(inline, authEntries...))
			if len(effective) == 0 {
				continue
			}
			sanitized["api-key-entries"] = effective
		}

		mergedCompat = append(mergedCompat, sanitized)
	}

	if opts.IncludeManagedZAIProvider {
		zaiEntry := makeZAIProviderEntry(managedZAIBase, opts.ZAIAPIKeys)
		if len(apiKeyEntries(zaiEntry)) > 0 {
			mergedCompat = append(mergedCompat, zaiEntry)
		}
	}

	if len(mergedCompat) == 0 {
		delete(merged, "openai-compatibility")
	} else {
		asAny := make([]interface{}, len(mergedCompat))
		for i, e := range mergedCompat {
			asAny[i] = e
		}
		merged["openai-compatibility"] = asAny
	}

	return merged
}

// CustomProviderDefinition is a parsed openai-compatibility provider.
type CustomProviderDefinition struct {
	ID           string
	Title        string
	BaseURL      string
	ModelAliases []string
	InlineAPIKeys []string
}

// ParseCustomProviders extracts non-reserved custom providers from config root.
func ParseCustomProviders(root map[string]interface{}, reserved map[string]struct{}) []CustomProviderDefinition {
	var out []CustomProviderDefinition
	for _, entry := range asMapSlice(root["openai-compatibility"]) {
		id := normalizedProviderID(entry)
		if id == "" {
			continue
		}
		if _, ok := reserved[id]; ok {
			continue
		}
		var aliases []string
		for _, model := range asMapSlice(entry["models"]) {
			if alias, _ := model["alias"].(string); alias != "" {
				aliases = append(aliases, alias)
			} else if name, _ := model["name"].(string); name != "" {
				aliases = append(aliases, name)
			}
		}
		title, _ := entry["display-name"].(string)
		if title == "" {
			title = defaultProviderTitle(id)
		}
		baseURL, _ := entry["base-url"].(string)
		out = append(out, CustomProviderDefinition{
			ID:            id,
			Title:         title,
			BaseURL:       strings.TrimSpace(baseURL),
			ModelAliases:  aliases,
			InlineAPIKeys: dedupeStrings(apiKeyStrings(entry)),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Title) < strings.ToLower(out[j].Title)
	})
	return out
}

// LoadYAMLMap loads a YAML file into a generic map.
func LoadYAMLMap(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var root map[string]interface{}
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	if root == nil {
		root = map[string]interface{}{}
	}
	return root, nil
}

// WriteYAMLMap writes a map as YAML with restrictive permissions.
func WriteYAMLMap(path string, root map[string]interface{}) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := yaml.Marshal(root)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// ComposeAndWriteMergedConfig builds merged-config.yaml in the auth directory.
func ComposeAndWriteMergedConfig(
	bundledConfigPath string,
	userConfigPath string,
	authDir string,
	enabledProviders map[string]bool,
	zaiAPIKeys []string,
	customAuth []ProviderAuthRecord,
) (string, error) {
	baseRoot, err := LoadYAMLMap(bundledConfigPath)
	if err != nil {
		return "", fmt.Errorf("load bundled config: %w", err)
	}
	if userRoot, err := LoadYAMLMap(userConfigPath); err == nil {
		baseRoot = mergeDictionary(baseRoot, userRoot)
	}

	reserved := ReservedCustomProviderKeys()
	disabledOAuth := []string{}
	for serviceKey, oauthKey := range OAuthProviderKeys {
		if !isProviderEnabled(serviceKey, enabledProviders) {
			disabledOAuth = append(disabledOAuth, oauthKey)
		}
	}
	sort.Strings(disabledOAuth)

	disabledCustom := map[string]struct{}{}
	for _, p := range ParseCustomProviders(baseRoot, reserved) {
		if !isProviderEnabled(p.ID, enabledProviders) {
			disabledCustom[p.ID] = struct{}{}
		}
	}

	merged := ComposeRuntimeConfig(ComposeRuntimeOptions{
		BaseRoot:                   baseRoot,
		ReservedCustomProviderKeys: reserved,
		DisabledCustomProviderIDs:  disabledCustom,
		DisabledOAuthProviderKeys:  disabledOAuth,
		ZAIAPIKeys:                 zaiAPIKeys,
		CustomProviderAuthRecords:  customAuth,
		IncludeManagedZAIProvider:  isProviderEnabled(ManagedZAIProviderName, enabledProviders),
		ManagedZAIProviderName:     ManagedZAIProviderName,
	})

	outPath := filepath.Join(authDir, "merged-config.yaml")
	if err := WriteYAMLMap(outPath, merged); err != nil {
		return "", fmt.Errorf("write merged config: %w", err)
	}
	return outPath, nil
}

func isProviderEnabled(key string, enabled map[string]bool) bool {
	if enabled == nil {
		return true
	}
	v, ok := enabled[key]
	if !ok {
		return true
	}
	return v
}

func buildOAuthExcludedModels(value interface{}, disabled []string) map[string]interface{} {
	merged := asStringKeyedMap(value)
	if merged == nil {
		merged = map[string]interface{}{}
	}
	for _, key := range disabled {
		merged[key] = []interface{}{"*"}
	}
	if len(merged) == 0 {
		return nil
	}
	return merged
}

func makeZAIProviderEntry(base map[string]interface{}, apiKeys []string) map[string]interface{} {
	entry := stripUIMetadata(cloneMap(base))
	if entry == nil {
		entry = map[string]interface{}{}
	}
	entry["name"] = ManagedZAIProviderName
	if normalizedString(entry["base-url"]) == "" {
		entry["base-url"] = "https://api.z.ai/api/coding/paas/v4"
	}
	inline := apiKeyEntries(entry)
	for _, k := range apiKeys {
		if k != "" {
			inline = append(inline, map[string]string{"api-key": k})
		}
	}
	entry["api-key-entries"] = dedupeAPIKeyEntries(inline)
	if len(asMapSlice(entry["models"])) == 0 {
		entry["models"] = defaultZAIModels()
	}
	return entry
}

func defaultZAIModels() []interface{} {
	models := []string{"glm-4.7", "glm-4-plus", "glm-4-air", "glm-4-flash"}
	out := make([]interface{}, len(models))
	for i, m := range models {
		out[i] = map[string]interface{}{"name": m, "alias": m}
	}
	return out
}

func mergeDictionary(base, overlay map[string]interface{}) map[string]interface{} {
	merged := cloneMap(base)
	for key, overlayValue := range overlay {
		if key == "openai-compatibility" {
			overlayEntries := asMapSlice(overlayValue)
			if len(overlayEntries) == 0 {
				continue
			}
			baseEntries := asMapSlice(merged[key])
			merged[key] = mergeNamedEntries(baseEntries, overlayEntries)
			continue
		}
		if overlayMap := asStringKeyedMap(overlayValue); overlayMap != nil {
			if baseMap := asStringKeyedMap(merged[key]); baseMap != nil {
				merged[key] = mergeDictionary(baseMap, overlayMap)
				continue
			}
		}
		merged[key] = overlayValue
	}
	return merged
}

func mergeNamedEntries(base, overlay []map[string]interface{}) []interface{} {
	merged := make([]map[string]interface{}, len(base))
	copy(merged, base)
	indexByName := map[string]int{}
	for i, entry := range merged {
		if name := normalizedProviderID(entry); name != "" {
			indexByName[name] = i
			merged[i]["name"] = name
		}
	}
	for _, overlayEntry := range overlay {
		name := normalizedProviderID(overlayEntry)
		canonical := cloneMap(overlayEntry)
		if name != "" {
			canonical["name"] = name
			if idx, ok := indexByName[name]; ok {
				merged[idx] = mergeDictionary(merged[idx], canonical)
				continue
			}
			indexByName[name] = len(merged)
		}
		merged = append(merged, canonical)
	}
	out := make([]interface{}, len(merged))
	for i, e := range merged {
		out[i] = e
	}
	return out
}

func stripUIMetadata(entry map[string]interface{}) map[string]interface{} {
	if entry == nil {
		return nil
	}
	for _, key := range []string{"display-name", "help-text", "icon-system"} {
		delete(entry, key)
	}
	return entry
}

func normalizedProviderID(entry map[string]interface{}) string {
	return normalizedString(entry["name"])
}

func normalizedString(v interface{}) string {
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}

func apiKeyEntries(entry map[string]interface{}) []map[string]string {
	var out []map[string]string
	for _, e := range asMapSlice(entry["api-key-entries"]) {
		if key := normalizedString(e["api-key"]); key != "" {
			out = append(out, map[string]string{"api-key": key})
		}
	}
	return out
}

func apiKeyStrings(entry map[string]interface{}) []string {
	var out []string
	for _, e := range apiKeyEntries(entry) {
		out = append(out, e["api-key"])
	}
	return out
}

func dedupeAPIKeyEntries(entries []map[string]string) []map[string]string {
	seen := map[string]struct{}{}
	var out []map[string]string
	for _, e := range entries {
		k := e["api-key"]
		if k == "" {
			continue
		}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, map[string]string{"api-key": k})
	}
	return out
}

func dedupeStrings(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func defaultProviderTitle(id string) string {
	parts := strings.FieldsFunc(id, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
	})
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
	}
	if len(parts) == 0 {
		return id
	}
	return strings.Join(parts, " ")
}

func asMapSlice(v interface{}) []map[string]interface{} {
	switch arr := v.(type) {
	case []interface{}:
		var out []map[string]interface{}
		for _, item := range arr {
			if m := asStringKeyedMap(item); m != nil {
				out = append(out, m)
			}
		}
		return out
	case []map[string]interface{}:
		return arr
	case []map[string]string:
		out := make([]map[string]interface{}, 0, len(arr))
		for _, item := range arr {
			m := make(map[string]interface{}, len(item))
			for k, val := range item {
				m[k] = val
			}
			out = append(out, m)
		}
		return out
	default:
		return nil
	}
}

func asStringKeyedMap(v interface{}) map[string]interface{} {
	if v == nil {
		return nil
	}
	if m, ok := v.(map[string]interface{}); ok {
		return m
	}
	return nil
}

func cloneMap(in map[string]interface{}) map[string]interface{} {
	if in == nil {
		return nil
	}
	out := make(map[string]interface{}, len(in))
	for k, v := range in {
		out[k] = deepClone(v)
	}
	return out
}

func deepClone(v interface{}) interface{} {
	switch t := v.(type) {
	case map[string]interface{}:
		return cloneMap(t)
	case []interface{}:
		out := make([]interface{}, len(t))
		for i, item := range t {
			out[i] = deepClone(item)
		}
		return out
	default:
		return v
	}
}
