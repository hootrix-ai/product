package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/feature"
)

func TestBuildSpanAnalysisAnswer(t *testing.T) {
	detail := &feature.SpanDetail{
		SpanID:           "019ec038-5181-7119-97c1-3d48dcc0a3ed",
		TraceID:          "019ec038-5180-704f-9028-5954bb4ea18f",
		Name:             "minimax-m2.5:cloud",
		SemanticKind:     "LLM",
		Tokens:           129683,
		PromptTokens:     128029,
		CompletionTokens: 1654,
		DurationMs:       58214,
		Model:            "minimax-m2.5:cloud",
	}
	answer, ok := buildSpanAnalysisAnswer(detail, ChatContext{Locale: "zh-CN"})
	if !ok {
		t.Fatal("expected span answer")
	}
	for _, want := range []string{"019ec038-5181", "019ec038-5180", "LLM", "## 分析"} {
		if !strings.Contains(answer, want) {
			t.Fatalf("answer missing %q:\n%s", want, answer)
		}
	}
	if strings.Contains(answer, "trace_card") {
		t.Fatalf("answer must not expose internal references:\n%s", answer)
	}
}
