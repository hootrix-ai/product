package turn

import (
	"strings"
	"testing"
)

func TestResolveComplexity_dailyCostStructured(t *testing.T) {
	msg := "最近 7 天 token 花了多少？按天 breakdown 一下."
	c := Context{WorkspaceID: 6, Locale: "zh-CN"}
	intent := ResolveIntent(c, msg)
	if intent != "daily_cost" {
		t.Fatalf("intent = %q, want daily_cost", intent)
	}
	got := ResolveComplexity(c, msg, intent, ScopeSignals{}, routeInput())
	if got != ComplexityStructured {
		t.Fatalf("complexity = %q, want structured", got)
	}
}

func TestResolveComplexity_productConfigurationConversational(t *testing.T) {
	msg := "具体怎么在 daily_reddit_digest 和 xiaohongshu_ai 中配置 Summary Memory 或 max_history_turns 来裁剪输入上下文？"
	c := Context{WorkspaceID: 6, Locale: "zh-CN", FollowUp: true}
	in := routeInput()
	in.HistoryLen = 2
	got := ResolveComplexity(c, msg, ResolveIntent(c, msg), ScopeSignals{}, in)
	if got != ComplexityConversational {
		t.Fatalf("complexity = %q, want conversational", got)
	}
	plan := RefinePlan(c, msg, in, ScopeSignals{})
	if plan.Mode != ModeInline {
		t.Fatalf("mode = %q, want inline", plan.Mode)
	}
	if plan.NeedEvidence || plan.NeedPlanner {
		t.Fatalf("product configuration should not use evidence/planner: %+v", plan)
	}
}

func TestResolveComplexity_whyInvestigate(t *testing.T) {
	msg := "为什么最近 7 天 token 暴涨？"
	c := Context{WorkspaceID: 6}
	intent := ResolveIntent(c, msg)
	got := ResolveComplexity(c, msg, intent, ScopeSignals{}, routeInput())
	if got != ComplexityWorkspaceAudit {
		t.Fatalf("complexity = %q, want workspace_audit batch for token spike", got)
	}
}

func TestResolveComplexity_identityConversational(t *testing.T) {
	c := Context{TraceID: "t1", ThreadKey: "thread-1"}
	in := routeInput()
	in.HistoryLen = 5
	got := ResolveComplexity(c, "你是谁？", "chat", ScopeSignals{Present: true, Truncated: true, EstimatedTokens: 60_000}, in)
	if got != ComplexityConversational {
		t.Fatalf("identity question complexity = %q, want conversational", got)
	}
}

func TestRefinePlan_dailyCostStructured(t *testing.T) {
	msg := "最近 7 天 token 花了多少？按天 breakdown 一下."
	got := RefinePlan(Context{WorkspaceID: 6}, msg, routeInput(), ScopeSignals{})
	if got.Mode != ModeStructured {
		t.Fatalf("mode = %q, want structured", got.Mode)
	}
	if got.Complexity != ComplexityStructured {
		t.Fatalf("complexity = %q", got.Complexity)
	}
	if got.NeedPlanner || got.NeedEvidence || got.MaxRounds != 1 {
		t.Fatalf("structured plan should skip planner/evidence and use one format round: %+v", got)
	}
	if got.Execution.Tool != "get_daily_cost" {
		t.Fatalf("execution tool = %q", got.Execution.Tool)
	}
}

func TestRefinePlan_topTracesStructured(t *testing.T) {
	msg := "which traces cost the most tokens"
	got := RefinePlan(Context{Locale: "en"}, msg, routeInput(), ScopeSignals{})
	if got.Mode != ModeStructured {
		t.Fatalf("mode = %q, want structured", got.Mode)
	}
	if got.NeedPlanner || got.NeedEvidence {
		t.Fatal("structured should not use planner or evidence")
	}
	if got.MaxRounds != 1 {
		t.Fatalf("max rounds = %d, want 1", got.MaxRounds)
	}
}

