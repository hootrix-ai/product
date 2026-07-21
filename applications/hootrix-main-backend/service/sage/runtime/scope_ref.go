package runtime

import (
	"regexp"
	"strings"
)

// ScopeRefKind identifies which observability entity the user named in prose.
type ScopeRefKind string

const (
	ScopeRefTrace  ScopeRefKind = "trace"
	ScopeRefSpan   ScopeRefKind = "span"
	ScopeRefThread ScopeRefKind = "thread"
)

var (
	traceUUIDRe     = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	traceIDLabelRe  = regexp.MustCompile(`(?i)trace[\s_-]*id\s*[:=＝]\s*`)
	spanIDLabelRe   = regexp.MustCompile(`(?i)span[\s_-]*id\s*[:=＝]\s*`)
	threadIDLabelRe = regexp.MustCompile(`(?i)(?:thread[\s_-]*id|thread[\s_-]*key|会话[\s_-]*id)\s*[:=＝]\s*`)
)

var (
	spanIDKeys   = []string{"span_id:", "span id:", "span_id=", "span id="}
	traceIDKeys  = []string{"trace_id:", "trace id:", "trace_id=", "trace id="}
	threadIDKeys = []string{"thread_id:", "thread id:", "thread_key:", "thread key:", "thread_id=", "thread id=", "thread_key=", "thread key=", "会话id:", "会话 id:", "会话id=", "会话 id="}
)

// extractScopeRefFromMessage resolves explicit thread / trace / span references in user prose.
// Span and thread labels take precedence over trace; bare UUIDs use nearby keywords.
func extractScopeRefFromMessage(msg string) (ScopeRefKind, string) {
	trimmed := strings.TrimSpace(msg)
	if trimmed == "" {
		return "", ""
	}
	lower := strings.ToLower(trimmed)

	if strings.HasPrefix(lower, "/trace") {
		parts := strings.Fields(trimmed)
		if len(parts) >= 2 {
			if id := normalizeScopeUUID(parts[1]); id != "" {
				return ScopeRefTrace, id
			}
		}
	}
	if strings.HasPrefix(lower, "/span") {
		parts := strings.Fields(trimmed)
		if len(parts) >= 2 {
			if id := normalizeScopeUUID(parts[1]); id != "" {
				return ScopeRefSpan, id
			}
		}
	}

	if id := extractLabeledScopeID(trimmed, "span", spanIDKeys); id != "" {
		return ScopeRefSpan, id
	}
	if id := extractLabeledScopeID(trimmed, "thread", threadIDKeys); id != "" {
		return ScopeRefThread, id
	}
	if id := extractLabeledScopeID(trimmed, "trace", traceIDKeys); id != "" {
		return ScopeRefTrace, id
	}

	if uuid := traceUUIDRe.FindString(trimmed); uuid != "" {
		uuid = strings.ToLower(uuid)
		if strings.Contains(lower, "span") {
			return ScopeRefSpan, uuid
		}
		if strings.Contains(lower, "thread") || strings.Contains(lower, "会话") {
			return ScopeRefThread, uuid
		}
		return ScopeRefTrace, uuid
	}
	return "", ""
}

func extractLabeledScopeID(msg, kind string, keys []string) string {
	normalized := msg
	switch kind {
	case "span":
		normalized = spanIDLabelRe.ReplaceAllString(msg, "span_id=")
	case "thread":
		normalized = threadIDLabelRe.ReplaceAllString(msg, "thread_key=")
	case "trace":
		normalized = traceIDLabelRe.ReplaceAllString(msg, "trace_id=")
	}
	normalizedLower := strings.ToLower(normalized)
	lower := strings.ToLower(msg)
	for _, key := range keys {
		search := lower
		src := msg
		if strings.Contains(normalizedLower, key) {
			search = normalizedLower
			src = normalized
		}
		if idx := strings.Index(search, key); idx >= 0 {
			token := firstScopeToken(strings.TrimSpace(src[idx+len(key):]))
			if token == "" {
				continue
			}
			if traceUUIDRe.MatchString(token) {
				return strings.ToLower(token)
			}
			return token
		}
	}
	return ""
}

func firstScopeToken(rest string) string {
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return ""
	}
	if strings.HasPrefix(rest, `"`) || strings.HasPrefix(rest, `'`) {
		q := rest[0]
		if end := strings.IndexByte(rest[1:], q); end >= 0 {
			return strings.TrimSpace(rest[1 : 1+end])
		}
	}
	if fields := strings.Fields(rest); len(fields) > 0 {
		return normalizeScopeToken(fields[0])
	}
	return normalizeScopeToken(rest)
}

func normalizeScopeToken(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.Trim(raw, `"'`)
	for _, ch := range []string{"，", ",", "。", ";", "；"} {
		raw = strings.TrimSuffix(raw, ch)
	}
	return strings.TrimSpace(raw)
}

func normalizeScopeUUID(raw string) string {
	raw = normalizeScopeToken(raw)
	if raw == "" {
		return ""
	}
	if traceUUIDRe.MatchString(raw) {
		return strings.ToLower(raw)
	}
	return ""
}

// extractTraceIDFromMessage returns a trace UUID only when the user meant a trace/message id.
func extractTraceIDFromMessage(msg string) string {
	kind, id := extractScopeRefFromMessage(msg)
	if kind == ScopeRefTrace {
		return id
	}
	return ""
}

func extractSpanIDFromMessage(msg string) string {
	kind, id := extractScopeRefFromMessage(msg)
	if kind == ScopeRefSpan {
		return id
	}
	return ""
}

func extractThreadKeyFromMessage(msg string) string {
	kind, id := extractScopeRefFromMessage(msg)
	if kind == ScopeRefThread {
		return id
	}
	return ""
}
