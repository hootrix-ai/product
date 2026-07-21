package playbook_test

import (
	"testing"

	"hootrix-main-backend/service/sage/playbook"
)

func TestMergeFromLLM(t *testing.T) {
	report := playbook.AgentOptimizationReport{
		SchemaVersion: playbook.SchemaVersion,
		Problem:       playbook.ProblemStatement{Headline: "template headline"},
		Strategy:      playbook.OptimizationStrategy{Summary: "template summary"},
		Steps:         []playbook.OptimizationStep{{Order: 2, Title: "step2", Operation: playbook.OperationSpec{CopyPayload: "old"}}},
	}
	merged := playbook.MergeFromLLM(report, playbook.LLMEnrichment{
		ProblemHeadline: "LLM headline",
		StrategySummary: "LLM strategy",
		StepNotes:       []playbook.StepNote{{Order: 2, After: "new patch"}},
	})
	if merged.Problem.Headline != "LLM headline" {
		t.Fatalf("headline: %s", merged.Problem.Headline)
	}
	if merged.Steps[0].Operation.CopyPayload != "new patch" {
		t.Fatalf("step after: %s", merged.Steps[0].Operation.CopyPayload)
	}
	if merged.Source != "llm_enriched" {
		t.Fatalf("source: %s", merged.Source)
	}
}
