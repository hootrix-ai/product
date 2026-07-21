package turn

import "testing"

func routeInput() RouteInput {
	return RouteInput{LLMEnabled: true, HistoryLen: 0, AgenticThresholdTokens: 50_000}
}

func TestPlanFastChat(t *testing.T) {
	c := Context{Locale: "en"}
	got := Plan(c, "hello", routeInput())
	if got.Mode != ModeFastChat {
		t.Fatalf("Plan() mode = %q, want fast_chat", got.Mode)
	}
	if got.NeedPrefetch {
		t.Fatal("fast_chat should not prefetch")
	}
	if got.ResponseKind != ResponseDirect || got.NeedEvidence {
		t.Fatal("fast_chat should be direct without evidence builder")
	}
}

func TestPlanFastChatWhoAreYou(t *testing.T) {
	got := Plan(Context{Locale: "zh-CN"}, "你是谁？", routeInput())
	if got.ResponseKind != ResponseDirect || got.NeedEvidence {
		t.Fatal("who-are-you should plan direct response")
	}
}

func TestPlanReport(t *testing.T) {
	c := Context{TraceID: "t1", Intent: "deep_analysis"}
	got := Plan(c, "analyze", routeInput())
	if got.Mode != ModeReport {
		t.Fatalf("Plan() mode = %q, want report", got.Mode)
	}
	if !got.NeedPrefetch || !got.NeedReport {
		t.Fatal("report should prefetch and build report")
	}
	if got.ResponseKind != ResponseReport || !got.NeedReport {
		t.Fatal("report plan should set report response kind")
	}
	if got.MaxRounds != MaxReportRounds || got.ToolBudget <= 0 {
		t.Fatalf("report plan should set loop budgets, got rounds=%d budget=%d", got.MaxRounds, got.ToolBudget)
	}
}

func TestRefinePlanReportStaysReport(t *testing.T) {
	c := Context{TraceID: "t1", Intent: "deep_analysis"}
	signals := ScopeSignals{Present: true, Truncated: false, EstimatedTokens: 1000}
	got := RefinePlan(c, "/analyze", routeInput(), signals)
	if got.Mode != ModeReport {
		t.Fatalf("RefinePlan() mode = %q, want report", got.Mode)
	}
}

func TestRefinePlanInline(t *testing.T) {
	c := Context{TraceID: "t1"}
	signals := ScopeSignals{Present: true, Truncated: false, EstimatedTokens: 1000}
	got := RefinePlan(c, "what failed?", routeInput(), signals)
	if got.Mode != ModeInline {
		t.Fatalf("RefinePlan() mode = %q, want inline", got.Mode)
	}
	if got.MaxRounds != 0 || got.NeedEvidence || got.NeedReport {
		t.Fatal("inline should skip agent loop and evidence/report builders")
	}
	if got.ResponseKind != ResponseDirect {
		t.Fatal("inline should use direct response kind")
	}
}

func TestRefinePlanAgentic(t *testing.T) {
	c := Context{TraceID: "t1"}
	signals := ScopeSignals{Present: true, Truncated: true, EstimatedTokens: 1000}
	got := RefinePlan(c, "what failed?", routeInput(), signals)
	if got.Mode != ModeAgentic {
		t.Fatalf("RefinePlan() mode = %q, want agentic", got.Mode)
	}
	if got.MaxRounds <= 0 || got.ToolBudget <= 0 {
		t.Fatal("agentic plan should set loop budgets")
	}
}

func TestPlanScopedNotFastChat(t *testing.T) {
	c := Context{TraceID: "t1"}
	got := Plan(c, "why did this trace fail?", RouteInput{LLMEnabled: true})
	if got.Mode == ModeFastChat {
		t.Fatal("scoped analytical chat must not use fast_chat")
	}
}

func TestPlanScopedWhoAreYouFastChat(t *testing.T) {
	c := Context{TraceID: "t1", ThreadKey: "thread-1", Locale: "zh-CN"}
	in := RouteInput{LLMEnabled: true, HistoryLen: 3}
	got := Plan(c, "你是谁？", in)
	if got.Mode != ModeFastChat {
		t.Fatalf("scoped identity question should use fast_chat, got %q", got.Mode)
	}
	if got.NeedPrefetch || got.NeedPlanner {
		t.Fatal("identity question should skip prefetch and planner")
	}
	refined := RefinePlan(c, "你是谁？", in, ScopeSignals{Present: true, Truncated: true, EstimatedTokens: 80_000})
	if refined.Mode != ModeFastChat {
		t.Fatalf("refined scoped identity question should stay fast_chat, got %q", refined.Mode)
	}
}

func TestRefinePlanNoLLMInline(t *testing.T) {
	c := Context{}
	got := RefinePlan(c, "top traces by cost", RouteInput{LLMEnabled: false}, ScopeSignals{})
	if got.Mode != ModeInline {
		t.Fatalf("RefinePlan() mode = %q, want inline when LLM disabled", got.Mode)
	}
}

