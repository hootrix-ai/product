package runtime

import (
	"testing"

	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/turn"
)

func TestBuildAgentArtifacts_fromMeta(t *testing.T) {
	meta := &StreamMeta{
		Steps: []StreamStep{{ID: "scan", Kind: "tool", Status: "done", Label: "scan"}},
	}
	mem := sageloop.WorkingMemory{Findings: []string{"finding one"}}
	artifacts := buildAgentArtifacts(meta, mem, "en")
	if artifacts.Findings.Meta == nil {
		t.Fatal("expected meta on findings bundle")
	}
	if len(artifacts.Findings.Memory.Findings) != 1 {
		t.Fatal("expected memory findings")
	}
	if artifacts.Findings.Locale != "en" {
		t.Fatal("expected locale")
	}
}

func TestBuildAgentArtifacts_usedByFinalizePolicy(t *testing.T) {
	plan := turn.ExecutionPlan{
		ResponseKind: turn.ResponseEvidence,
		NeedEvidence: true,
	}
	meta := &StreamMeta{
		Steps: []StreamStep{{ID: "scan", Kind: "tool", Status: "done", Label: "scan"}},
	}
	artifacts := buildAgentArtifacts(meta, sageloop.WorkingMemory{}, "en")
	outcome := buildTurnOutcome(plan, meta, sageloop.WorkingMemory{}, LoopFinalizeHints{})
	if !turn.ShouldRunEvidenceBuilder(plan, outcome) {
		t.Fatal("expected evidence builder with tool steps")
	}
	if artifacts.Findings.Meta == nil {
		t.Fatal("artifacts should carry meta for builder")
	}
}
