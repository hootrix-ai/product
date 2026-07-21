package turn

import "strings"

// ClassifyIntent derives a hint label from slash commands, explicit intent, or rule fast-path.
// Skill/Plugin catalog intents use ClassifyCatalogIntentRules; ambiguous cases are resolved
// at runtime via LLM (see runtime.resolveTurnIntentHybrid).
func ClassifyIntent(msg, explicitIntent string) string {
	switch strings.TrimSpace(strings.ToLower(explicitIntent)) {
	case "deep_analysis", "analyze", "improve", "analysis":
		return "deep_analysis"
	case "top_traces", "top":
		return "top_traces"
	case "daily_cost", "cost":
		return "daily_cost"
	case "behavior_delta", "drift":
		return "behavior_delta"
	case "read_span", "span":
		return "read_span"
	case "create_skill":
		return "create_skill"
	case "discover_skill", "skill_discovery", "skills":
		return "skill_discovery"
	case "discover_plugin", "plugin_discovery", "plugins":
		return "plugin_discovery"
	case "chat":
		return "chat"
	}

	trimmed := strings.TrimSpace(msg)
	lower := strings.ToLower(trimmed)

	if strings.HasPrefix(lower, "/analyze") || strings.HasPrefix(lower, "/improve") {
		return "deep_analysis"
	}
	if strings.HasPrefix(lower, "/cost") {
		return "daily_cost"
	}
	if strings.HasPrefix(lower, "/top") {
		return "top_traces"
	}
	if strings.HasPrefix(lower, "/drift") {
		return "behavior_delta"
	}
	if strings.HasPrefix(lower, "/span") {
		return "read_span"
	}

	if isDeepAnalysisPhrase(lower) {
		return "deep_analysis"
	}
	if isDailyCostPhrase(lower) {
		return "daily_cost"
	}
	if isInputTokenPhrase(lower) {
		return "input_tokens"
	}
	if isSpanAnalysisPhrase(lower) {
		return "read_span"
	}
	if isTopTracesPhrase(lower) {
		return "top_traces"
	}
	if isBehaviorDeltaPhrase(lower) {
		return "behavior_delta"
	}

	if ci, hit := ClassifyCatalogIntentRules(trimmed); hit {
		return MapCatalogIntentToRuntime(ci)
	}

	return "chat"
}

// ResolveIntent returns explicit or inferred intent for a turn.
func ResolveIntent(c Context, userMsg string) string {
	intent := strings.TrimSpace(c.Intent)
	if intent != "" {
		if IsCreateSkillIntent(intent) || intent == "skill_discovery" || intent == "plugin_discovery" {
			return intent
		}
		return ClassifyIntent(userMsg, intent)
	}
	return ClassifyIntent(userMsg, "")
}

func isDeepAnalysisIntent(intent string) bool {
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "analyze", "improve", "deep_analysis", "analysis":
		return true
	default:
		return false
	}
}

