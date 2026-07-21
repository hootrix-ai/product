package runtime

import (
	"encoding/json"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/stream"
	"hootrix-main-backend/service/sage/tools"
)

func (s *loopState) absorbObservation(toolName, content, locale, scopeKind string) {
	if s == nil {
		return
	}
	patch := extractFindings(toolName, content, locale, scopeKind)
	s.memory.MergeFindings(patch)
}

func (s *loopState) thinkMessages(base []llm.ChatMessage, locale string) []llm.ChatMessage {
	if s == nil {
		return sageloop.BuildThinkMessages(base, sageloop.WorkingMemory{}, locale)
	}
	return sageloop.BuildThinkMessages(base, s.memory, locale)
}

func (s *loopState) workingMemory() sageloop.WorkingMemory {
	if s == nil {
		return sageloop.WorkingMemory{}
	}
	return s.memory
}

func (s *loopState) promptLoopInput() promptLoopInput {
	if s == nil {
		return promptLoopInput{}
	}
	remaining := s.maxBudget - s.budget
	if remaining < 0 {
		remaining = 0
	}
	return promptLoopInput{
		Memory:          s.memory,
		AgentPlan:       s.agentPlan,
		FailureCount:    s.telemetry.DuplicateCalls,
		RemainingBudget: remaining,
	}
}

func extractFindings(toolName, content, locale, scopeKind string) sageloop.WorkingMemory {
	var mem sageloop.WorkingMemory
	mem.Checked = []string{toolCheckedCategory(toolName, locale, scopeKind)}

	trimmed := strings.TrimSpace(content)
	if trimmed == "" || strings.Contains(trimmed, `"error"`) {
		return mem
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
		mem.Findings = []string{truncateFinding(trimmed, 240)}
		extractServicesFromText(trimmed, &mem)
		return mem
	}

	switch toolName {
	case tools.NameDeepAnalysis:
		extractDeepAnalysis(payload, &mem)
	case tools.NameErrorSummary:
		extractErrorSummary(payload, &mem)
	case tools.NameLatencyStats:
		extractLatencyStats(payload, &mem)
	case tools.NameReadSpan:
		extractReadSpan(payload, &mem)
	case tools.NameScan, tools.NameSearch:
		extractScanSearch(payload, &mem)
	case tools.NameSearchKnowledge, tools.NameFetchURL:
		extractKnowledge(payload, &mem)
	case tools.NameTopTraces, tools.NameDailyCost, tools.NameBehaviorDelta, tools.NameFindTracesByMetadata:
		extractWorkspaceTool(toolName, payload, &mem)
	default:
		extractGeneric(payload, &mem)
	}
	return mem
}

func toolCheckedCategory(toolName, locale, scopeKind string) string {
	switch toolName {
	case tools.NameSearchKnowledge, tools.NameFetchURL:
		return "knowledge"
	case tools.NameSearchSkills, tools.NameSearchPlugins:
		return "skills"
	case tools.NameTopTraces, tools.NameDailyCost, tools.NameBehaviorDelta, tools.NameFindTracesByMetadata:
		return "workspace"
	case tools.NameDeepAnalysis:
		return "analysis"
	default:
		return stream.ScopeEvidenceCheckedLabel(locale, scopeKind)
	}
}

func extractDeepAnalysis(payload map[string]any, mem *sageloop.WorkingMemory) {
	findings, ok := payload["findings"].([]any)
	if !ok {
		return
	}
	for i, raw := range findings {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		title, _ := item["title"].(string)
		rc, _ := item["root_cause"].(string)
		if i == 0 {
			if rc != "" {
				mem.RootCause = truncateFinding(rc, 160)
			} else if title != "" {
				mem.RootCause = truncateFinding(title, 160)
			}
		}
		if patch, _ := item["best_fix_patch"].(string); strings.TrimSpace(patch) != "" {
			desc, _ := item["best_fix_description"].(string)
			if desc == "" {
				desc, _ = item["strategy_summary"].(string)
			}
			mem.Findings = append(mem.Findings, fmt.Sprintf("best fix: %s", truncateFinding(desc, 120)))
			continue
		}
		if title != "" {
			mem.Findings = append(mem.Findings, truncateFinding(title, 160))
		}
	}
}