func TestRefinePlanCostAware(t *testing.T) {
	in := RouteInput{LLMEnabled: true, AgenticThresholdTokens: 50_000}
	ctx := Context{TraceID: "tr-1", Locale: "en"}

	small := ScopeSignals{Present: true, Truncated: false, EstimatedTokens: 1000}
	if got := RefinePlan(ctx, "why is this slow?", in, small); got.Mode != ModeAgentic {
		t.Fatalf("why-questions should use investigate/agentic, got %q", got.Mode)
	}
	if got := RefinePlan(ctx, "what failed?", in, small); got.Mode != ModeInline {
		t.Fatalf("small untruncated scoped trace = %q, want inline", got.Mode)
	}

	trunc := ScopeSignals{Present: true, Truncated: true, EstimatedTokens: 1000}
	if got := RefinePlan(ctx, "why slow?", in, trunc); got.Mode != ModeAgentic {
		t.Fatal("truncated overview should use agentic")
	}

	large := ScopeSignals{Present: true, Truncated: false, EstimatedTokens: 60_000}
	if got := RefinePlan(ctx, "why slow?", in, large); got.Mode != ModeAgentic {
		t.Fatal("large trace should use agentic")
	}

	if got := RefinePlan(Context{Locale: "en"}, "which traces cost the most tokens", in, ScopeSignals{}); got.Mode != ModeStructured {
		t.Fatalf("unscoped top-traces query should use structured, got %q", got.Mode)
	}

	urlPlan := RefinePlan(Context{Locale: "zh-CN"}, "https://docs.openclaw.ai/concepts/models 查看官方文档，看看是怎么配置的？", in, ScopeSignals{})
	if urlPlan.Mode != ModeAgentic {
		t.Fatal("URL/docs question should use agentic for fetch_url")
	}
	if !urlPlan.AllowWeb {
		t.Fatal("URL question should allow web tools")
	}

	if got := RefinePlan(ctx, "/span s1", in, small); got.Mode != ModeStructured {
		t.Fatalf("read_span with ref should use structured, got %q", got.Mode)
	}

	chipMsg := "请继续：Top 4 的 input token 占比均 >99%，输出仅 1–4k，说明模型主要在「读」而非「写」；可考虑在 prompt 中限制上下文窗口或做历史消息裁剪。"
	if got := RefinePlan(Context{ThreadKey: "thread-1", Locale: "zh-CN"}, chipMsg, RouteInput{LLMEnabled: true, HistoryLen: 2, AgenticThresholdTokens: 50_000}, small); got.Mode != ModeAgentic {
		t.Fatal("scoped follow-up chip should use agentic")
	}
	if got := RefinePlan(ctx, chipMsg, in, small); got.Mode != ModeAgentic {
		t.Fatal("analytical follow-up phrasing should use agentic even on first turn")
	}

	issue := ScopeSignals{Present: true, Truncated: false, EstimatedTokens: 1000}
	if got := RefinePlan(ctx, "what failed?", in, issue); got.Mode != ModeInline {
		t.Fatal("scoped trace with complete overview should use inline path")
	}

	if got := RefinePlan(Context{Locale: "zh-CN"}, "推荐 email skill", in, ScopeSignals{}); got.Mode != ModeStructured {
		t.Fatalf("skill discovery should use structured, got %q", got.Mode)
	}
}

func TestRequiresToolExecution(t *testing.T) {
	chip := "请继续：Top 4 的 input token 占比均 >99%"
	if !RequiresToolExecution(chip) {
		t.Fatal("chip continuation should require tools")
	}
	if RequiresToolExecution("谢谢") {
		t.Fatal("thanks should not require tools")
	}
}

func TestResolveComplexity_openClawWhatIsConversational(t *testing.T) {
	c := Context{Locale: "zh-CN"}
	msg := "OpenClaw 是做什么的？"
	got := ResolveComplexity(c, msg, "chat", ScopeSignals{}, routeInput())
	if got != ComplexityConversational {
		t.Fatalf("product overview should be conversational, got %q", got)
	}
}

func TestRefinePlan_openClawWhatIsInline(t *testing.T) {
	c := Context{Locale: "zh-CN"}
	got := RefinePlan(c, "OpenClaw 是做什么的？", routeInput(), ScopeSignals{})
	if got.Mode != ModeInline {
		t.Fatalf("product overview should use inline, got %q", got.Mode)
	}
	if got.NeedEvidence || got.NeedReport {
		t.Fatal("product overview should not use evidence/report builders")
	}
}

func TestMessageNeedsProductKnowledge(t *testing.T) {
	if !messageNeedsProductKnowledge("怎么安装 openclaw？") {
		t.Fatal("openclaw install question should need product knowledge")
	}
}
