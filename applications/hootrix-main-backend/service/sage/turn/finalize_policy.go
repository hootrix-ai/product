package turn

// DecideFinalizeAction selects the Finalize branch from Plan + Outcome only.
func DecideFinalizeAction(plan ExecutionPlan, outcome TurnOutcome) FinalizeAction {
	if shouldRunReportBuilder(plan, outcome) {
		return FinalizeReport
	}
	if shouldRunEvidenceBuilder(plan, outcome) {
		return FinalizeEvidence
	}
	return FinalizeDirect
}

// ShouldRunEvidenceBuilder reports whether Evidence Builder must run.
// Must not accept question/answer strings — only Plan + Outcome.
func ShouldRunEvidenceBuilder(plan ExecutionPlan, outcome TurnOutcome) bool {
	return shouldRunEvidenceBuilder(plan, outcome)
}

// ShouldRunReportBuilder reports whether Report Builder must run.
func ShouldRunReportBuilder(plan ExecutionPlan, outcome TurnOutcome) bool {
	return shouldRunReportBuilder(plan, outcome)
}

func shouldRunEvidenceBuilder(plan ExecutionPlan, outcome TurnOutcome) bool {
	if plan.ResponseKind != ResponseEvidence {
		return false
	}
	if !plan.NeedEvidence {
		return false
	}
	if outcome.DraftCompleted || outcome.HasStructuredReport {
		return false
	}
	if outcome.NeedRetry {
		return false
	}
	if !outcome.EvidenceReady {
		return false
	}
	return true
}

func shouldRunReportBuilder(plan ExecutionPlan, outcome TurnOutcome) bool {
	if plan.ResponseKind != ResponseReport {
		return false
	}
	if !plan.NeedReport {
		return false
	}
	if outcome.DraftCompleted && outcome.HasStructuredReport {
		return false
	}
	if outcome.NeedRetry && !outcome.EvidenceReady {
		return false
	}
	return true
}
