package playbook_test

import (
	"testing"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/playbook"
	"hootrix-main-backend/service/sage/rules"
)

func TestBuildFromPre_highTokenOpenClaw(t *testing.T) {
	snap := feature.Snapshot{
		TotalTokens: 179857, TotalCost: 0.42, DurationMs: 89000,
		ToolCallCount: 7, ToolCallHist: map[string]int{"read": 7},
	}
	bundle := &collector.FeatureBundle{
		Traces: []collector.TraceRow{{
			TraceID: "tr-1",
			MetadataJSON: `{"created_from":"openclaw","agentId":"main","costUsd":0.42,"openclaw_routing":{"thinking":"high"}}`,
		}},
		Spans: []collector.SpanRow{
			{SpanID: "s1", Name: "read", SemanticKind: "TOOL", Tokens: 100},
		},
	}
	card := feature.BuildTraceCard(bundle, snap)
	pre := rules.PreRecommendation{
		RuleID: "RuleHighTokenUsage", Type: "trim_context", Pillar: "cost",
		Title: "压缩高 Token", Rationale: "token 过高",
		Confidence: 0.74, MetricsBefore: snap.MetricsMap(),
		EstAfter: map[string]any{"token_delta": map[string]any{"point": -35971.0}},
	}
	report := playbook.BuildFromPre(pre, snap, card, bundle, "zh-CN", catalog.Hints{})
	if report.Problem.Headline == "" {
		t.Fatal("missing problem headline")
	}
	if len(report.Steps) < 2 {
		t.Fatalf("expected steps, got %d", len(report.Steps))
	}
	if report.Strategy.Summary == "" && report.Problem.Headline == "" {
		t.Fatal("missing strategy or problem headline")
	}
	hasCopy := false
	for _, st := range report.Steps {
		if st.Operation.CopyPayload != "" {
			hasCopy = true
		}
	}
	if !hasCopy {
		t.Fatal("expected copy-paste step")
	}
}

func TestStepsToActions(t *testing.T) {
	steps := []playbook.OptimizationStep{{
		StepID: "step_1", ActionID: "step_1_copy", ActionLabel: "复制",
		Operation: playbook.OperationSpec{Kind: "edit_prompt", CopyPayload: "hello"},
	}}
	acts := playbook.StepsToActions(steps, "tr-1", "zh-CN")
	if len(acts) != 1 || acts[0].Kind != "copy_step_patch" {
		t.Fatalf("unexpected actions: %+v", acts)
	}
}
