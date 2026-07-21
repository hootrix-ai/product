package playbook

import (
	"strings"
)

var technicalLeakPatterns = []string{
	"exec", "bash", "shell", "loop_alerts", "span ", "tool_call",
	"semantic", "agent_loop_ratio", "task_complexity=", "thinking=",
	" ×", "×", "read ", " write", "tool ", "tool\"", "tool'",
}

// isTechnicalUserText returns true when text leaks L1 observability jargon into user-facing fields.
func isTechnicalUserText(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	if lower == "" {
		return false
	}
	for _, p := range technicalLeakPatterns {
		if strings.Contains(lower, p) {
			return true
		}
	}
	if strings.Contains(s, "loop_alerts=") || strings.Contains(s, "bloat=") {
		return true
	}
	return false
}

func symptomsTechnical(items []string) bool {
	for _, s := range items {
		if isTechnicalUserText(s) {
			return true
		}
	}
	return false
}
