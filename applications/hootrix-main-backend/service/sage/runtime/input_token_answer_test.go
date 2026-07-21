package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

func TestEnrichChatScopeFromBundle_keepsThreadScope(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Traces = []collector.TraceRow{{
		TraceID:  "e376c5b8-3a47-40fc-8409-dbf8fb81d33b",
		ThreadID: "agent:x:subagent:e376c5b8-3a47-40fc-8409-dbf8fb81d33b",
	}}
	ctx := enrichChatScopeFromBundle(ChatContext{
		ThreadKey: "agent:xiaohongshu_ai:subagent:e376c5b8-3a47-40fc-8409-dbf8fb81d33b",
	}, bundle)
	if ctx.TraceID != "" {
		t.Fatalf("thread scope must not be promoted to trace_id, got %q", ctx.TraceID)
	}
	if ctx.ThreadKey == "" {
		t.Fatal("thread_key should be preserved")
	}
}

func TestEnrichChatScopeFromBundle_agentScopeSingleTrace(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Traces = []collector.TraceRow{{TraceID: "trace-only"}}
	ctx := enrichChatScopeFromBundle(ChatContext{}, bundle)
	if ctx.TraceID != "trace-only" {
		t.Fatalf("agent-only scope with one trace should pin trace_id, got %q", ctx.TraceID)
	}
}

func TestBuildInputTokenRankingAnswer_usesRealSpanFields(t *testing.T) {
	card := feature.TraceCard{
		ScopeType: "trace",
		ScopeRef:  "e376c5b8-3a47-40fc-8409-dbf8fb81d33b",
		Metrics:   map[string]any{"total_prompt_tokens": 10000},
		TopInputTokenSpans: []feature.CostSpan{{
			SpanID:           "span-abc-123",
			Name:             "gpt-4.1-mini",
			Kind:             "LLM",
			Tokens:           5200,
			PromptTokens:     4800,
			CompletionTokens: 400,
			Model:            "gpt-4.1-mini",
		}},
	}
	answer, ok := buildInputTokenRankingAnswer(card, ChatContext{Locale: "zh-CN"})
	if !ok {
		t.Fatal("expected answer")
	}
	if !strings.Contains(answer, "gpt-4.1-mini") {
		t.Fatalf("missing span name: %s", answer)
	}
	if !strings.Contains(answer, "span-abc-123") {
		t.Fatalf("missing span_id: %s", answer)
	}
	if strings.Contains(strings.Split(answer, "## 依据")[0], "deep_analysis") {
		t.Fatalf("conclusion should not mention sage step names: %s", answer)
	}
	if strings.Contains(answer, "e376c5b8-3a47-40fc-8409-dbf8fb81d33b") && strings.Contains(answer, "span_id: `e376") {
		t.Fatalf("should not label trace_id as span_id: %s", answer)
	}
}

func TestBuildTraceCard_singleTraceUsesTraceScope(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Scope.ThreadKey = "agent:x:subagent:trace-1"
	bundle.Traces = []collector.TraceRow{{TraceID: "trace-1", ThreadID: bundle.Scope.ThreadKey}}
	bundle.Spans = []collector.SpanRow{{
		SpanID: "s1", Name: "gpt-4.1-mini", SemanticKind: "LLM",
		Tokens: 100, PromptTokens: 80, CompletionTokens: 20,
	}}
	card := feature.BuildTraceCard(bundle, feature.Extract(bundle))
	if card.ScopeType != "thread" || card.ScopeRef != bundle.Scope.ThreadKey {
		t.Fatalf("thread scope with one trace stays thread: type=%q ref=%q", card.ScopeType, card.ScopeRef)
	}
}
