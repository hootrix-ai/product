package turn

import "testing"

func TestLooksLikeTokenCostInvestigation_matchesSpikeWhy(t *testing.T) {
	msg := "为什么 6 月 12–14 日的 token 用量突然大幅增加？"
	c := Context{WorkspaceID: 6, Locale: "zh-CN"}
	if !looksLikeTokenCostInvestigation(c, msg) {
		t.Fatal("expected token cost investigation")
	}
	got := ResolveComplexity(c, msg, ResolveIntent(c, msg), ScopeSignals{}, routeInput())
	if got != ComplexityWorkspaceAudit {
		t.Fatalf("complexity = %q, want workspace_audit batch path", got)
	}
}

func TestRefinePlan_tokenCostInvestigationBatch(t *testing.T) {
	msg := "为什么最近 7 天 token 暴涨？"
	got := RefinePlan(Context{WorkspaceID: 6}, msg, routeInput(), ScopeSignals{})
	if got.Complexity != ComplexityWorkspaceAudit {
		t.Fatalf("complexity = %q", got.Complexity)
	}
	if got.NeedPlanner {
		t.Fatal("token investigation should skip planner")
	}
	if len(got.ExecutionBatch) != 3 {
		t.Fatalf("batch len = %d, want 3", len(got.ExecutionBatch))
	}
	if got.ExecutionBatch[0].Tool != "get_daily_cost" {
		t.Fatalf("first tool = %q, want get_daily_cost", got.ExecutionBatch[0].Tool)
	}
	if got.ExecutionBatch[1].Tool != "get_behavior_delta" {
		t.Fatalf("second tool = %q", got.ExecutionBatch[1].Tool)
	}
	if got.ExecutionBatch[2].Tool != "get_top_traces" {
		t.Fatalf("third tool = %q", got.ExecutionBatch[2].Tool)
	}
}

func TestLooksLikeTokenCostInvestigation_scopedFalse(t *testing.T) {
	msg := "为什么 token 暴涨？"
	c := Context{WorkspaceID: 6, TraceID: "t1"}
	if looksLikeTokenCostInvestigation(c, msg) {
		t.Fatal("scoped token why should not use workspace batch")
	}
}
