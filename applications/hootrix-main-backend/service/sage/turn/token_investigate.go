package turn

import "strings"

// looksLikeTokenCostInvestigation detects unscoped why/root-cause questions about token spend spikes.
func looksLikeTokenCostInvestigation(c Context, userMsg string) bool {
	if c.Scoped() {
		return false
	}
	intent := ResolveIntent(c, userMsg)
	if isProductKnowledgeAnswerTurn(userMsg, intent) {
		return false
	}
	if !looksLikeInvestigation(userMsg) {
		return false
	}
	lower := stringsToLowerTrim(userMsg)
	tokenTerms := []string{
		"token", "tokens", "用量", "消耗", "花费", "cost", "spend", "billing",
	}
	for _, term := range tokenTerms {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return false
}

// TokenCostInvestigationBatch returns tools for token spike / cost drift root-cause analysis.
func TokenCostInvestigationBatch(userMsg string) []ExecutionSpec {
	days := parseDaysFromMessage(userMsg, 14)
	if days < 14 {
		days = 14
	}
	return []ExecutionSpec{
		{Tool: toolDailyCost, Args: map[string]any{"days": days}},
		{Tool: toolBehaviorDelta, Args: map[string]any{"days": days}},
		{Tool: toolTopTraces, Args: map[string]any{"limit": 10, "sort": "tokens"}},
	}
}

func planTokenCostInvestigation(c Context, userMsg, intent string) ExecutionPlan {
	p := ExecutionPlan{
		Mode:           ModeAgentic,
		Complexity:     ComplexityWorkspaceAudit,
		NeedPrefetch:   false,
		NeedPlanner:    false,
		MaxRounds:      0,
		ToolBudget:     defaultToolBudget,
		Confidence:     0.92,
		AllowWeb:       false,
		ExecutionBatch: TokenCostInvestigationBatch(userMsg),
	}
	return finishPlan(p, c, userMsg, intent)
}
