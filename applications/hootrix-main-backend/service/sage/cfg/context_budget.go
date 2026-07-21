package cfg

import (
	"os"
	"strconv"
	"strings"
)

const defaultContextWindow = 128_000

// modelContextPrefixes maps model name prefixes to context window sizes (tokens).
// Longest matching prefix wins.
var modelContextPrefixes = []struct {
	prefix string
	window int
}{
	{"gpt-4o-mini", 128_000},
	{"gpt-4o", 128_000},
	{"gpt-4-turbo", 128_000},
	{"gpt-4", 128_000},
	{"gpt-3.5-turbo", 16_000},
	{"gpt-5-nano", 128_000},
	{"gpt-5-mini", 128_000},
	{"gpt-5", 128_000},
	{"o1-mini", 128_000},
	{"o1", 128_000},
	{"claude-3-5-haiku", 200_000},
	{"claude-3-5-sonnet", 200_000},
	{"claude-3-haiku", 200_000},
	{"claude-3-sonnet", 200_000},
	{"claude-3-opus", 200_000},
	{"claude-sonnet-4", 200_000},
	{"claude-haiku-4", 200_000},
	{"deepseek-chat", 64_000},
	{"deepseek-reasoner", 64_000},
	{"deepseek", 64_000},
	{"gemini-2.0", 1_000_000},
	{"gemini-1.5", 1_000_000},
	{"gemini", 128_000},
}

// InferContextWindow returns a heuristic context window for a model name.
func InferContextWindow(model string) int {
	model = strings.ToLower(strings.TrimSpace(model))
	if model == "" {
		return defaultContextWindow
	}
	bestLen := -1
	best := defaultContextWindow
	for _, entry := range modelContextPrefixes {
		if strings.HasPrefix(model, entry.prefix) && len(entry.prefix) > bestLen {
			best = entry.window
			bestLen = len(entry.prefix)
		}
	}
	return best
}

// EffectiveContextTokens returns profile override or model heuristic.
func (p LLMProfile) EffectiveContextTokens() int {
	if p.ContextTokens > 0 {
		return p.ContextTokens
	}
	return InferContextWindow(p.Model)
}

func loadAgenticToolsThreshold() int {
	const def = 50_000
	raw := strings.TrimSpace(os.Getenv("SAGE_AGENTIC_TOOLS_THRESHOLD_TOKENS"))
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1000 {
		return def
	}
	return n
}
