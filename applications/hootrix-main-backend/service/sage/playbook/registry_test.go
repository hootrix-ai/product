package playbook_test

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/playbook"
	"hootrix-main-backend/service/sage/rules"
)

func TestBuildFromPre_contextBloatRegistry(t *testing.T) {
	bundle := &collector.FeatureBundle{
		Traces: []collector.TraceRow{{
			TraceID:      "tr-1",
			MetadataJSON: `{"created_from":"openclaw","agentId":"main"}`,
		}},
		Spans: []collector.SpanRow{
			{SpanID: "s1", Name: "read", SemanticKind: "TOOL", Tokens: 80000},
			{SpanID: "s2", Name: "llm", SemanticKind: "LLM", Tokens: 20000},
		},
	}
	snap := feature.Snapshot{TotalTokens: 100000, ToolCallHist: map[string]int{"read": 1}}
	card := feature.BuildTraceCard(bundle, snap)
	pre := rules.PreRecommendation{
		RuleID: "RuleContextBloat", Type: "trim_context", Pillar: "cost",
		Title: "压缩 read 上下文", Rationale: "read span 膨胀",
		Confidence: 0.79, MetricsBefore: snap.MetricsMap(),
	}
	report := playbook.BuildFromPre(pre, snap, card, bundle, "zh-CN", catalog.Hints{})
	foundBloat := false
	for _, st := range report.Steps {
		if strings.Contains(st.Operation.CopyPayload, "read") {
			foundBloat = true
		}
	}
	if !foundBloat {
		t.Fatalf("expected registry bloat step in %+v", report.Steps)
	}
}