func TestRefinePlan_explicitCostIntent(t *testing.T) {
	got := RefinePlan(Context{WorkspaceID: 6, Intent: "cost"}, "hello", routeInput(), ScopeSignals{})
	if got.Mode != ModeStructured {
		t.Fatalf("mode = %q, want structured", got.Mode)
	}
}

func TestExecutionSpecForIntent_days(t *testing.T) {
	spec, ok := ExecutionSpecForIntent(Context{}, "最近 14 天 token 花费", "daily_cost")
	if !ok || spec.Tool != "get_daily_cost" {
		t.Fatal("expected daily cost spec")
	}
	if spec.Args["days"] != 14 {
		t.Fatalf("days = %v, want 14", spec.Args["days"])
	}
}

func TestResolveComplexity_openClawInstallStepsScopedFollowUp(t *testing.T) {
	c := Context{
		Locale:    "zh-CN",
		ThreadKey: "agent:xiaohongshu_ai:feishu:group:oc_test",
	}
	in := routeInput()
	in.HistoryLen = 1
	msg := "openclaw 安装步骤？"
	got := ResolveComplexity(c, msg, "chat", ScopeSignals{Present: true, Truncated: false, EstimatedTokens: 5000}, in)
	if got != ComplexityConversational {
		t.Fatalf("product install guide on scoped follow-up = %q, want conversational", got)
	}
	plan := RefinePlan(c, msg, in, ScopeSignals{Present: true, Truncated: false, EstimatedTokens: 5000})
	if plan.Mode != ModeInline {
		t.Fatalf("plan mode = %q, want inline", plan.Mode)
	}
	if plan.NeedEvidence || plan.ResponseKind != ResponseDirect {
		t.Fatalf("product install guide should not use evidence builder: %+v", plan)
	}
}

func TestIsProductGuideQuestion(t *testing.T) {
	if !IsProductGuideQuestion("openclaw 安装步骤？") {
		t.Fatal("expected install steps question")
	}
	if !IsSkillCreationQuestion("如何创建自定义 Skill？") {
		t.Fatal("expected skill creation question")
	}
	if IsProductGuideQuestion("为什么 token 暴涨？") {
		t.Fatal("investigation question should not be product guide")
	}
}

func TestResolveComplexity_customSkillCreationScopedFollowUp(t *testing.T) {
	c := Context{
		Locale:    "zh-CN",
		ThreadKey: "agent:xiaohongshu_ai:feishu:group:oc_test",
		FollowUp:  true,
	}
	in := routeInput()
	in.HistoryLen = 3
	msg := "如果 Skill 市场没有匹配的功能，是否可以自己创建自定义 Skill？如何创建？"
	intent := ResolveIntent(c, msg)
	if intent != "create_skill" {
		t.Fatalf("skill creation question intent = %q, want create_skill", intent)
	}
	got := ResolveComplexity(c, msg, intent, ScopeSignals{Present: true, Truncated: false, EstimatedTokens: 5000}, in)
	if got != ComplexityConversational {
		t.Fatalf("skill creation on scoped follow-up = %q, want conversational", got)
	}
	plan := RefinePlan(c, msg, in, ScopeSignals{Present: true, Truncated: false, EstimatedTokens: 5000})
	if plan.Mode != ModeInline {
		t.Fatalf("plan mode = %q, want inline", plan.Mode)
	}
	if plan.NeedEvidence || plan.ResponseKind != ResponseDirect {
		t.Fatalf("skill creation should not use evidence builder: %+v", plan)
	}
}

func TestIsSkillCreationQuestion_notDiscovery(t *testing.T) {
	msg := "如果 Skill 市场没有匹配的功能，是否可以自己创建自定义 Skill？如何创建？"
	if !IsSkillCreationQuestion(msg) {
		t.Fatal("expected skill creation question")
	}
	if IsSkillDiscoveryPhrase(strings.ToLower(msg)) {
		t.Fatal("skill creation should not match discovery phrase")
	}
}
