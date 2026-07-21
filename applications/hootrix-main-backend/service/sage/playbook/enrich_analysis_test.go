package playbook

import (
	"testing"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/rules"
)

func TestEnrichRecommendations_fillsStepNotesFromPlaybook(t *testing.T) {
	pre := []rules.PreRecommendation{{
		RuleID: "RuleHighTokenUsage", Type: "trim_context", Title: "压缩高 Token",
	}}
	report := AgentOptimizationReport{
		SchemaVersion: SchemaVersion,
		RuleID:        "RuleHighTokenUsage",
		Strategy: OptimizationStrategy{
			Summary:      "通过 Config 降低 thinking 档位。",
			Directions:   []string{"Config：简单任务降低 thinking"},
			PrimaryLever: "config",
		},
		Steps: []OptimizationStep{{
			Order: 2, Title: "降低 thinking", Lever: "config",
			Operation: OperationSpec{
				Kind: "edit_config", TargetFile: "~/.openclaw/openclaw.json",
				After: `{"routing":{"default":{"thinking":"minimal"}}}`, CopyPayload: `{"routing":{"default":{"thinking":"minimal"}}}`,
			},
		}},
	}
	recs := []llm.EnrichedRecommendation{{
		Type: "trim_context", Title: "压缩高 Token", Confidence: 0.74,
	}}
	out := EnrichRecommendations(recs, map[string]AgentOptimizationReport{pre[0].RuleID: report}, pre, "trace-1", "zh-CN")
	if len(out) != 1 {
		t.Fatalf("len = %d", len(out))
	}
	if out[0].StrategySummary == "" {
		t.Fatal("expected strategy summary from playbook")
	}
	if len(out[0].StepNotes) == 0 || out[0].StepNotes[0].After == "" {
		t.Fatalf("expected step patch, got %+v", out[0].StepNotes)
	}
	desc, patch := BestFixPatch(out[0].StepNotes)
	if patch == "" {
		t.Fatal("BestFixPatch empty")
	}
	if desc == "" {
		t.Fatal("expected step description")
	}
}

func TestBestFixPatch_skipsEmpty(t *testing.T) {
	if _, p := BestFixPatch([]llm.StepNote{{Order: 1, Description: "x"}}); p != "" {
		t.Fatal("expected empty patch")
	}
}
