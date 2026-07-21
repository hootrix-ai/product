package turn

import "testing"

func TestJudgeContextNeed_timeoutSkipsSkills(t *testing.T) {
	obs := ContextObservation{
		Scoped:              true,
		OverviewPresent:     true,
		HasActionableIssues: true,
		Intent:              "chat",
	}
	need := JudgeContextNeed(Context{TraceID: "t1", Locale: "zh-CN"}, "为什么 timeout？", obs)
	if need.Knowledge {
		t.Fatal("timeout query should not prefetch knowledge")
	}
	if need.Skills {
		t.Fatal("timeout query should not prefetch skills")
	}
	if need.SkillsConf < 0.8 {
		t.Fatalf("expected high skills confidence, got %v", need.SkillsConf)
	}
}

func TestJudgeContextNeed_productKnowledge(t *testing.T) {
	obs := ContextObservation{Scoped: false, OverviewPresent: false, Intent: "chat"}
	need := JudgeContextNeed(Context{Locale: "zh-CN"}, "怎么安装 openclaw？", obs)
	if !need.Knowledge {
		t.Fatal("product install should prefetch knowledge")
	}
}

func TestJudgeContextNeed_skillIntentWithIssues(t *testing.T) {
	obs := ContextObservation{
		Scoped:              true,
		OverviewPresent:     true,
		HasActionableIssues: true,
		Intent:              "skill_discovery",
	}
	need := JudgeContextNeed(Context{TraceID: "t1"}, "推荐能修复的 skill", obs)
	if !need.Skills {
		t.Fatal("skill discovery with trace issues should prefetch skills")
	}
}

func TestJudgeContextNeed_optimizeWithIssues(t *testing.T) {
	obs := ContextObservation{
		Scoped:              true,
		OverviewPresent:     true,
		HasActionableIssues: true,
		Intent:              "chat",
	}
	need := JudgeContextNeed(Context{TraceID: "t1"}, "有什么 skill 可以优化这个 trace？", obs)
	if !need.Skills {
		t.Fatal("optimization + skill phrasing should prefetch skills")
	}
}

func TestContextNeedNeedsLLMJudge(t *testing.T) {
	need := ContextNeed{KnowledgeConf: 0.5, SkillsConf: 0.9}
	if !need.NeedsLLMJudge(true) {
		t.Fatal("low knowledge confidence should trigger LLM judge")
	}
	if need.NeedsLLMJudge(false) {
		t.Fatal("LLM disabled should skip judge")
	}
}
