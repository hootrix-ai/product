package catalog

import (
	"strings"
	"unicode"
)

const maxQueryLen = 300

// BuildSearchQuery normalizes trace text for ClawHub search.
func BuildSearchQuery(traceText string) string {
	text := strings.TrimSpace(traceText)
	if text == "" {
		return ""
	}
	text = strings.ToLower(text)
	var b strings.Builder
	prevSpace := false
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '_' {
			if r == ' ' {
				if !prevSpace {
					b.WriteRune(' ')
					prevSpace = true
				}
				continue
			}
			prevSpace = false
			b.WriteRune(r)
		} else {
			if !prevSpace {
				b.WriteRune(' ')
				prevSpace = true
			}
		}
	}
	out := strings.TrimSpace(b.String())
	if len(out) > maxQueryLen {
		return out[:maxQueryLen]
	}
	return out
}
