package model

import (
	"encoding/json"
	"strings"
)

// NormalizeJSONB coerces a value into valid PostgreSQL jsonb literal text.
func NormalizeJSONB(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "null"
	}
	if json.Valid([]byte(s)) {
		return s
	}
	b, err := json.Marshal(s)
	if err != nil {
		return "null"
	}
	return string(b)
}
