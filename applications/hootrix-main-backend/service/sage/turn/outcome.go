package turn

// TurnOutcome captures Agent Runtime facts at loop/stream end.
// Finalize policy reads only this struct — not user questions or assistant prose.
type TurnOutcome struct {
	HasToolExecution    bool
	EvidenceCount       int
	EvidenceReady       bool
	DraftCompleted      bool
	HasStructuredReport bool
	NeedRetry           bool
}
