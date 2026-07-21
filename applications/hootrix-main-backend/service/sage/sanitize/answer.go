// Package sanitize strips LLM-emitted pseudo tool call syntax from user-visible Sage text.
package sanitize

import (
	"regexp"
	"strings"
)

var (
	functionCallBlockRE = regexp.MustCompile(`(?is)<FunctionCall>.*?</FunctionCall>`)
	functionCallOpenRE  = regexp.MustCompile(`(?is)<FunctionCall>[\s\S]*$`)

	toolCallXMLBlockRE = regexp.MustCompile(`(?is)<tool_call>.*?</tool_call>`)
	toolCallXMLOpenRE  = regexp.MustCompile(`(?is)<tool_call>[\s\S]*$`)

	invokeBlockRE = regexp.MustCompile(`(?is)<invoke[^>]*>.*?</invoke>`)
	invokeOpenRE  = regexp.MustCompile(`(?is)<invoke[^>]*>[\s\S]*$`)

	// DSML (DeepSeek-style): < | | DSML | | tag ...> ... </ | | DSML | | tag>
	dsmlToolCallsBlockRE = regexp.MustCompile(`(?is)<\s*\|\s*\|\s*DSML\s*\|\s*\|\s*tool_calls\s*>.*?</\s*\|\s*\|\s*DSML\s*\|\s*\|\s*tool_calls\s*>`)
	dsmlInvokeBlockRE    = regexp.MustCompile(`(?is)<\s*\|\s*\|\s*DSML\s*\|\s*\|\s*invoke[^>]*>.*?</\s*\|\s*\|\s*DSML\s*\|\s*\|\s*invoke\s*>`)
	dsmlOpenRE           = regexp.MustCompile(`(?is)<\s*\|\s*\|\s*DSML\s*\|\s*\|[\s\S]*$`)
	dsmlTagRE            = regexp.MustCompile(`(?is)</?\s*\|\s*\|\s*DSML\s*\|\s*\|\s*[^>]+>`)

	toolXMLTagRE   = regexp.MustCompile(`(?is)</?tool(?:\s+[^>]*)?>`)
	paramTypeTagRE = regexp.MustCompile(`(?is)</?(?:string|int|integer|float|bool|number|parameter|arg|parameters)[^>]*>`)
	paramNameTagRE = regexp.MustCompile(`(?is)</?param(?:\s+[^>]*)?>`)
	toolNameLineRE = regexp.MustCompile(`(?i)tool_name:\s*[a-z0-9_]+`)

	jsonToolObjectRE = regexp.MustCompile(`(?is)\{[\s\n]*['"]?(?:tool|name)['"]?\s*:\s*['"][a-z][a-z0-9_]*['"][^\n]*\}`)
	fencedToolCodeRE = regexp.MustCompile("(?is)```(?:json|tool|tool_call|function_call)?\\s*\\n[\\s\\S]*?(?:\"(?:tool|name|tool_calls|arguments)\"|'(?:tool|name|arguments)'|<tool_call|<FunctionCall)[\\s\\S]*?```")
)

// Answer removes pseudo tool call markup and trims outer whitespace.
func Answer(text string) string {
	return strings.TrimSpace(AnswerRaw(text))
}

// AnswerRaw removes pseudo tool call markup without trimming (safe for streaming diffs).
func AnswerRaw(text string) string {
	if text == "" {
		return text
	}
	cleaned := functionCallBlockRE.ReplaceAllString(text, "")
	cleaned = functionCallOpenRE.ReplaceAllString(cleaned, "")
	cleaned = toolCallXMLBlockRE.ReplaceAllString(cleaned, "")
	cleaned = toolCallXMLOpenRE.ReplaceAllString(cleaned, "")
	cleaned = invokeBlockRE.ReplaceAllString(cleaned, "")
	cleaned = invokeOpenRE.ReplaceAllString(cleaned, "")
	cleaned = dsmlToolCallsBlockRE.ReplaceAllString(cleaned, "")
	cleaned = dsmlInvokeBlockRE.ReplaceAllString(cleaned, "")
	cleaned = dsmlOpenRE.ReplaceAllString(cleaned, "")
	cleaned = dsmlTagRE.ReplaceAllString(cleaned, "")
	cleaned = fencedToolCodeRE.ReplaceAllString(cleaned, "")
	cleaned = stripJSONToolObjects(cleaned)
	cleaned = jsonToolObjectRE.ReplaceAllString(cleaned, "")
	cleaned = toolXMLTagRE.ReplaceAllString(cleaned, "")
	cleaned = paramTypeTagRE.ReplaceAllString(cleaned, "")
	cleaned = paramNameTagRE.ReplaceAllString(cleaned, "")
	cleaned = toolNameLineRE.ReplaceAllString(cleaned, "")
	return stripTrailingPartialToolMarkup(cleaned)
}

