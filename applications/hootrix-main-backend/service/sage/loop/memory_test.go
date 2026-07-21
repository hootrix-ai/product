package loop

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/llm"
)

func TestWorkingMemoryMerge(t *testing.T) {
	var m WorkingMemory
	m.MergeFindings(WorkingMemory{
		RootCause:       "gateway timeout",
		SuspectServices: []string{"gateway"},
		Checked:         []string{"trace"},
		Findings:        []string{"span X failed"},
	})
	m.MergeFindings(WorkingMemory{
		SuspectServices: []string{"gateway", "order"},
		Checked:         []string{"knowledge"},
		Findings:        []string{"span X failed", "retry exhausted"},
	})
	if m.RootCause != "gateway timeout" {
		t.Fatalf("root cause = %q", m.RootCause)
	}
	if len(m.SuspectServices) != 2 {
		t.Fatalf("services = %v", m.SuspectServices)
	}
	if len(m.Checked) != 2 {
		t.Fatalf("checked = %v", m.Checked)
	}
}

func TestBuildThinkMessagesUsesMemory(t *testing.T) {
	base := []llm.ChatMessage{
		{"role": "system", "content": "sys"},
		{"role": "user", "content": "why timeout?"},
	}
	mem := WorkingMemory{
		RootCause: "upstream slow",
		Checked:   []string{"trace"},
	}
	out := BuildThinkMessages(base, mem, "en")
	if len(out) != 3 {
		t.Fatalf("got %d messages", len(out))
	}
	content, _ := out[2]["content"].(string)
	if !strings.Contains(content, "working_memory") || !strings.Contains(content, "upstream slow") {
		t.Fatalf("memory block missing: %q", content)
	}
}
