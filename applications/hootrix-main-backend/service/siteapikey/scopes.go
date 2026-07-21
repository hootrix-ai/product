package siteapikey

import (
	"encoding/json"
	"strings"
)

const (
	ScopeTraceIngest = "trace:ingest"
	ScopeTraceRead   = "trace:read"
)

// DefaultScopes is assigned to newly created API keys (Device Auth / manual create).
func DefaultScopes() []string {
	return []string{ScopeTraceIngest}
}

func FormatScopes(scopes []string) string {
	if len(scopes) == 0 {
		scopes = DefaultScopes()
	}
	b, err := json.Marshal(scopes)
	if err != nil {
		return `["trace:ingest"]`
	}
	return string(b)
}

func ParseScopes(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultScopes()
	}
	var scopes []string
	if err := json.Unmarshal([]byte(raw), &scopes); err != nil {
		return DefaultScopes()
	}
	out := make([]string, 0, len(scopes))
	for _, s := range scopes {
		if t := strings.TrimSpace(s); t != "" {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return DefaultScopes()
	}
	return out
}

func HasScope(scopes []string, required string) bool {
	required = strings.TrimSpace(required)
	if required == "" {
		return true
	}
	for _, s := range scopes {
		if strings.TrimSpace(s) == required {
			return true
		}
	}
	return false
}
