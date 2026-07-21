package runtime

import (
	"strings"
	"testing"
)

func TestLoopState_dedupAndBudget(t *testing.T) {
	state := newLoopState(nil, 0)
	if state.isDuplicate("get_top_traces", `{}`) {
		t.Fatal("fresh state should not be duplicate")
	}
	state.markSeen("get_top_traces", `{}`)
	if !state.isDuplicate("get_top_traces", `{}`) {
		t.Fatal("expected duplicate")
	}
	if state.isDuplicate("get_top_traces", `{"limit":5}`) {
		t.Fatal("different args should not duplicate")
	}

	state.budget = maxCumulativeToolOutputChars
	if !state.budgetExhausted() {
		t.Fatal("budget should be exhausted")
	}
}

func TestShouldSkipToolLoop(t *testing.T) {
	if !shouldSkipToolLoop(ChatContext{Locale: "en"}, "hello") {
		t.Fatal("greeting without scope should skip tools")
	}
	if shouldSkipToolLoop(ChatContext{TraceID: "tr-1"}, "hello") {
		t.Fatal("scoped trace should not skip")
	}
	if shouldSkipToolLoop(ChatContext{Locale: "en", Intent: "cost"}, "hello") {
		t.Fatal("explicit cost intent should not skip")
	}
	if shouldSkipToolLoop(ChatContext{Locale: "en"}, "which traces cost the most tokens") {
		t.Fatal("top traces phrase should not skip")
	}
}

func TestFormatUserMessageWithOverview(t *testing.T) {
	out := formatUserMessageWithOverview("en", "why slow?", &scopeOverview{
		JSON:      `{"scope_ref":"t1"}`,
		Tier:      "SKELETON",
		Truncated: true,
	})
	if !strings.Contains(out, "BEGIN OVERVIEW") {
		t.Fatalf("missing overview block: %s", out)
	}
	if !strings.Contains(out, "why slow?") {
		t.Fatalf("missing user question: %s", out)
	}
	if !strings.Contains(out, "SKELETON") {
		t.Fatalf("missing tier hint: %s", out)
	}
}

func TestOverviewTruncated(t *testing.T) {
	if overviewTruncated("FULL") {
		t.Fatal("FULL is not truncated")
	}
	if !overviewTruncated("MEDIUM") {
		t.Fatal("MEDIUM is truncated")
	}
}

func TestDedupToolHint(t *testing.T) {
	h := dedupToolHint("en", "read_span")
	if !strings.Contains(h, "duplicate") {
		t.Fatalf("hint: %s", h)
	}
}
