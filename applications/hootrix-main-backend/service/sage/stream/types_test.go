package stream

import (
	"encoding/json"
	"testing"
)

func TestAgentLoop_rejectedCallsJSON(t *testing.T) {
	al := AgentLoop{
		RejectedCalls:       2,
		RejectedCallsByName: map[string]int{"search_skills": 2},
		ToolCandidates:      []string{"get_error_summary", "get_latency_stats"},
	}
	b, err := json.Marshal(al)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"rejected_calls":2`, `"search_skills":2`, `"tool_candidates"`} {
		if !containsSubstring(s, want) {
			t.Fatalf("missing %q in %s", want, s)
		}
	}
}

func TestTurnMetrics_rejectedToolCallsJSON(t *testing.T) {
	tm := TurnMetrics{RejectedToolCalls: 3, TotalToolCalls: 5}
	b, err := json.Marshal(tm)
	if err != nil {
		t.Fatal(err)
	}
	if !containsSubstring(string(b), `"rejected_tool_calls":3`) {
		t.Fatalf("json: %s", b)
	}
}

func containsSubstring(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexSubstring(s, sub) >= 0)
}

func indexSubstring(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
