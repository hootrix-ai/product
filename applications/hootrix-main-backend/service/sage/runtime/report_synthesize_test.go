package runtime

import (
	"testing"

	"hootrix-main-backend/service/sage/llm"
)

func TestLastDeepAnalysisToolContent(t *testing.T) {
	msgs := []llm.ChatMessage{
		{"role": "user", "content": "analyze"},
		{"role": "assistant", "tool_calls": []any{}},
		{"role": "tool", "tool_call_id": "1", "content": `{"findings":[],"job_status":"done","job_done":true}`},
	}
	if got := lastDeepAnalysisToolContent(msgs); got == "" {
		t.Fatal("expected deep analysis tool content")
	}
}

func TestDeepAnalysisResultMap_fromMessages(t *testing.T) {
	msgs := []llm.ChatMessage{
		{"role": "tool", "content": `{"findings":[{"title":"A"}],"job_done":true,"job_status":"done"}`},
	}
	m := deepAnalysisResultMap(toolOutcome{}, msgs)
	if m == nil || m["job_done"] != true {
		t.Fatalf("expected parsed map, got %v", m)
	}
}

func TestLoopState_deepAnalysisExecuted(t *testing.T) {
	s := newLoopState(nil, 0)
	if s.deepAnalysisExecuted() {
		t.Fatal("expected false initially")
	}
	s.recordToolCall("run_deep_analysis")
	if !s.deepAnalysisExecuted() {
		t.Fatal("expected true after record")
	}
}
