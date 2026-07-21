package runtime

import (
	"testing"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/rules"
)

func TestBuildErrorSummary_countsAndTopMessages(t *testing.T) {
	bundle := &collector.FeatureBundle{
		AuditSummary: struct {
			ErrorEvents  int      `json:"error_events"`
			LoopAlerts   int      `json:"loop_alerts"`
			TopRiskFlags []string `json:"top_risk_flags"`
		}{ErrorEvents: 2, LoopAlerts: 1, TopRiskFlags: []string{"elevated_error_rate"}},
		Traces: []collector.TraceRow{
			{TraceID: "t1", ErrorInfo: "timeout"},
		},
		Spans: []collector.SpanRow{
			{SpanID: "s1", TraceID: "t1", Name: "tool_x", Error: "connection refused"},
			{SpanID: "s2", TraceID: "t1", Name: "tool_y", Error: "connection refused"},
		},
	}
	out := buildErrorSummary(bundle, 7)
	if out["failed_trace_count"] != 1 {
		t.Fatalf("failed_trace_count=%v", out["failed_trace_count"])
	}
	if out["failed_span_count"] != 2 {
		t.Fatalf("failed_span_count=%v", out["failed_span_count"])
	}
	top, ok := out["top_error_messages"].([]map[string]any)
	if !ok || len(top) == 0 || top[0]["count"] != 2 {
		t.Fatalf("top_error_messages=%v", out["top_error_messages"])
	}
}

func TestBuildErrorSummary_traceStatsForScopedTrace(t *testing.T) {
	bundle := &collector.FeatureBundle{
		Spans: []collector.SpanRow{
			{SpanID: "s1", SemanticKind: "LLM", Tokens: 100},
			{SpanID: "s2", SemanticKind: "TOOL"},
			{SpanID: "s3", SemanticKind: "TOOL"},
		},
	}
	bundle.Scope.TraceID = "019ec038-5180-704f-9028-5954bb4ea18f"
	out := buildErrorSummary(bundle, 7)
	stats, ok := out["trace_stats"].(map[string]any)
	if !ok {
		t.Fatalf("trace_stats=%v", out["trace_stats"])
	}
	if stats["span_count"] != 3 || stats["llm_calls"] != 1 || stats["tool_calls"] != 2 {
		t.Fatalf("trace_stats=%v", stats)
	}
	if out["failed_traces"] != 0 {
		t.Fatalf("failed_traces alias=%v", out["failed_traces"])
	}
}

func TestBuildLatencyStats_percentilesAndSlowest(t *testing.T) {
	bundle := &collector.FeatureBundle{
		Spans: []collector.SpanRow{
			{SpanID: "s1", TraceID: "t1", Name: "fast", DurationMs: 10, SemanticKind: "LLM"},
			{SpanID: "s2", TraceID: "t1", Name: "slow", DurationMs: 100, SemanticKind: "LLM"},
			{SpanID: "s3", TraceID: "t1", Name: "grep", DurationMs: 200, SemanticKind: "TOOL"},
			{SpanID: "s4", TraceID: "t1", Name: "grep", DurationMs: 50, SemanticKind: "TOOL"},
		},
	}
	out := buildLatencyStats(bundle, 7, 5)
	if out["p50_ms"].(int64) != 50 {
		t.Fatalf("p50_ms=%v", out["p50_ms"])
	}
	tools, ok := out["slowest_tools"].([]map[string]any)
	if !ok || len(tools) == 0 || tools[0]["name"] != "grep" {
		t.Fatalf("slowest_tools=%v", out["slowest_tools"])
	}
	spans, ok := out["slowest_spans"].([]map[string]any)
	if !ok || len(spans) == 0 || spans[0]["name"] != "grep" {
		t.Fatalf("slowest_spans=%v", out["slowest_spans"])
	}
}

func TestPercentile(t *testing.T) {
	sorted := []int64{10, 20, 30, 40, 100}
	if got := percentile(sorted, 0.5); got != 30 {
		t.Fatalf("p50=%d", got)
	}
	if got := percentile(sorted, 0.95); got != 40 {
		t.Fatalf("p95=%d", got)
	}
}

func TestBuildDeepAnalysisFollowUps_navigateAndCopy(t *testing.T) {
	validated := `{
		"recommendations": [{
			"title": "Trim context",
			"actions": [
				{"action_id":"nav1","kind":"navigate","label_zh":"查看证据","label_en":"View evidence","payload":{"route":"/traces","trace_id":"abc"}},
				{"action_id":"copy1","kind":"copy_text","label_zh":"复制补丁","label_en":"Copy patch","payload":{"content":"patch text"}}
			]
		}]
	}`
	ups := buildDeepAnalysisFollowUps(ChatContext{Locale: "zh-CN"}, validated)
	if len(ups) != 2 {
		t.Fatalf("ups: %+v", ups)
	}
	if ups[0].Kind != "navigate" || ups[0].Href != "/traces?trace_id=abc" {
		t.Fatalf("nav chip: %+v", ups[0])
	}
	if ups[1].Kind != "copy" || ups[1].CopyContent != "patch text" {
		t.Fatalf("copy chip: %+v", ups[1])
	}
}

func TestAnalysisRecommendationActions_empty(t *testing.T) {
	if got := analysisRecommendationActions(""); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	acts := analysisRecommendationActions(`{"recommendations":[{"actions":[{"kind":"navigate","label_en":"Go"}]}]}`)
	if len(acts) != 1 || acts[0].Kind != "navigate" {
		t.Fatalf("acts=%v", acts)
	}
	_ = rules.Action{}
}
