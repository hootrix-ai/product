package playbook

import "testing"

func TestDraftPlaybooksForLLM_includesPatch(t *testing.T) {
	reports := map[string]AgentOptimizationReport{
		"RuleHighTokenUsage": {
			RuleID: "RuleHighTokenUsage",
			Problem: ProblemStatement{Headline: "High tokens"},
			Strategy: OptimizationStrategy{Summary: "Lower thinking", PrimaryLever: "config"},
			Steps: []OptimizationStep{{
				Order: 1, Title: "Config patch", Lever: "config",
				Operation: OperationSpec{
					Kind: "edit_config", TargetFile: "~/.openclaw/openclaw.json",
					CopyPayload: `{"thinking":"minimal"}`,
				},
			}},
		},
	}
	out := DraftPlaybooksForLLM(reports)
	row, ok := out["RuleHighTokenUsage"].(map[string]any)
	if !ok {
		t.Fatalf("missing rule: %#v", out)
	}
	steps, ok := row["actionable_steps"].([]map[string]any)
	if !ok || len(steps) == 0 || steps[0]["patch"] == "" {
		t.Fatalf("expected patch in steps: %#v", row)
	}
}
