package runtime

import (
	"testing"

	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/turn"
)

func TestBuildTurnOutcome_directPlanCompleted(t *testing.T) {
	plan := turn.ExecutionPlan{ResponseKind: turn.ResponseDirect}
	out := buildTurnOutcome(plan, &StreamMeta{}, sageloop.WorkingMemory{}, LoopFinalizeHints{
		Content: "我是 Sage，OpenClaw 的 AI 智能分析专家。",
	})
	if !out.DraftCompleted {
		t.Fatal("direct plan with content should mark draft completed")
	}
	if turn.ShouldRunEvidenceBuilder(plan, out) {
		t.Fatal("direct outcome should not run evidence builder")
	}
}

func TestBuildTurnOutcome_identityQuestionScenario(t *testing.T) {
	plan := turn.ExecutionPlan{
		Mode:         turn.ModeFastChat,
		ResponseKind: turn.ResponseDirect,
		NeedEvidence: false,
	}
	out := buildTurnOutcome(plan, &StreamMeta{}, sageloop.WorkingMemory{}, LoopFinalizeHints{
		Content: "我是 Sage，OpenClaw 的 AI 智能分析专家。",
	})
	if turn.DecideFinalizeAction(plan, out) != turn.FinalizeDirect {
		t.Fatal("identity fast_chat should finalize direct")
	}
}

func TestBuildTurnOutcome_evidenceReadyIncompleteDraft(t *testing.T) {
	plan := turn.ExecutionPlan{
		ResponseKind: turn.ResponseEvidence,
		NeedEvidence: true,
	}
	meta := &StreamMeta{
		Steps: []StreamStep{{ID: "scan", Kind: "tool", Status: "done", Label: "scan"}},
	}
	out := buildTurnOutcome(plan, meta, sageloop.WorkingMemory{}, LoopFinalizeHints{
		Content: "初步看起来正常。",
	})
	if !out.EvidenceReady {
		t.Fatal("expected evidence ready")
	}
	if !turn.ShouldRunEvidenceBuilder(plan, out) {
		t.Fatal("expected evidence builder for incomplete structured draft")
	}
}

func TestBuildTurnOutcome_acceptableEvidenceDraftSkipsBuilder(t *testing.T) {
	plan := turn.ExecutionPlan{
		ResponseKind: turn.ResponseEvidence,
		NeedEvidence: true,
	}
	meta := &StreamMeta{
		Steps: []StreamStep{{ID: "fetch_top_traces", Kind: "tool", Status: "done", Label: "top"}},
	}
	content := "## 主要发现\n\n1. Top Trace Token 偏高。\n\n## 结论\n\nWorkspace 近期无集中错误，但最高 Token Trace 需关注。\n\n## 建议\n\n1. 裁剪 system prompt。"
	out := buildTurnOutcome(plan, meta, sageloop.WorkingMemory{}, LoopFinalizeHints{Content: content})
	if !out.DraftCompleted {
		t.Fatal("acceptable evidence answer should mark draft completed")
	}
	if turn.ShouldRunEvidenceBuilder(plan, out) {
		t.Fatal("should skip evidence builder when think draft is acceptable")
	}
	if turn.DecideFinalizeAction(plan, out) != turn.FinalizeDirect {
		t.Fatal("expected finalize direct")
	}
}

func TestBuildTurnOutcome_prefetchFailureDoesNotNeedRetry(t *testing.T) {
	plan := turn.ExecutionPlan{
		ResponseKind: turn.ResponseEvidence,
		NeedEvidence: true,
	}
	meta := &StreamMeta{
		Steps: []StreamStep{
			{ID: "prefetch_knowledge", Kind: "tool", Status: "failed"},
			{ID: "search_skills", Kind: "tool", Status: "done", Label: "search_skills"},
		},
	}
	out := buildTurnOutcome(plan, meta, sageloop.WorkingMemory{}, LoopFinalizeHints{Content: ""})
	if out.NeedRetry {
		t.Fatal("prefetch_knowledge failure should not set NeedRetry")
	}
	if !out.EvidenceReady {
		t.Fatal("expected evidence ready from search_skills")
	}
	if !turn.ShouldRunEvidenceBuilder(plan, out) {
		t.Fatal("expected evidence builder when draft empty and evidence ready")
	}
}

func TestContentHasStructuredReport(t *testing.T) {
	if !contentHasStructuredReport("## 结论\n\n正常\n\n## 依据\n\n来自 scan") {
		t.Fatal("expected structured report detection")
	}
	if contentHasStructuredReport("我是 Sage。") {
		t.Fatal("plain prose should not be structured report")
	}
}
