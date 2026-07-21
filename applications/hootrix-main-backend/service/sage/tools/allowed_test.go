package tools

import (
	"strings"
	"testing"
)

func TestAllowedSet_contains(t *testing.T) {
	s := NewAllowedSet("get_top_traces", "read_span")
	if !s.Contains("get_top_traces") {
		t.Fatal("expected member")
	}
	if s.Contains("search_skills") {
		t.Fatal("unexpected member")
	}
}

func TestAllowedSet_emptyAllowsAll(t *testing.T) {
	var s AllowedSet
	if !s.Contains("anything") {
		t.Fatal("empty set should allow all")
	}
}

func TestNotAllowedJSON(t *testing.T) {
	msg := NotAllowedJSON("en", "search_skills", []string{"get_error_summary", "get_latency_stats"})
	if msg == "" || !strings.Contains(msg, "tool_not_allowed") {
		t.Fatalf("msg: %s", msg)
	}
}
