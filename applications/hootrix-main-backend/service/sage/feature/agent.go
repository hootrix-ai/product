package feature

import (
	"encoding/json"
	"strings"

	"hootrix-main-backend/service/sage/collector"
)

// AgentMetrics aggregates signals across threads for one OpenClaw agent.
type AgentMetrics struct {
	AgentID           string `json:"agent_id"`
	ThreadCount       int    `json:"thread_count"`
	TraceCount        int    `json:"trace_count"`
	ErrorTraceCount   int    `json:"error_trace_count"`
	AvgTokensPerTrace int64  `json:"avg_tokens_per_trace"`
}

// ExtractAgentMetrics summarizes an agent-scoped bundle.
func ExtractAgentMetrics(bundle *collector.FeatureBundle) AgentMetrics {
	out := AgentMetrics{AgentID: strings.TrimSpace(bundleScopeAgent(bundle))}
	if bundle == nil {
		return out
	}
	threadSet := map[string]struct{}{}
	var totalTokens int64
	for _, tr := range bundle.Traces {
		out.TraceCount++
		totalTokens += tr.TotalTokens
		if tr.ErrorInfo != "" {
			out.ErrorTraceCount++
		}
		tk := strings.TrimSpace(tr.ThreadID)
		if tk != "" {
			threadSet[tk] = struct{}{}
		}
	}
	out.ThreadCount = len(threadSet)
	if out.TraceCount > 0 {
		out.AvgTokensPerTrace = totalTokens / int64(out.TraceCount)
	}
	if out.AgentID == "" && len(bundle.Traces) > 0 {
		out.AgentID = parseAgentFromMetadata(bundle.Traces[0].MetadataJSON)
	}
	return out
}

func bundleScopeAgent(bundle *collector.FeatureBundle) string {
	if bundle == nil {
		return ""
	}
	return strings.TrimSpace(bundle.Scope.AgentID)
}

func parseAgentFromMetadata(metadataJSON string) string {
	metadataJSON = strings.TrimSpace(metadataJSON)
	if metadataJSON == "" {
		return ""
	}
	var meta map[string]any
	if json.Unmarshal([]byte(metadataJSON), &meta) != nil {
		return ""
	}
	for _, k := range []string{"agentId", "agent_id", "agentName"} {
		if v, ok := meta[k]; ok {
			if s := strings.TrimSpace(toString(v)); s != "" {
				return s
			}
		}
	}
	return ""
}

func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	default:
		return ""
	}
}
