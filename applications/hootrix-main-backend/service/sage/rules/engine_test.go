package rules

import (
	"testing"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

func TestEvaluate_highTokenAndRepeatedTools(t *testing.T) {
	snap := feature.Snapshot{
		TotalTokens:   179857,
		ToolCallCount: 7,
		ToolCallHist:  map[string]int{"read": 7},
		TokensByModel: map[string]int64{"minimax-m2.5:cloud": 179857},
	}
	bundle := &collector.FeatureBundle{
		Traces: []collector.TraceRow{{TraceID: "tr-1"}},
		Spans: []collector.SpanRow{
			{SpanID: "s1", Name: "read", SemanticKind: "TOOL", Tokens: 100},
			{SpanID: "s2", Name: "minimax-m2.5:cloud", SemanticKind: "LLM", Tokens: 179000},
		},
	}
	out := NewEngine().Evaluate(snap, bundle, catalog.Hints{})
	if len(out) == 0 {
		t.Fatal("expected fallback recommendations")
	}
	seen := map[string]bool{}
	for _, rec := range out {
		seen[rec.RuleID] = true
	}
	if !seen["RuleHighTokenUsage"] {
		t.Fatalf("missing high token rule: %+v", out)
	}
	if !seen["RuleRepeatedToolCalls"] {
		t.Fatalf("missing repeated tool rule: %+v", out)
	}
}
