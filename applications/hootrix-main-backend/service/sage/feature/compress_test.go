package feature_test

import (
	"testing"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

func TestAnalyzeCompression_bloatSpan(t *testing.T) {
	bundle := &collector.FeatureBundle{
		Spans: []collector.SpanRow{
			{SpanID: "s1", Name: "read", SemanticKind: "TOOL", Tokens: 80000},
			{SpanID: "s2", Name: "llm", SemanticKind: "LLM", Tokens: 20000},
		},
	}
	snap := feature.Snapshot{TotalTokens: 100000}
	diag := feature.AnalyzeCompression(bundle, snap)
	if !diag.NeedsContextTrim {
		t.Fatal("expected context trim signal")
	}
	if diag.TopBloat[0].Name != "read" {
		t.Fatalf("expected read as top bloat, got %s", diag.TopBloat[0].Name)
	}
	if diag.TopSpanSharePct < 35 {
		t.Fatalf("share pct: %v", diag.TopSpanSharePct)
	}
}

func TestAnalyzeCompression_noBloat(t *testing.T) {
	bundle := &collector.FeatureBundle{
		Spans: []collector.SpanRow{
			{SpanID: "s1", Name: "a", Tokens: 100},
			{SpanID: "s2", Name: "b", Tokens: 100},
			{SpanID: "s3", Name: "c", Tokens: 100},
			{SpanID: "s4", Name: "d", Tokens: 100},
		},
	}
	snap := feature.Snapshot{TotalTokens: 400}
	diag := feature.AnalyzeCompression(bundle, snap)
	if diag.NeedsContextTrim {
		t.Fatal("expected no trim for balanced spans")
	}
}
