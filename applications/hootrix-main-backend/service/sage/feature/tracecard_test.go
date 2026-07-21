package feature

import (
	"testing"

	"hootrix-main-backend/service/sage/collector"
)

func TestBuildTraceCard_topSpansAndFailures(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Scope.TraceID = "tr-1"
	bundle.Spans = []collector.SpanRow{
		{SpanID: "s1", Name: "llm/chat", SemanticKind: "LLM", Tokens: 5000, PromptTokens: 4000, CompletionTokens: 1000},
		{SpanID: "s2", Name: "tool/read", SemanticKind: "TOOL", Tokens: 100, InputSummary: "path=a"},
		{SpanID: "s3", Name: "tool/read", SemanticKind: "TOOL", Tokens: 100, InputSummary: "path=a"},
		{SpanID: "s4", Name: "tool/fail", SemanticKind: "TOOL", Tokens: 50, Error: "timeout"},
		{SpanID: "s5", Name: "llm/second", SemanticKind: "LLM", Tokens: 3000, PromptTokens: 2500, CompletionTokens: 500},
	}
	bundle.Traces = []collector.TraceRow{{TraceID: "tr-1", Model: "gpt-4o", TotalCost: 0.12}}
	snap := Extract(bundle)

	card := BuildTraceCard(bundle, snap)
	if card.ScopeType != "trace" || card.ScopeRef != "tr-1" {
		t.Fatalf("scope: %+v", card)
	}
	if len(card.TopCostSpans) == 0 || card.TopCostSpans[0].SpanID != "s1" {
		t.Fatalf("top spans: %+v", card.TopCostSpans)
	}
	if len(card.TopInputTokenSpans) != 2 || card.TopInputTokenSpans[0].SpanID != "s1" {
		t.Fatalf("top input spans: %+v", card.TopInputTokenSpans)
	}
	if card.TopInputTokenSpans[0].PromptTokens != 4000 {
		t.Fatalf("prompt tokens: %+v", card.TopInputTokenSpans[0])
	}
	if len(card.RedundantTools) == 0 {
		t.Fatalf("expected redundant tools")
	}
	if len(card.FailedSteps) != 1 || card.FailedSteps[0].Error != "timeout" {
		t.Fatalf("failed steps: %+v", card.FailedSteps)
	}
	if card.Model != "gpt-4o" {
		t.Fatalf("model: %q", card.Model)
	}
}
