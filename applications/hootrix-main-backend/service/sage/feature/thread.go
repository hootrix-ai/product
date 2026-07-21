package feature

import (
	"sort"
	"strings"

	"hootrix-main-backend/service/sage/collector"
)

type ThreadMetrics struct {
	TraceCount             int     `json:"trace_count"`
	ErrorTraceCount        int     `json:"error_trace_count"`
	AvgTokensPerTrace      int64   `json:"avg_tokens_per_trace"`
	MaxTraceTokens         int64   `json:"max_trace_tokens"`
	TokenGrowthRatio       float64 `json:"token_growth_ratio"`
	CrossTraceToolRepeats  int     `json:"cross_trace_tool_repeats"`
	TopCrossTraceTool      string  `json:"top_cross_trace_tool,omitempty"`
	TopCrossTraceToolCount int     `json:"top_cross_trace_tool_count,omitempty"`
}

// AnalysisScope classifies the feature bundle scope.
func AnalysisScope(bundle *collector.FeatureBundle) string {
	if bundle == nil {
		return "general"
	}
	if strings.TrimSpace(bundle.Scope.AgentID) != "" {
		return "agent"
	}
	if strings.TrimSpace(bundle.Scope.ThreadKey) != "" {
		return "thread"
	}
	if strings.TrimSpace(bundle.Scope.TraceID) != "" {
		return "trace"
	}
	if len(bundle.Traces) > 1 {
		return "thread"
	}
	return "trace"
}

// IsThreadScope returns true when analysis spans multiple traces in one conversation.
func IsThreadScope(bundle *collector.FeatureBundle) bool {
	sc := AnalysisScope(bundle)
	return sc == "thread" || sc == "agent"
}

// ExtractThreadMetrics derives conversation-level features from a multi-trace bundle.
func ExtractThreadMetrics(bundle *collector.FeatureBundle) ThreadMetrics {
	out := ThreadMetrics{}
	if bundle == nil || len(bundle.Traces) == 0 {
		return out
	}
	out.TraceCount = len(bundle.Traces)
	var total int64
	half := len(bundle.Traces) / 2
	var earlySum, lateSum int64
	toolByTrace := map[string]map[string]int{}

	traces := append([]collector.TraceRow(nil), bundle.Traces...)
	sort.Slice(traces, func(i, j int) bool {
		return traces[i].TotalTokens > traces[j].TotalTokens
	})
	if len(traces) > 0 {
		out.MaxTraceTokens = traces[0].TotalTokens
	}

	chrono := append([]collector.TraceRow(nil), bundle.Traces...)
	sort.Slice(chrono, func(i, j int) bool {
		return chrono[i].TraceID < chrono[j].TraceID
	})

	for i, tr := range chrono {
		total += tr.TotalTokens
		if tr.ErrorInfo != "" {
			out.ErrorTraceCount++
		}
		if half == 0 {
			earlySum += tr.TotalTokens
		} else if i < half {
			earlySum += tr.TotalTokens
		} else {
			lateSum += tr.TotalTokens
		}
	}

	for _, sp := range bundle.Spans {
		kind := strings.ToUpper(strings.TrimSpace(sp.SemanticKind))
		if kind == "" {
			kind = inferKind(sp.Name)
		}
		if kind != "TOOL" {
			continue
		}
		name := strings.TrimSpace(sp.Name)
		if name == "" || sp.TraceID == "" {
			continue
		}
		if toolByTrace[name] == nil {
			toolByTrace[name] = map[string]int{}
		}
		toolByTrace[name][sp.TraceID]++
	}

	for tool, perTrace := range toolByTrace {
		totalCalls := 0
		tracesHit := 0
		for _, c := range perTrace {
			totalCalls += c
			if c > 0 {
				tracesHit++
			}
		}
		if tracesHit >= 2 && totalCalls >= 6 {
			out.CrossTraceToolRepeats++
			if totalCalls > out.TopCrossTraceToolCount {
				out.TopCrossTraceTool = tool
				out.TopCrossTraceToolCount = totalCalls
			}
		}
	}

	if out.TraceCount > 0 {
		out.AvgTokensPerTrace = total / int64(out.TraceCount)
	}
	if earlySum > 0 && lateSum > 0 {
		out.TokenGrowthRatio = float64(lateSum) / float64(earlySum)
	}
	return out
}

// PickRepresentativeTraceID returns the highest-token trace in a bundle.
func PickRepresentativeTraceID(bundle *collector.FeatureBundle) string {
	if bundle == nil || len(bundle.Traces) == 0 {
		return ""
	}
	best := bundle.Traces[0]
	for _, tr := range bundle.Traces[1:] {
		if tr.TotalTokens > best.TotalTokens {
			best = tr
		}
	}
	return best.TraceID
}
