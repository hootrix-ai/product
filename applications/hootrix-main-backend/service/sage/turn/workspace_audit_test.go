package turn

import "testing"

func TestLooksLikeWorkspaceOperationalStatus(t *testing.T) {
	c := Context{WorkspaceID: 6, Locale: "zh-CN"}
	msg := "最近运行情况怎么样？"
	if !LooksLikeWorkspaceOperationalStatus(c, msg) {
		t.Fatal("expected operational status query")
	}
	got := ResolveComplexity(c, msg, ResolveIntent(c, msg), ScopeSignals{}, routeInput())
	if got != ComplexityWorkspaceAudit {
		t.Fatalf("complexity = %q, want workspace_audit", got)
	}
	plan := RefinePlan(c, msg, routeInput(), ScopeSignals{})
	if plan.Complexity != ComplexityWorkspaceAudit {
		t.Fatalf("plan complexity = %q", plan.Complexity)
	}
	if !plan.NeedEvidence {
		t.Fatal("operational status should use evidence builder")
	}
}

func TestLooksLikeWorkspaceTraceAudit_matchesTraceAnalysis(t *testing.T) {
	msg := "帮我分析一下最近的 Trace，看看有什么问题，怎么优化。"
	c := Context{WorkspaceID: 6, Locale: "zh-CN"}
	if !looksLikeWorkspaceTraceAudit(c, msg) {
		t.Fatal("expected workspace trace audit")
	}
	got := ResolveComplexity(c, msg, ResolveIntent(c, msg), ScopeSignals{}, routeInput())
	if got != ComplexityWorkspaceAudit {
		t.Fatalf("complexity = %q, want workspace_audit", got)
	}
}

func TestLooksLikeWorkspaceTraceAudit_scopedUsesInvestigate(t *testing.T) {
	msg := "帮我分析一下最近的 Trace，看看有什么问题，怎么优化。"
	c := Context{WorkspaceID: 6, TraceID: "t1", ThreadKey: "thread-1"}
	if looksLikeWorkspaceTraceAudit(c, msg) {
		t.Fatal("scoped turn should not use workspace audit")
	}
	got := ResolveComplexity(c, msg, ResolveIntent(c, msg), ScopeSignals{Present: true}, routeInput())
	if got != ComplexityDeepAnalysis {
		t.Fatalf("scoped optimize complexity = %q, want deep_analysis", got)
	}
}

func TestRefinePlan_workspaceAuditBatch(t *testing.T) {
	msg := "帮我分析一下最近的 Trace，看看有什么问题，怎么优化。"
	got := RefinePlan(Context{WorkspaceID: 6, Locale: "zh-CN"}, msg, routeInput(), ScopeSignals{})
	if got.Complexity != ComplexityWorkspaceAudit {
		t.Fatalf("complexity = %q", got.Complexity)
	}
	if got.NeedPlanner {
		t.Fatal("workspace audit should skip planner")
	}
	if !got.NeedEvidence {
		t.Fatal("workspace audit should use evidence builder")
	}
	if len(got.ExecutionBatch) != 4 {
		t.Fatalf("batch len = %d, want 4", len(got.ExecutionBatch))
	}
	if got.ExecutionBatch[0].Tool != "get_top_traces" {
		t.Fatalf("first tool = %q", got.ExecutionBatch[0].Tool)
	}
}

func TestLooksLikeWorkspaceTraceAudit_notTokenSpikeWhy(t *testing.T) {
	msg := "为什么最近 7 天 token 暴涨？"
	c := Context{WorkspaceID: 6}
	if looksLikeWorkspaceTraceAudit(c, msg) {
		t.Fatal("token spike why should use token cost batch, not trace audit")
	}
	if !looksLikeTokenCostInvestigation(c, msg) {
		t.Fatal("expected token cost investigation")
	}
	got := ResolveComplexity(c, msg, ResolveIntent(c, msg), ScopeSignals{}, routeInput())
	if got != ComplexityWorkspaceAudit {
		t.Fatalf("complexity = %q, want workspace_audit batch for token spike", got)
	}
}