func extractErrorSummary(payload map[string]any, mem *sageloop.WorkingMemory) {
	top, ok := payload["top_errors"].([]any)
	if !ok || len(top) == 0 {
		if alt, okAlt := payload["top_error_messages"].([]any); okAlt {
			top = alt
		}
	}
	if len(top) > 0 {
		if row, ok := top[0].(map[string]any); ok {
			msg, _ := row["message"].(string)
			if msg == "" {
				msg, _ = row["error"].(string)
			}
			if msg != "" {
				mem.Findings = append(mem.Findings, "top error: "+truncateFinding(msg, 160))
				if mem.RootCause == "" {
					mem.RootCause = truncateFinding(msg, 120)
				}
				extractServicesFromText(msg, mem)
			}
		}
	}
	failed := 0
	if n, ok := payload["failed_traces"].(float64); ok {
		failed = int(n)
	}
	if failed == 0 {
		failed = intFromPayloadMap(payload, "failed_trace_count")
	}
	if failed > 0 {
		mem.Findings = append(mem.Findings, fmt.Sprintf("failed traces: %d", failed))
		return
	}
	if stats, ok := payload["trace_stats"].(map[string]any); ok {
		spanCount := intFromPayloadMap(stats, "span_count")
		if spanCount > 0 {
			mem.Findings = append(mem.Findings, fmt.Sprintf(
				"trace stats: %d spans, %d llm, %d tools",
				spanCount,
				intFromPayloadMap(stats, "llm_calls"),
				intFromPayloadMap(stats, "tool_calls"),
			))
		}
	}
}

func intFromPayloadMap(payload map[string]any, key string) int {
	switch v := payload[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	default:
		return 0
	}
}

func extractLatencyStats(payload map[string]any, mem *sageloop.WorkingMemory) {
	if p95, ok := payload["p95_ms"].(float64); ok && p95 > 0 {
		mem.Findings = append(mem.Findings, fmt.Sprintf("p95 latency: %.0fms", p95))
	}
	if slow, ok := payload["slowest"].([]any); ok && len(slow) > 0 {
		if row, ok := slow[0].(map[string]any); ok {
			name, _ := row["name"].(string)
			if name != "" {
				mem.Findings = append(mem.Findings, "slowest span: "+name)
				mem.SuspectServices = append(mem.SuspectServices, name)
			}
		}
	}
}

func extractReadSpan(payload map[string]any, mem *sageloop.WorkingMemory) {
	name, _ := payload["name"].(string)
	if name == "" {
		name, _ = payload["span_name"].(string)
	}
	if name != "" {
		mem.Findings = append(mem.Findings, "read span: "+name)
	}
	if errMsg, _ := payload["error"].(string); errMsg != "" {
		mem.Findings = append(mem.Findings, "span error: "+truncateFinding(errMsg, 160))
		if mem.RootCause == "" {
			mem.RootCause = truncateFinding(errMsg, 120)
		}
		extractServicesFromText(errMsg, mem)
	}
}

func extractScanSearch(payload map[string]any, mem *sageloop.WorkingMemory) {
	if matches, ok := payload["matches"].([]any); ok {
		mem.Findings = append(mem.Findings, fmt.Sprintf("scan/search matches: %d", len(matches)))
	}
	if text, ok := payload["result"].(string); ok && text != "" {
		mem.Findings = append(mem.Findings, truncateFinding(text, 200))
		extractServicesFromText(text, mem)
	}
}

func extractKnowledge(payload map[string]any, mem *sageloop.WorkingMemory) {
	// Knowledge retrieval metadata stays in execution telemetry only — not user-facing findings.
	_ = payload
	_ = mem
}

