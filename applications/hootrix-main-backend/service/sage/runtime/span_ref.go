package runtime

import (
	"regexp"
	"strings"
)

var spanIDTokenRe = regexp.MustCompile(`(?i)(?:span[_-]?id[=:\s]+)?([a-z0-9][a-z0-9._-]{5,})`)

// extractSpanRef pulls a span identifier from explicit intent or user message.
func extractSpanRef(msg, explicitIntent string) string {
	switch strings.TrimSpace(strings.ToLower(explicitIntent)) {
	case "read_span", "span":
		if ref := spanRefFromMessage(msg); ref != "" {
			return ref
		}
	}

	trimmed := strings.TrimSpace(msg)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "/span") {
		parts := strings.Fields(trimmed)
		if len(parts) >= 2 {
			return strings.Trim(parts[1], `"'`)
		}
	}

	for _, prefix := range []string{
		"read span ", "expand span ", "show span ", "open span ",
		"展开 span ", "查看 span ", "读取 span ", "展开span ", "查看span ",
	} {
		if idx := strings.Index(lower, prefix); idx >= 0 {
			rest := strings.TrimSpace(trimmed[idx+len(prefix):])
			if rest != "" {
				if token := strings.Fields(rest); len(token) > 0 {
					return strings.Trim(strings.Trim(token[0], `"'`), "，,")
				}
			}
		}
	}

	if strings.Contains(lower, "span") {
		if m := spanIDTokenRe.FindStringSubmatch(msg); len(m) >= 2 {
			return m[1]
		}
	}
	return ""
}

func spanRefFromMessage(msg string) string {
	trimmed := strings.TrimSpace(msg)
	if strings.HasPrefix(strings.ToLower(trimmed), "/span") {
		parts := strings.Fields(trimmed)
		if len(parts) >= 2 {
			return strings.Trim(parts[1], `"'`)
		}
		return ""
	}
	if m := spanIDTokenRe.FindStringSubmatch(msg); len(m) >= 2 {
		return m[1]
	}
	parts := strings.Fields(trimmed)
	if len(parts) == 1 {
		return strings.Trim(parts[0], `"'`)
	}
	return ""
}
