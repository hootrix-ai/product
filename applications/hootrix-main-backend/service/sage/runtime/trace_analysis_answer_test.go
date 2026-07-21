package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/feature"
)

func TestBuildTraceAnalysisAnswer(t *testing.T) {
	const tid = "019ec038-5180-704f-9028-5954bb4ea18f"
	card := feature.TraceCard{
		ScopeType:     "trace",
		ScopeRef:      tid,
		Model:         "minimax-m2.5:cloud",
		TotalTokens:   129683,
		DurationMs:    58219,
		LLMCallCount:  1,
		ToolCallCount: 7,
		TopCostSpans: []feature.CostSpan{
			{SpanID: "s1", Name: "minimax-m2.5:cloud", Tokens: 129683, Duration: 58214},
		},
	}
	answer, ok := buildTraceAnalysisAnswer(card, ChatContext{Locale: "zh-CN"})
	if !ok {
		t.Fatal("expected answer")
	}
	if strings.Contains(answer, "trace_card") {
		t.Fatalf("answer must not expose internal trace_card reference:\n%s", answer)
	}
	for _, want := range []string{"1", "7", "129,683", tid, "minimax-m2.5:cloud", "## 分析"} {
		if !strings.Contains(answer, want) {
			t.Fatalf("answer missing %q:\n%s", want, answer)
		}
	}
}

func TestShouldUseTraceOverviewAnswer(t *testing.T) {
	const tid = "019ec038-5180-704f-9028-5954bb4ea18f"
	msg := "分析 Trace ID = " + tid
	if !shouldUseTraceOverviewAnswer(msg, "chat") {
		t.Fatal("expected trace overview fast path")
	}
	if shouldUseTraceOverviewAnswer(msg, "input_tokens") {
		t.Fatal("input_tokens should not use overview answer")
	}
}
