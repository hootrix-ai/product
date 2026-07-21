package rules

import (
	"strings"

	"hootrix-main-backend/service/sage/collector"
)

func scopeRef(bundle *collector.FeatureBundle) string {
	if bundle == nil {
		return ""
	}
	if tk := strings.TrimSpace(bundle.Scope.ThreadKey); tk != "" {
		return tk
	}
	if aid := strings.TrimSpace(bundle.Scope.AgentID); aid != "" {
		return aid
	}
	if tid := strings.TrimSpace(bundle.Scope.TraceID); tid != "" {
		return tid
	}
	return firstTraceID(bundle)
}

func scopeType(bundle *collector.FeatureBundle) string {
	if bundle == nil {
		return "trace"
	}
	if strings.TrimSpace(bundle.Scope.AgentID) != "" {
		return "agent"
	}
	if strings.TrimSpace(bundle.Scope.ThreadKey) != "" {
		return "thread"
	}
	if len(bundle.Traces) > 1 {
		return "thread"
	}
	return "trace"
}

func defaultOptimizationActions(bundle *collector.FeatureBundle, draftKind string) []Action {
	ref := scopeRef(bundle)
	st := scopeType(bundle)
	navPayload := map[string]any{"route": "/traces"}
	switch st {
	case "thread":
		navPayload["thread_key"] = ref
		if tid := firstTraceID(bundle); tid != "" {
			navPayload["trace_id"] = tid
		}
	case "agent":
		navPayload["route"] = "/sage"
		navPayload["agent_id"] = ref
	default:
		navPayload["trace_id"] = ref
	}
	return []Action{
		{ActionID: "copy_prompt_patch", Kind: "copy_text", LabelZH: "复制 Prompt 补丁", LabelEN: "Copy prompt patch", RiskTier: "low",
			Payload: map[string]any{"format": "markdown", "content": "## Suggested change\nApply " + draftKind + " to reduce tokens/latency.\n"},
			Preview: "复制后粘贴到 Agent 配置"},
		{ActionID: "open_evidence", Kind: "navigate", LabelZH: "查看证据", LabelEN: "View evidence", RiskTier: "read_only",
			Payload: navPayload},
	}
}
