package followups

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/stream"
	"hootrix-main-backend/service/sage/tools"
	"hootrix-main-backend/service/sage/turn"
)

func TestFindMissingBranches_traceCheckedOnly(t *testing.T) {
	in := AgentStateInput{
		Locale:  "zh-CN",
		Context: turn.Context{TraceID: "t1"},
		UserMsg: "为什么超时？",
		Meta: &stream.Meta{
			AgentLoop: &stream.AgentLoop{
				ToolCalls: map[string]int{tools.NameReadSpan: 1},
				WorkingMemory: &stream.WorkingMemory{
					Checked: []string{"trace"},
				},
			},
		},
	}
	signals := collectCheckedSignals(in)
	missing := findMissingBranches(in, signals)
	got := branchSet(missing)
	for _, want := range []branchID{branchMetrics, branchDeployment} {
		if _, ok := got[want]; !ok {
			t.Fatalf("expected missing branch %q, got %v", want, missing)
		}
	}
	if _, ok := got[branchTrace]; ok {
		t.Fatal("trace should be satisfied")
	}
}

func TestBuildFromAgentState_missingMetricsAndDeployment(t *testing.T) {
	ups := BuildFromAgentState(AgentStateInput{
		Locale:  "zh-CN",
		Context: turn.Context{TraceID: "t1"},
		UserMsg: "数据库连接超时",
		Meta: &stream.Meta{
			AgentLoop: &stream.AgentLoop{
				ToolCalls: map[string]int{tools.NameReadSpan: 1},
				WorkingMemory: &stream.WorkingMemory{
					RootCause: "连接超时",
					Checked:   []string{"trace"},
				},
			},
		},
	})
	if len(ups) < 2 {
		t.Fatalf("expected at least 2 chips, got %d: %+v", len(ups), ups)
	}
	labels := joinLabels(ups)
	for _, want := range []string{"Metrics", "Deployment"} {
		if !strings.Contains(labels, want) {
			t.Fatalf("expected label containing %q in %q", want, labels)
		}
	}
	if ups[0].Source != "agent_state" {
		t.Fatalf("expected agent_state source, got %q", ups[0].Source)
	}
}

func TestBuildFromAgentState_pendingStrategyToolHint(t *testing.T) {
	ups := BuildFromAgentState(AgentStateInput{
		Locale:  "en",
		Context: turn.Context{TraceID: "t1"},
		UserMsg: "timeout errors",
		Meta: &stream.Meta{
			AgentLoop: &stream.AgentLoop{
				ToolCalls: map[string]int{tools.NameReadSpan: 1},
				Strategy: []stream.PlanStep{
					{ID: 1, Description: "Read span", Status: "done", ToolHint: tools.NameReadSpan},
					{ID: 2, Description: "Check errors", Status: "pending", ToolHint: tools.NameErrorSummary},
				},
			},
		},
	})
	found := false
	for _, u := range ups {
		if u.Source == "strategy" && strings.Contains(u.Label, "Metrics") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected strategy chip for pending tool, got %+v", ups)
	}
}

func TestBuildFromAgentState_skipsGenericEvidenceFallback(t *testing.T) {
	ups := BuildFromAgentState(AgentStateInput{
		Locale:  "zh-CN",
		Context: turn.Context{TraceID: "t1"},
		UserMsg: "分析",
		Meta: &stream.Meta{
			AgentLoop: &stream.AgentLoop{
				ToolCalls: map[string]int{tools.NameReadSpan: 1},
				Evidence: &stream.EvidenceSummary{
					Recommendations: []string{"还需要哪些数据来进一步确认根因？"},
				},
			},
		},
	})
	for _, u := range ups {
		if u.Source == "evidence" {
			t.Fatalf("generic evidence fallback should not become chip: %+v", u)
		}
	}
}

func TestBuildFromAgentState_evidenceAction(t *testing.T) {
	ups := BuildFromAgentState(AgentStateInput{
		Locale:  "zh-CN",
		Context: turn.Context{TraceID: "t1"},
		UserMsg: "连接池",
		Meta: &stream.Meta{
			AgentLoop: &stream.AgentLoop{
				ToolCalls: map[string]int{
					tools.NameReadSpan:               1,
					tools.NameErrorSummary:           1,
					tools.NameFindTracesByMetadata:   1,
					tools.NameBehaviorDelta:          1,
					tools.NameDeepAnalysis:           1,
					tools.NameTopTraces:              1,
				},
				Evidence: &stream.EvidenceSummary{
					Recommendations: []string{"扩大连接池"},
				},
			},
		},
	})
	found := false
	for _, u := range ups {
		if u.Source == "evidence" && strings.Contains(u.Message, "连接池") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected evidence action chip, got %+v", ups)
	}
}

func TestShouldRefine_skipsAgentStateChips(t *testing.T) {
	ups := []stream.FollowUp{{
		Source:  "agent_state",
		Label:   "查看 Metrics",
		Message: "当前 scope 的 P95 延迟和 top errors 是什么？",
	}}
	if ShouldRefine(turn.Context{TraceID: "t1"}, ups) {
		t.Fatal("agent_state chips should skip refine")
	}
}

func branchSet(ids []branchID) map[branchID]struct{} {
	out := make(map[branchID]struct{}, len(ids))
	for _, id := range ids {
		out[id] = struct{}{}
	}
	return out
}

func joinLabels(ups []stream.FollowUp) string {
	var b strings.Builder
	for _, u := range ups {
		b.WriteString(u.Label)
		b.WriteString("|")
	}
	return b.String()
}
