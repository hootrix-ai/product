package turn

import "strings"

func routeFastChat(c Context, userMsg string) bool {
	intent := ResolveIntent(c, userMsg)
	if intent != "chat" {
		return false
	}
	if isIdentityQuestionTurn(userMsg) || isSimpleChatMessage(userMsg) {
		return true
	}
	if c.Scoped() {
		return false
	}
	return false
}

func isSimpleChatMessage(msg string) bool {
	lower := strings.ToLower(strings.TrimSpace(msg))
	if lower == "" {
		return true
	}
	simple := []string{
		"hi", "hello", "hey", "thanks", "thank you", "你好", "谢谢", "嗨", "在吗",
		"/help", "help",
	}
	for _, s := range simple {
		if lower == s {
			return true
		}
	}
	if len([]rune(lower)) <= 12 && !strings.Contains(lower, "trace") && !strings.Contains(lower, "span") &&
		!strings.Contains(lower, "token") && !strings.Contains(lower, "cost") {
		runes := []rune(lower)
		if len(runes) <= 8 {
			return true
		}
	}
	return false
}
