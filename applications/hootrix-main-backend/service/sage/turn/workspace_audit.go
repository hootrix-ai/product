package turn

import "strings"

// ComplexityWorkspaceAudit is a deterministic workspace observability batch + single evidence pass.
const ComplexityWorkspaceAudit TaskComplexity = "workspace_audit"

// LooksLikeWorkspaceOperationalStatus detects unscoped workspace health / ops summary questions.
func LooksLikeWorkspaceOperationalStatus(c Context, userMsg string) bool {
	if c.Scoped() {
		return false
	}
	intent := ResolveIntent(c, userMsg)
	if isProductKnowledgeAnswerTurn(userMsg, intent) {
		return false
	}
	lower := stringsToLowerTrim(userMsg)
	phrases := []string{
		"运行情况", "运行状况", "运行怎么样", "运行如何", "运作情况", "运作状况",
		"整体情况", "整体状况", "最近情况", "最近状况",
		"how is it running", "operating status", "operational status", "system health",
	}
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	hasRecent := strings.Contains(lower, "最近") || strings.Contains(lower, "recent")
	asksHow := strings.Contains(lower, "怎么样") || strings.Contains(lower, "如何") ||
		strings.Contains(lower, "怎样") || strings.Contains(lower, "how is") || strings.Contains(lower, "how are")
	return hasRecent && asksHow && (strings.Contains(lower, "运行") || strings.Contains(lower, "情况") || strings.Contains(lower, "状况"))
}

// looksLikeWorkspaceTraceAudit detects unscoped trace/observability health questions that
// should use batched tools instead of the full planner + multi-round investigate loop.
func looksLikeWorkspaceTraceAudit(c Context, userMsg string) bool {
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
	for _, w := range []string{"trace", "traces", "span", "spans", "观测", "observability"} {
		if strings.Contains(lower, w) {
			return true
		}
	}
	hasRecent := strings.Contains(lower, "最近") || strings.Contains(lower, "recent")
	hasProblem := strings.Contains(lower, "问题") || strings.Contains(lower, "problem") || strings.Contains(lower, "issue")
	hasOptimize := looksLikeOptimizeOrFix(userMsg)
	hasAnalyze := strings.Contains(lower, "分析") || strings.Contains(lower, "analyze") || strings.Contains(lower, "analysis")
	return hasRecent && (hasProblem || hasOptimize) && (hasAnalyze || hasOptimize)
}

// WorkspaceAuditBatch returns the fixed observability tool sequence for workspace audits.
func WorkspaceAuditBatch(userMsg string) []ExecutionSpec {
	days := parseDaysFromMessage(userMsg, 7)
	return []ExecutionSpec{
		{Tool: toolTopTraces, Args: map[string]any{"limit": 5, "sort": "tokens"}},
		{Tool: toolErrorSummary, Args: map[string]any{"days": days}},
		{Tool: toolLatencyStats, Args: map[string]any{"days": days, "limit": 5}},
		{Tool: toolBehaviorDelta, Args: map[string]any{"days": days}},
	}
}

func planWorkspaceAudit(c Context, userMsg, intent string) ExecutionPlan {
	p := ExecutionPlan{
		Mode:           ModeAgentic,
		Complexity:     ComplexityWorkspaceAudit,
		NeedPrefetch:   false,
		NeedPlanner:    false,
		MaxRounds:      0,
		ToolBudget:     defaultToolBudget,
		Confidence:     0.92,
		AllowWeb:       false,
		ExecutionBatch: WorkspaceAuditBatch(userMsg),
	}
	return finishPlan(p, c, userMsg, intent)
}
