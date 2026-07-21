package playbook_test

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/playbook"
	"hootrix-main-backend/service/sage/rules"
)

func TestBuildFraming_noToolJargonInHeadline(t *testing.T) {
	snap := feature.Snapshot{TotalTokens: 50000, DurationMs: 120000, ToolCallCount: 7}
	ev := playbook.EvidencePack{
		TopRepeatedTool: "read", TopRepeatedCount: 8, CostUSD: 0.35,
	}
	pre := rules.PreRecommendation{RuleID: "RuleRepeatedToolCalls", Title: "x", Rationale: "y"}
	card := feature.TraceCard{ScopeType: "trace"}

	fr := playbook.BuildFraming(pre, snap, ev, card, "zh-CN")
	if strings.Contains(fr.Headline, "read") {
		t.Fatalf("headline leaks tool name: %q", fr.Headline)
	}
	if fr.PrimaryLever == "" {
		t.Fatal("missing primary lever")
	}
}

func TestBuildFromPre_execLoopUserLanguage(t *testing.T) {
	snap := feature.Snapshot{DurationMs: 90000}
	bundle := &collector.FeatureBundle{
		Traces: []collector.TraceRow{{TraceID: "tr-1", MetadataJSON: `{"agentId":"main"}`}},
	}
	bundle.AuditSummary.LoopAlerts = 3
	card := feature.BuildTraceCard(bundle, snap)
	pre := rules.PreRecommendation{
		RuleID: "RuleExecLoop", Type: "reduce_react_steps", Pillar: "efficiency",
		Title: "终止 exec/命令循环", Rationale: "loop",
		Confidence: 0.77, MetricsBefore: snap.MetricsMap(),
	}
	report := playbook.BuildFromPre(pre, snap, card, bundle, "zh-CN", catalog.Hints{})
	if strings.Contains(report.Problem.Headline, "exec") {
		t.Fatalf("headline should not mention exec: %q", report.Problem.Headline)
	}
	if report.Problem.TechnicalDetail == "" {
		t.Fatal("expected technical detail for collapsed evidence")
	}
	if report.Strategy.PrimaryLever != "prompt" {
		t.Fatalf("lever: %s", report.Strategy.PrimaryLever)
	}
}

func TestMergeFromLLM_rejectsTechnicalHeadline(t *testing.T) {
	base := playbook.AgentOptimizationReport{
		Problem: playbook.ProblemStatement{Headline: "Agent 重复探索相同信息"},
		Strategy: playbook.OptimizationStrategy{
			Directions: []string{"Prompt：先规划再执行"},
		},
	}
	merged := playbook.MergeFromLLM(base, playbook.LLMEnrichment{
		ProblemHeadline:    `Tool "read" called 8 times redundantly`,
		StrategyDirections: []string{"Block repeated exec of same command"},
	})
	if strings.Contains(merged.Problem.Headline, "read") {
		t.Fatalf("should revert technical headline: %q", merged.Problem.Headline)
	}
	if strings.Contains(merged.Strategy.Directions[0], "exec") {
		t.Fatalf("should revert technical directions: %v", merged.Strategy.Directions)
	}
}

func TestBuildFromPre_businessPlaybookPRReview(t *testing.T) {
	snap := feature.Snapshot{
		TotalTokens: 50000, ToolCallCount: 8, ToolCallHist: map[string]int{"read": 8},
	}
	bundle := &collector.FeatureBundle{
		Traces: []collector.TraceRow{{
			TraceID: "tr-1",
			MetadataJSON: `{"created_from":"openclaw","agentId":"main"}`,
		}},
		Spans: []collector.SpanRow{
			{SpanID: "s1", Name: "user", SemanticKind: "LLM", Tokens: 200, InputSummary: "please review this pull request"},
			{SpanID: "s2", Name: "read", SemanticKind: "TOOL", Tokens: 100},
		},
	}
	card := feature.BuildTraceCard(bundle, snap)
	pre := rules.PreRecommendation{
		RuleID: "RuleRepeatedToolCalls", Type: "merge_tools", Pillar: "efficiency",
		Title: "重复 tool", Rationale: "read x8", Confidence: 0.74,
	}
	report := playbook.BuildFromPre(pre, snap, card, bundle, "zh-CN", catalog.Hints{})
	if report.BusinessPattern != "pr_review_workflow_v1" {
		t.Fatalf("business pattern: %q", report.BusinessPattern)
	}
	if report.Source != "business" {
		t.Fatalf("source: %s", report.Source)
	}
	if strings.Contains(report.Problem.Headline, "read") {
		t.Fatalf("headline leaks tool: %q", report.Problem.Headline)
	}
	hasSkill := false
	for _, st := range report.Steps {
		if st.Operation.Kind == "install_skill" {
			hasSkill = true
		}
	}
	if !hasSkill {
		t.Fatal("expected install_skill step from business playbook")
	}
}
