package runtime

import (
	"testing"

	"hootrix-main-backend/service/sage/llm"
)

func TestLoopMetricsCollector_endRound(t *testing.T) {
	s := newLoopState(nil, 0)
	s.metrics.beginRound(0)
	s.metrics.recordThinkUsage(llm.UsageMeta{PromptTokens: 100, CompletionTokens: 20}, 500)
	s.metrics.recordTool(1200)
	s.metrics.endRound(nil, 0.75)

	if len(s.metrics.rounds) != 1 {
		t.Fatalf("expected 1 round, got %d", len(s.metrics.rounds))
	}
	r := s.metrics.rounds[0]
	if r.Round != 1 || r.PromptTokens != 100 || r.ToolCount != 1 || r.ThinkLatencyMs != 500 {
		t.Fatalf("unexpected round metrics: %+v", r)
	}
	if r.Confidence != 0.75 {
		t.Fatalf("confidence: got %f", r.Confidence)
	}
}

func TestLoopMetricsCollector_replan(t *testing.T) {
	s := newLoopState(nil, 0)
	s.metrics.beginRound(0)
	s.metrics.recordReplan()
	s.metrics.endRound(nil, 0)
	if s.metrics.replanCount != 1 {
		t.Fatalf("replan count: got %d", s.metrics.replanCount)
	}
	if s.metrics.rounds[0].PlanChanges != 1 {
		t.Fatalf("plan changes: got %d", s.metrics.rounds[0].PlanChanges)
	}
}

func TestRoundConfidence(t *testing.T) {
	s := newLoopState(nil, 0)
	s.memory.RootCause = "timeout"
	s.memory.Findings = []string{"a", "b", "c"}
	conf := s.roundConfidence()
	if conf < 0.6 {
		t.Fatalf("expected higher confidence, got %f", conf)
	}
}
