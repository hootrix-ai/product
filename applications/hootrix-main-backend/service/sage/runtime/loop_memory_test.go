package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/llm"
	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/tools"
)

func TestExtractFindings_errorSummary(t *testing.T) {
	mem := extractFindings(tools.NameErrorSummary, `{"top_errors":[{"message":"gateway timeout connecting to order"}],"failed_traces":2}`, "en", "trace_detail")
	if mem.RootCause == "" {
		t.Fatal("expected root cause")
	}
	if !contains(mem.Checked, "trace") {
		t.Fatalf("checked = %v", mem.Checked)
	}
	if !contains(mem.SuspectServices, "gateway") {
		t.Fatalf("services = %v", mem.SuspectServices)
	}
}

func TestExtractFindings_threadScopeCheckedLabel(t *testing.T) {
	mem := extractFindings(tools.NameReadSpan, `{"name":"gpt-4"}`, "zh-CN", "thread_detail")
	if !contains(mem.Checked, "会话") {
		t.Fatalf("checked = %v", mem.Checked)
	}
}

func TestLoopStateThinkMessagesStable(t *testing.T) {
	state := newLoopState(nil, 0)
	state.absorbObservation(tools.NameErrorSummary, `{"top_errors":[{"message":"timeout"}]}`, "en", "trace_detail")
	base := []llm.ChatMessage{
		{"role": "system", "content": "sys"},
		{"role": "user", "content": "why timeout?"},
	}
	out := state.thinkMessages(base, "en")
	if len(out) != 3 {
		t.Fatalf("got %d msgs", len(out))
	}
	content, _ := out[2]["content"].(string)
	if content == "" || !strings.Contains(content, "working_memory") {
		t.Fatalf("missing memory block: %q", content)
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func TestWorkingMemoryMergeDedup(t *testing.T) {
	var m sageloop.WorkingMemory
	m.MergeFindings(sageloop.WorkingMemory{Checked: []string{"trace", "trace"}})
	if len(m.Checked) != 1 {
		t.Fatalf("checked = %v", m.Checked)
	}
}
