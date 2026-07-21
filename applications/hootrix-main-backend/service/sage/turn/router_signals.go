package turn

import "strings"

func intentRequiresAgentic(intent string) bool {
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "analyze", "improve", "deep_analysis", "analysis", "read_span", "span":
		return true
	default:
		return false
	}
}

func intentRequiresWorkspaceTools(intent string) bool {
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "daily_cost", "cost", "top_traces", "top", "behavior_delta", "drift":
		return true
	default:
		return false
	}
}

func intentRequiresSkillTools(intent string) bool {
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "skill_discovery", "skills":
		return true
	default:
		return false
	}
}

func intentRequiresPluginTools(intent string) bool {
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "plugin_discovery", "plugins":
		return true
	default:
		return false
	}
}

// IntentRequiresEvidenceResponse reports intents that ROUTER maps to evidence-shaped answers.
func IntentRequiresEvidenceResponse(intent string) bool {
	return intentRequiresEvidenceResponse(intent)
}

func intentRequiresEvidenceResponse(intent string) bool {
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "deep_analysis", "analyze", "improve", "analysis",
		"behavior_delta", "drift", "read_span", "span":
		return true
	default:
		return false
	}
}

// RequiresToolExecution reports messages that must drive tool calls in the agent loop.
func RequiresToolExecution(userMsg string) bool {
	if IsFollowUpContinuation(userMsg) || IsAnalyticalFollowUp(userMsg) {
		return true
	}
	intent := ClassifyIntent(userMsg, "")
	if _, ok := intentBaseComplexity(intent, Context{}); ok {
		return intentRequiresDirectTool(intent)
	}
	return looksLikeInvestigation(userMsg)
}

func intentRequiresDirectTool(intent string) bool {
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "daily_cost", "cost", "top_traces", "top", "behavior_delta", "drift",
		"read_span", "span", "input_tokens",
		"skill_discovery", "skills", "plugin_discovery", "plugins":
		return true
	default:
		return false
	}
}

// IsFollowUpContinuation reports explicit continuation phrasing from follow-up chips.
func IsFollowUpContinuation(msg string) bool {
	trimmed := strings.TrimSpace(msg)
	lower := strings.ToLower(trimmed)
	return strings.HasPrefix(trimmed, "请继续：") || strings.HasPrefix(trimmed, "请继续:") ||
		strings.HasPrefix(lower, "next:")
}

// IsAnalyticalFollowUp reports analytical follow-up phrasing that needs tools.
func IsAnalyticalFollowUp(msg string) bool {
	lower := stringsToLowerTrim(msg)
	if strings.Contains(lower, "input token") || strings.Contains(lower, "output token") {
		return true
	}
	if strings.Contains(lower, "token") && (strings.Contains(lower, "占比") || strings.Contains(lower, "top")) {
		return true
	}
	return IsTopTracesPhrase(lower) || IsDailyCostPhrase(lower) || IsBehaviorDeltaPhrase(lower)
}

func messageContainsHTTPURL(msg string) bool {
	lower := strings.ToLower(msg)
	return strings.Contains(lower, "http://") || strings.Contains(lower, "https://")
}

// IsProductConfigurationQuestion reports how-to configure / tune Agent runtime settings.
func IsProductConfigurationQuestion(msg string) bool {
	lower := stringsToLowerTrim(msg)
	if lower == "" {
		return false
	}
	phrases := []string{
		"max_history", "summary memory", "memory summary", "compaction", "裁剪",
		"history turn", "context window", "openclaw.json", "soul.md", "agents.list",
		"怎么配置", "如何配置", "怎样配置", "怎么设置", "如何设置", "具体怎么",
		"how to configure", "how to setup", "how to set", "configure", "configuration",
	}
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

func messageNeedsProductKnowledge(msg string) bool {
	lower := stringsToLowerTrim(msg)
	if lower == "" {
		return false
	}
	keywords := []string{
		"openclaw", "clawhub", "claw hub", "gateway", "skill", "skills", "plugin", "plugins",
		"onboard", "install", "setup", "configure", "configuration", "channel", "telegram",
		"whatsapp", "discord", "slack", "imessage", "matrix", "msteams", "feishu",
	"安装", "配置", "技能", "插件", "网关", "频道", "通道", "模型", "model",
		"skill.md", "clawhub.ai", "docs.openclaw",
		"summary memory", "max_history", "compaction", "memory", "history turn", "context window",
	}
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func stringsToLowerTrim(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// MessageNeedsProductKnowledge reports OpenClaw / ClawHub product doc phrasing.
func MessageNeedsProductKnowledge(msg string) bool {
	return messageNeedsProductKnowledge(msg)
}