// stripTrailingPartialToolMarkup removes an incomplete opening tool-call tag at the end (streaming safety).
func stripTrailingPartialToolMarkup(text string) string {
	idx := strings.LastIndex(text, "<")
	if idx < 0 {
		return text
	}
	tail := text[idx:]
	lower := strings.ToLower(tail)
	looksLike := strings.Contains(lower, "functioncall") ||
		strings.Contains(lower, "tool_call") ||
		strings.Contains(lower, "<invoke") ||
		strings.Contains(lower, "| | dsml") ||
		strings.Contains(lower, "dsml | |") ||
		strings.Contains(lower, "<tool") ||
		strings.Contains(lower, "tool_name:")
	if !looksLike && (strings.HasPrefix(lower, "< |") || tail == "<") {
		looksLike = true
	}
	if !looksLike {
		return text
	}
	return strings.TrimRight(text[:idx], " \t\r\n")
}

// Delta returns a sanitized streaming chunk; empty when the delta is only pseudo tool syntax.
func Delta(delta string) string {
	if ContainsPseudoToolMarkup(delta) {
		return ""
	}
	return AnswerRaw(delta)
}

// ContainsPseudoToolMarkup reports whether text likely contains model tool-call syntax.
func ContainsPseudoToolMarkup(text string) bool {
	if text == "" {
		return false
	}
	lower := strings.ToLower(text)
	markers := []string{
		"<functioncall",
		"<tool_call",
		"<tool name=",
		"<invoke",
		"<param name=",
		"tool_name:",
		"```tool",
		"```function_call",
		"| | dsml",
		"dsml | |",
	}
	for _, m := range markers {
		if strings.Contains(lower, m) {
			return true
		}
	}
	if jsonToolObjectRE.MatchString(text) {
		return true
	}
	if strings.Contains(text, `"tool"`) || strings.Contains(text, `'tool'`) {
		if strings.Contains(text, `"args"`) || strings.Contains(text, `'args'`) ||
			strings.Contains(text, `"arguments"`) || strings.Contains(text, `'arguments'`) {
			return true
		}
	}
	return false
}

// NeedsRepublish reports when streamed client text may differ from the sanitized final.
func NeedsRepublish(raw, sanitized string) bool {
	raw = strings.TrimSpace(raw)
	sanitized = strings.TrimSpace(sanitized)
	if sanitized == "" || raw == sanitized {
		return false
	}
	return ContainsPseudoToolMarkup(raw)
}

func stripJSONToolObjects(text string) string {
	for {
		idx := indexJSONToolKey(text)
		if idx < 0 {
			return text
		}
		start := strings.LastIndex(text[:idx], "{")
		if start < 0 {
			return text
		}
		end := matchingBraceEnd(text, start)
		if end < 0 {
			return text
		}
		text = text[:start] + text[end+1:]
	}
}

func indexJSONToolKey(text string) int {
	for _, key := range []string{`"tool"`, `'tool'`} {
		if i := strings.Index(text, key); i >= 0 {
			return i
		}
	}
	if i := strings.Index(text, `"name"`); i >= 0 {
		end := i + 240
		if end > len(text) {
			end = len(text)
		}
		chunk := text[i:end]
		if strings.Contains(chunk, `"arguments"`) || strings.Contains(chunk, `'arguments'`) {
			return i
		}
	}
	return -1
}

func matchingBraceEnd(text string, start int) int {
	if start >= len(text) || text[start] != '{' {
		return -1
	}
	depth := 0
	inString := false
	escaped := false
	for i := start; i < len(text); i++ {
		ch := text[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}
		switch ch {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}
