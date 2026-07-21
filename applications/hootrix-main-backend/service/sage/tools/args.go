package tools

import (
	"encoding/json"
	"strconv"
	"strings"
)

// ParseArgs unmarshals LLM tool-call JSON arguments.
func ParseArgs(raw string) map[string]any {
	out := map[string]any{}
	if strings.TrimSpace(raw) == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

// IntArg reads a positive integer tool argument with a default.
func IntArg(args map[string]any, key string, def int) int {
	switch v := args[key].(type) {
	case float64:
		if v > 0 {
			return int(v)
		}
	case json.Number:
		if n, err := v.Int64(); err == nil && n > 0 {
			return int(n)
		}
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 {
			return n
		}
	}
	return def
}

// StrArg reads a non-empty string tool argument with a default.
func StrArg(args map[string]any, key, def string) string {
	if v, ok := args[key].(string); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return def
}

// SearchPatternArg reads pattern/keyword/query aliases used by scan/search tools.
func SearchPatternArg(args map[string]any) string {
	for _, key := range []string{"pattern", "keyword", "query"} {
		if v := StrArg(args, key, ""); v != "" {
			return v
		}
	}
	return ""
}