func isDeepAnalysisPhrase(lower string) bool {
	phrases := []string{
		"深度分析", "deep analysis", "run deep analysis", "run_deep_analysis",
		"可执行的优化建议", "actionable optimization", "analyze this trace",
		"analyze this thread", "对比实验", "降本增效",
	}
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

func isDailyCostPhrase(lower string) bool {
	if strings.Contains(lower, "每日") && strings.Contains(lower, "token") {
		return true
	}
	if strings.Contains(lower, "最近") && strings.Contains(lower, "天") &&
		(strings.Contains(lower, "token") || strings.Contains(lower, "花费") || strings.Contains(lower, "花了") || strings.Contains(lower, "cost")) {
		return true
	}
	hasDaily := strings.Contains(lower, "每天") || strings.Contains(lower, "daily") || strings.Contains(lower, "每日") ||
		strings.Contains(lower, "按天") || strings.Contains(lower, "breakdown")
	hasCost := strings.Contains(lower, "花费") || strings.Contains(lower, "cost") || strings.Contains(lower, "spend") || strings.Contains(lower, "花了")
	hasToken := strings.Contains(lower, "token")
	return hasDaily && (hasCost || hasToken)
}

func isSpanAnalysisPhrase(lower string) bool {
	if strings.Contains(lower, "span id") || strings.Contains(lower, "span_id") || strings.Contains(lower, "执行步骤") {
		return strings.Contains(lower, "分析") || strings.Contains(lower, "analyze") || strings.Contains(lower, "查看")
	}
	return false
}

func isTopTracesPhrase(lower string) bool {
	if strings.Contains(lower, "哪些 trace") || strings.Contains(lower, "which traces") {
		return true
	}
	hasRank := strings.Contains(lower, "top") || strings.Contains(lower, "最高") || strings.Contains(lower, "最多")
	hasTarget := strings.Contains(lower, "trace") || strings.Contains(lower, "链路")
	hasToken := strings.Contains(lower, "token") || strings.Contains(lower, "消耗")
	if hasRank && hasToken && (hasTarget || strings.Contains(lower, "input token") || strings.Contains(lower, "output token")) {
		return true
	}
	return hasRank && hasTarget && hasToken
}

func isInputTokenPhrase(lower string) bool {
	if strings.Contains(lower, "input token") || strings.Contains(lower, "input tokens") {
		return true
	}
	if strings.Contains(lower, "input_token") || strings.Contains(lower, "input_tokens") {
		return true
	}
	if strings.Contains(lower, "prompt token") || strings.Contains(lower, "prompt tokens") {
		return true
	}
	hasInput := strings.Contains(lower, "输入") && strings.Contains(lower, "token")
	hasPrompt := strings.Contains(lower, "prompt") && strings.Contains(lower, "token")
	hasSpan := strings.Contains(lower, "span")
	hasRank := strings.Contains(lower, "最高") || strings.Contains(lower, "最多") || strings.Contains(lower, "top") ||
		strings.Contains(lower, "哪些") || strings.Contains(lower, "which")
	return (hasInput || hasPrompt) && (hasSpan || hasRank)
}

func isBehaviorDeltaPhrase(lower string) bool {
	phrases := []string{
		"行为漂移", "behavior drift", "tool usage changed", "工具调用变化", "usage delta", "哪些工具变多了",
	}
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

// IsSkillCreationQuestion reports custom skill authoring questions (rule fast-path only).
func IsSkillCreationQuestion(msg string) bool {
	ci, hit := ClassifyCatalogIntentRules(msg)
	return hit && ci == CatalogCreateSkill
}

// IsSkillDiscoveryPhrase reports skill marketplace discovery (rule fast-path only).
func IsSkillDiscoveryPhrase(lower string) bool {
	ci, hit := ClassifyCatalogIntentRules(lower)
	return hit && ci == CatalogDiscoverSkill
}

// IsPluginDiscoveryPhrase reports plugin marketplace discovery (rule fast-path only).
func IsPluginDiscoveryPhrase(lower string) bool {
	ci, hit := ClassifyCatalogIntentRules(lower)
	return hit && ci == CatalogDiscoverPlugin
}

// IsDeepAnalysisPhrase reports deep-analysis phrasing (excluding generic "分析").
func IsDeepAnalysisPhrase(lower string) bool { return isDeepAnalysisPhrase(lower) }

// IsDailyCostPhrase reports daily cost / token spend phrasing.
func IsDailyCostPhrase(lower string) bool { return isDailyCostPhrase(lower) }

// IsTopTracesPhrase reports top-traces ranking phrasing.
func IsTopTracesPhrase(lower string) bool { return isTopTracesPhrase(lower) }

// IsBehaviorDeltaPhrase reports tool-usage drift phrasing.
func IsBehaviorDeltaPhrase(lower string) bool { return isBehaviorDeltaPhrase(lower) }
