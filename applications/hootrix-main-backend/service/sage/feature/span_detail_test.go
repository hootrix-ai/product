package feature

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/collector"
)

func TestExpandSpanForAgent_truncationHint(t *testing.T) {
	long := strings.Repeat("x", spanDetailMaxFieldLen+100)
	sp := &collector.SpanRow{
		SpanID:        "span-abc",
		TraceID:       "tr-1",
		Name:          "llm",
		InputSummary:  long,
		OutputSummary: "ok",
	}
	d := ExpandSpanForAgent(sp, "en")
	if !strings.Contains(d.InputSummary, TruncationMarkerPrefix) {
		t.Fatalf("expected truncation marker: ...%s", d.InputSummary[len(d.InputSummary)-80:])
	}
	if !strings.Contains(d.InputSummary, "read_span") {
		t.Fatal("expected read_span hint")
	}
	if !SpanDetailHasTruncation(d) {
		t.Fatal("SpanDetailHasTruncation should be true")
	}
}

func TestBuildTraceCard_drillDownHint(t *testing.T) {
	spans := make([]collector.SpanRow, 150)
	for i := range spans {
		spans[i] = collector.SpanRow{SpanID: "s", Name: "tool", Tokens: 1}
	}
	bundle := &collector.FeatureBundle{}
	bundle.Scope.TraceID = "t-big"
	bundle.Spans = spans
	card := BuildTraceCard(bundle, Snapshot{TotalTokens: 100})
	if card.CompressionTier != string(TierSkeleton) {
		t.Fatalf("tier: %q", card.CompressionTier)
	}
	if card.DrillDownHint == "" {
		t.Fatal("expected drill_down_hint on compressed card")
	}
}
