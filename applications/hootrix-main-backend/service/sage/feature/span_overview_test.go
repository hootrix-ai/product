package feature

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/collector"
)

func TestPickSpanTreeIOCharLimit_respectsBudget(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Scope.TraceID = "tr-1"
	bundle.Spans = []collector.SpanRow{
		{SpanID: "s1", TraceID: "tr-1", Name: "llm", InputSummary: strings.Repeat("x", 2000)},
	}
	card := TraceCard{ScopeType: "trace", ScopeRef: "tr-1", CompressionTier: string(TierFull)}

	sized := BuildBudgetAwareOverview(bundle, card, 50, "en")
	if sized.Limit != OverviewIOFloorCharLimit {
		t.Fatalf("expected floor limit, got %d", sized.Limit)
	}
	if !sized.HasTruncations {
		t.Fatal("expected truncations at floor limit")
	}
	if !strings.Contains(sized.Overview.SpanTree.Spans[0].Input, "[TRUNCATED") {
		t.Fatalf("missing truncation hint: %q", sized.Overview.SpanTree.Spans[0].Input)
	}
}

func TestBuildBudgetAwareOverview_largeBudget(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Scope.TraceID = "tr-1"
	bundle.Spans = []collector.SpanRow{
		{SpanID: "s1", TraceID: "tr-1", Name: "tool", InputSummary: "short input"},
	}
	card := TraceCard{ScopeType: "trace", ScopeRef: "tr-1", CompressionTier: string(TierFull)}

	sized := BuildBudgetAwareOverview(bundle, card, 100_000, "en")
	if sized.Overview.SpanTree.Spans[0].Input != "short input" {
		t.Fatalf("unexpected input: %q", sized.Overview.SpanTree.Spans[0].Input)
	}
}

func TestComputeOverviewBudgetTokens(t *testing.T) {
	if got := ComputeOverviewBudgetTokens(128_000); got <= OverviewIOFloorCharLimit {
		t.Fatalf("budget too small: %d", got)
	}
}

func TestEstimateTokens(t *testing.T) {
	if EstimateTokens("abcd") != 1 {
		t.Fatalf("expected 1 token for 4 chars")
	}
}