func extractWorkspaceTool(toolName string, payload map[string]any, mem *sageloop.WorkingMemory) {
	switch toolName {
	case tools.NameTopTraces:
		extractTopTraces(payload, mem)
	case tools.NameBehaviorDelta:
		extractBehaviorDelta(payload, mem)
	case tools.NameDailyCost:
		extractDailyCost(payload, mem)
	default:
		if rows, ok := payload["results"].([]any); ok {
			mem.Findings = append(mem.Findings, fmt.Sprintf("%s rows: %d", toolName, len(rows)))
		}
		if count, ok := payload["count"].(float64); ok {
			mem.Findings = append(mem.Findings, fmt.Sprintf("%s count: %d", toolName, int(count)))
		}
	}
}

func extractTopTraces(payload map[string]any, mem *sageloop.WorkingMemory) {
	rows, ok := payload["rows"].([]any)
	if !ok || len(rows) == 0 {
		return
	}
	mem.Findings = append(mem.Findings, fmt.Sprintf("top traces: %d rows", len(rows)))
	row, ok := rows[0].(map[string]any)
	if !ok {
		return
	}
	model, _ := row["model"].(string)
	tokens := intFromAny(row["total_tokens"])
	errInfo, _ := row["error_info"].(string)
	parts := make([]string, 0, 3)
	if model != "" {
		parts = append(parts, "model="+model)
	}
	if tokens > 0 {
		parts = append(parts, fmt.Sprintf("tokens=%d", tokens))
	}
	if errInfo != "" {
		parts = append(parts, "error="+truncateFinding(errInfo, 80))
	}
	if len(parts) > 0 {
		line := "top trace: " + strings.Join(parts, ", ")
		mem.Findings = append(mem.Findings, line)
		if mem.RootCause == "" && errInfo != "" {
			mem.RootCause = truncateFinding(errInfo, 120)
		}
	}
}

func extractBehaviorDelta(payload map[string]any, mem *sageloop.WorkingMemory) {
	delta, ok := payload["delta"].(map[string]any)
	if !ok || len(delta) == 0 {
		return
	}
	prevMap, _ := payload["previous"].(map[string]any)
	currMap, _ := payload["current"].(map[string]any)
	bestKey := ""
	bestAbs := -1
	for k, v := range delta {
		n := intFromAny(v)
		absN := n
		if absN < 0 {
			absN = -absN
		}
		if absN > bestAbs {
			bestAbs = absN
			bestKey = k
		}
	}
	if bestKey == "" {
		return
	}
	prev := intFromAny(prevMap[bestKey])
	curr := intFromAny(currMap[bestKey])
	change := intFromAny(delta[bestKey])
	line := fmt.Sprintf("behavior delta %s: %d → %d (Δ%d)", bestKey, prev, curr, change)
	mem.Findings = append(mem.Findings, line)
	if mem.RootCause == "" {
		mem.RootCause = fmt.Sprintf("指标 %s 从 %d 变为 %d", bestKey, prev, curr)
	}
}

func extractDailyCost(payload map[string]any, mem *sageloop.WorkingMemory) {
	total := intFromAny(payload["total_tokens"])
	if total > 0 {
		mem.Findings = append(mem.Findings, fmt.Sprintf("daily cost total tokens: %d", total))
	}
	if days, ok := payload["tokens_by_day"].([]any); ok && len(days) > 0 {
		mem.Findings = append(mem.Findings, fmt.Sprintf("daily cost days: %d", len(days)))
	}
}

func intFromAny(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return 0
	}
}

func extractGeneric(payload map[string]any, mem *sageloop.WorkingMemory) {
	if msg, ok := payload["message"].(string); ok && msg != "" {
		mem.Findings = append(mem.Findings, truncateFinding(msg, 200))
	}
}

func extractServicesFromText(text string, mem *sageloop.WorkingMemory) {
	lower := strings.ToLower(text)
	candidates := []string{"gateway", "order", "payment", "auth", "api", "worker", "llm", "tool", "redis", "db", "database"}
	for _, c := range candidates {
		if strings.Contains(lower, c) {
			mem.SuspectServices = append(mem.SuspectServices, c)
		}
	}
}

func truncateFinding(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
