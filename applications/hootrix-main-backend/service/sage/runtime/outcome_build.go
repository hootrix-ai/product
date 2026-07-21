package runtime

import (
	"strings"

	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/synthesizer"
	"hootrix-main-backend/service/sage/turn"
)

// LoopFinalizeHints carries loop-exit facts used only when assembling TurnOutcome.
type LoopFinalizeHints struct {
	Content             string
	FinalRoundToolCalls bool
}

func buildTurnOutcome(plan turn.ExecutionPlan, meta *StreamMeta, mem sageloop.WorkingMemory, hints LoopFinalizeHints) turn.TurnOutcome {
	evidenceCount := countRuntimeEvidence(meta, mem)
	hasTools := countRuntimeToolSteps(meta) > 0
	structured := contentHasStructuredReport(hints.Content)
	cleaned := strings.TrimSpace(sanitizeAssistantAnswer(hints.Content))
	hasFailed := hasFailedToolSteps(meta)

	evidenceReady := evidenceCount > 0
	needRetry := hasFailed && !structured

	draftCompleted := false
	if cleaned != "" && !hints.FinalRoundToolCalls {
		if containsPseudoToolCallText(hints.Content) {
			draftCompleted = false
		} else {
			switch plan.ResponseKind {
			case turn.ResponseDirect:
				draftCompleted = true
			case turn.ResponseEvidence, turn.ResponseReport:
				if structured || synthesizer.IsAcceptableEvidenceAnswer(cleaned) {
					draftCompleted = true
				} else if !plan.NeedEvidence && !plan.NeedReport {
					draftCompleted = true
				}
			default:
				draftCompleted = true
			}
		}
	}

	return turn.TurnOutcome{
		HasToolExecution:    hasTools,
		EvidenceCount:       evidenceCount,
		EvidenceReady:       evidenceReady,
		DraftCompleted:      draftCompleted,
		HasStructuredReport: structured,
		NeedRetry:           needRetry,
	}
}

func countRuntimeEvidence(meta *StreamMeta, mem sageloop.WorkingMemory) int {
	n := 0
	if meta != nil {
		n += len(meta.Citations)
		for _, step := range meta.Steps {
			if isRuntimeEvidenceToolStep(step) && (step.Status == "done" || step.Status == "failed") {
				n++
			}
		}
	}
	for _, f := range mem.Findings {
		if strings.TrimSpace(f) != "" && !synthesizer.IsInternalWorkingMemoryFinding(f) {
			n++
		}
	}
	return n
}

func countRuntimeToolSteps(meta *StreamMeta) int {
	if meta == nil {
		return 0
	}
	n := 0
	for _, step := range meta.Steps {
		if isRuntimeEvidenceToolStep(step) && (step.Status == "done" || step.Status == "failed") {
			n++
		}
	}
	return n
}

func isRuntimeEvidenceToolStep(step StreamStep) bool {
	if step.Kind == "llm" || step.ID == "generate_reply" || step.ID == "plan" ||
		step.ID == "evidence_build" || step.ID == "report_build" ||
		step.ID == "agent_strategy" || step.ID == "agent_evaluate" || step.ID == "agent_memory" {
		return false
	}
	return step.Kind != ""
}

func hasFailedToolSteps(meta *StreamMeta) bool {
	if meta == nil {
		return false
	}
	for _, step := range meta.Steps {
		if step.Status != "failed" || step.Kind == "" || step.Kind == "llm" {
			continue
		}
		if isSoftOptionalStep(step.ID) {
			continue
		}
		return true
	}
	return false
}

// isSoftOptionalStep marks prefetch / judge steps whose empty result must not block finalize.
func isSoftOptionalStep(stepID string) bool {
	switch stepID {
	case "prefetch_knowledge", "prefetch_skills", "context_judge":
		return true
	default:
		return false
	}
}

func contentHasStructuredReport(content string) bool {
	text := strings.TrimSpace(sanitizeAssistantAnswer(content))
	if text == "" || !strings.Contains(text, "## ") {
		return false
	}
	lower := strings.ToLower(text)
	return strings.Contains(text, "结论") || strings.Contains(lower, "conclusion") ||
		strings.Contains(text, "依据") || strings.Contains(lower, "evidence")
}
