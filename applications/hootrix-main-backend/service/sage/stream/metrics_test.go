package stream

import (
	"testing"

	"hootrix-main-backend/service/sage/llm"
)

func TestMetaRecordUsage(t *testing.T) {
	meta := &Meta{Path: "agentic"}
	meta.RecordUsage(llm.UsageMeta{PromptTokens: 100, CompletionTokens: 50, ReasoningTokens: 10})
	meta.RecordUsage(llm.UsageMeta{PromptTokens: 20, CompletionTokens: 5})
	if meta.TurnMetrics == nil {
		t.Fatal("expected turn metrics")
	}
	if meta.TurnMetrics.TotalPromptTokens != 120 {
		t.Fatalf("prompt tokens: got %d", meta.TurnMetrics.TotalPromptTokens)
	}
	if meta.TurnMetrics.TotalCompletionTokens != 55 {
		t.Fatalf("completion tokens: got %d", meta.TurnMetrics.TotalCompletionTokens)
	}
}

func TestFinalizeTurnMetrics_aggregatesLatency(t *testing.T) {
	meta := &Meta{Path: "agentic", TurnMetrics: &TurnMetrics{}}
	meta.RecordUsage(llm.UsageMeta{PromptTokens: 500, CompletionTokens: 100})
	meta.FinalizeTurnMetrics([]LoopMetrics{
		{Round: 1, PromptTokens: 200, CompletionTokens: 40, ThinkLatencyMs: 800, ToolLatencyMs: 1200, ToolCount: 2, ReasoningLatencyMs: 300, PlanChanges: 1, Confidence: 0.7},
		{Round: 2, PromptTokens: 300, CompletionTokens: 60, ThinkLatencyMs: 600, ToolCount: 1, ReasoningLatencyMs: 150, Confidence: 0.8},
	}, 1, 100, 20, 2500, 900, 0.85)
	tm := meta.TurnMetrics
	if tm.TotalPromptTokens != 500 {
		t.Fatalf("total prompt should come from RecordUsage only, got %d", tm.TotalPromptTokens)
	}
	if tm.TotalToolCalls != 3 {
		t.Fatalf("tool calls: got %d", tm.TotalToolCalls)
	}
	if tm.TotalThinkLatencyMs != 1400 {
		t.Fatalf("think latency: got %d", tm.TotalThinkLatencyMs)
	}
	if tm.Rounds != 2 {
		t.Fatalf("rounds: got %d", tm.Rounds)
	}
	if tm.Confidence != 0.85 {
		t.Fatalf("confidence: got %f", tm.Confidence)
	}
}
