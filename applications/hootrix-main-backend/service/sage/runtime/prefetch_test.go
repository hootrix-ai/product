package runtime

import (
	"context"
	"testing"
	"time"

	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/turn"
)

func TestMergeKnowledgeBlocks(t *testing.T) {
	got := mergeKnowledgeBlocks("", "  a  ", "", "b")
	if got != "a\n\nb" {
		t.Fatalf("mergeKnowledgeBlocks() = %q", got)
	}
}

func TestPrefetchAutonomousRespectsBudget(t *testing.T) {
	a := &Agent{}
	start := time.Now()
	out := a.prefetchAutonomous(context.Background(), ChatContext{}, "hello", nil, nil, prefetchOptions{})
	elapsed := time.Since(start)
	if out.overview != nil || out.knowledgeBlock != "" || out.traceSkillBlock != "" {
		t.Fatalf("unexpected prefetch output for empty chat: %+v", out)
	}
	if elapsed > 50*time.Millisecond {
		t.Fatalf("empty prefetch should return immediately, took %v", elapsed)
	}
}

func TestPrefetchProgressiveSkipsSkillsForTimeout(t *testing.T) {
	ov := &scopeOverview{
		Truncated: false,
		Card: feature.TraceCard{
			FailedSteps: []feature.FailedStep{{Name: "tool", Error: "timeout"}},
		},
	}
	need := turn.JudgeContextNeed(
		ChatContext{TraceID: "t1", Locale: "zh-CN"},
		"为什么 timeout？",
		buildContextObservation(ChatContext{TraceID: "t1"}, "为什么 timeout？", ov),
	)
	if need.Skills {
		t.Fatal("progressive context should skip skill prefetch for timeout query")
	}
}

func TestExtractJSONObject(t *testing.T) {
	got := extractJSONObject("```json\n{\"need_knowledge\":false,\"need_skills\":true}\n```")
	if got != `{"need_knowledge":false,"need_skills":true}` {
		t.Fatalf("extractJSONObject() = %q", got)
	}
}
