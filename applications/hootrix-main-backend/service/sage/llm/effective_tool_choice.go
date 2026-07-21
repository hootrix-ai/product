package llm

import "strings"

// EffectiveToolChoice maps requested tool_choice to what the provider accepts.
// DeepSeek V4 (thinking mode by default) rejects tool_choice "required" and specific
// function dicts on /v1/chat/completions — use "auto" and rely on loop nudges instead.
func EffectiveToolChoice(model, requested string) string {
	choice := strings.TrimSpace(requested)
	if choice == "" {
		choice = "auto"
	}
	if !deepSeekV4ThinkingModel(model) {
		return choice
	}
	switch choice {
	case "required", "any":
		return "auto"
	default:
		return choice
	}
}

func deepSeekV4ThinkingModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	return strings.HasPrefix(m, "deepseek-v4-") || m == "deepseek-v4"
}
