package turn

import "testing"

func TestShouldRunEvidenceBuilder_identityDirectPlan(t *testing.T) {
	plan := planFastChat()
	outcome := TurnOutcome{DraftCompleted: true}
	if ShouldRunEvidenceBuilder(plan, outcome) {
		t.Fatal("fast_chat direct plan should not run evidence builder")
	}
}

func TestShouldRunEvidenceBuilder_evidenceReady(t *testing.T) {
	plan := ExecutionPlan{
		Mode:         ModeAgentic,
		ResponseKind: ResponseEvidence,
		NeedEvidence: true,
	}
	outcome := TurnOutcome{
		EvidenceCount: 2,
		EvidenceReady: true,
	}
	if !ShouldRunEvidenceBuilder(plan, outcome) {
		t.Fatal("expected evidence builder when evidence ready and draft incomplete")
	}
}

func TestShouldRunEvidenceBuilder_skipsCompletedDraft(t *testing.T) {
	plan := ExecutionPlan{
		ResponseKind: ResponseEvidence,
		NeedEvidence: true,
	}
	outcome := TurnOutcome{
		EvidenceReady:       true,
		DraftCompleted:      true,
		HasStructuredReport: true,
	}
	if ShouldRunEvidenceBuilder(plan, outcome) {
		t.Fatal("completed structured draft should skip evidence builder")
	}
}

func TestShouldRunEvidenceBuilder_noEvidence(t *testing.T) {
	plan := ExecutionPlan{
		ResponseKind: ResponseEvidence,
		NeedEvidence: true,
	}
	outcome := TurnOutcome{EvidenceReady: false}
	if ShouldRunEvidenceBuilder(plan, outcome) {
		t.Fatal("missing evidence should not run builder")
	}
}

func TestDecideFinalizeAction_report(t *testing.T) {
	plan := planDeepAnalysis()
	outcome := TurnOutcome{}
	if got := DecideFinalizeAction(plan, outcome); got != FinalizeReport {
		t.Fatalf("got %q want report", got)
	}
}

func TestDecideFinalizeAction_directInline(t *testing.T) {
	plan := planInline(0.9, Context{}, "", "chat")
	outcome := TurnOutcome{DraftCompleted: true}
	if got := DecideFinalizeAction(plan, outcome); got != FinalizeDirect {
		t.Fatalf("got %q want direct", got)
	}
}
