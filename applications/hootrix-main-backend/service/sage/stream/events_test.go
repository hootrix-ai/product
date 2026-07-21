package stream

import (
	"strings"
	"testing"
)

func TestMetaTimelineCoTStreamBeforeGenerateReply(t *testing.T) {
	meta := &Meta{}

	meta.UpsertCoT("cot-stream", "思考过程", "wrap-up reasoning", "markdown")
	meta.UpsertStep("generate_reply", "generate_reply", "running", "llm")
	meta.UpsertStep("generate_reply", "generate_reply", "done", "llm")

	want := []TimelineEntry{
		{Kind: "cot", ID: "cot-stream"},
		{Kind: "step", ID: "generate_reply"},
	}
	if len(meta.Timeline) != len(want) {
		t.Fatalf("timeline len = %d, want %d: %+v", len(meta.Timeline), len(want), meta.Timeline)
	}
	for i := range want {
		if meta.Timeline[i] != want[i] {
			t.Fatalf("timeline[%d] = %+v, want %+v", i, meta.Timeline[i], want[i])
		}
	}
}

func TestUpsertStep_setsPhase(t *testing.T) {
	meta := &Meta{}
	meta.UpsertStep("fetch_daily_cost", "daily cost", "running", "tool")
	step := meta.FindStep("fetch_daily_cost")
	if step == nil || step.Phase != "ToolCall" {
		t.Fatalf("phase = %q, want ToolCall", step.Phase)
	}
	meta.UpsertStep("plan", "plan", "running", "agent")
	step = meta.FindStep("plan")
	if step == nil || step.Phase != "PLANNER" {
		t.Fatalf("plan phase = %q, want PLANNER", step.Phase)
	}
	meta.UpsertStep("generate_reply", "generate_reply", "running", "llm")
	step = meta.FindStep("generate_reply")
	if step == nil || step.Phase != "SYNTHESIZER" {
		t.Fatalf("generate_reply phase = %q, want SYNTHESIZER", step.Phase)
	}
}

func TestEmitToolResult_persistsReasoning(t *testing.T) {
	meta := &Meta{}
	l1 := map[string]any{
		"tokens_by_day": []map[string]any{{"day": "2026-06-20", "tokens": 44685}},
		"total_tokens":  int64(44685),
	}
	if err := EmitToolResult(nil, meta, "fetch_daily_cost", "daily_cost", "chart", l1); err != nil {
		t.Fatal(err)
	}
	if len(meta.Reasoning) != 1 {
		t.Fatalf("reasoning len = %d, want 1", len(meta.Reasoning))
	}
	block := meta.Reasoning[0]
	if block.ID != "fetch_daily_cost" || block.Tool != "daily_cost" || block.Render != "chart" {
		t.Fatalf("block = %+v", block)
	}
	if !strings.Contains(block.Content, "44685") {
		t.Fatalf("content = %q", block.Content)
	}
	raw := meta.JSON()
	if !strings.Contains(raw, `"render":"chart"`) {
		t.Fatalf("json missing render: %s", raw)
	}
}
func TestMetaTimelineInterleavesCoTAndTools(t *testing.T) {
	meta := &Meta{}

	meta.UpsertStep("plan", "plan", "running", "agent")
	meta.UpsertCoT("cot-round-1", "Thinking · round 1", "call get_daily_cost", "markdown")
	meta.UpsertStep("fetch_daily_cost", "daily_cost", "running", "tool")
	meta.UpsertStep("fetch_daily_cost", "daily_cost", "done", "tool")
	meta.UpsertCoT("cot-round-2", "Thinking · round 2", "analyze results", "markdown")
	meta.UpsertStep("generate_reply", "generate_reply", "running", "llm")
	meta.UpsertStep("generate_reply", "generate_reply", "done", "llm")
	meta.UpsertStep("plan", "plan", "done", "agent")

	want := []TimelineEntry{
		{Kind: "step", ID: "plan"},
		{Kind: "cot", ID: "cot-round-1"},
		{Kind: "step", ID: "fetch_daily_cost"},
		{Kind: "cot", ID: "cot-round-2"},
		{Kind: "step", ID: "generate_reply"},
	}
	if len(meta.Timeline) != len(want) {
		t.Fatalf("timeline len = %d, want %d: %+v", len(meta.Timeline), len(want), meta.Timeline)
	}
	for i := range want {
		if meta.Timeline[i] != want[i] {
			t.Fatalf("timeline[%d] = %+v, want %+v", i, meta.Timeline[i], want[i])
		}
	}
}
