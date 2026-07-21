package turn

// ResponseKind is the terminal answer shape chosen by ROUTER (Finalize branches on this only).
type ResponseKind string

const (
	ResponseDirect  ResponseKind = "direct"
	ResponseEvidence ResponseKind = "evidence"
	ResponseReport  ResponseKind = "report"
)

// OutputStyle guides prompt/Builder formatting; Finalize does not parse user text.
type OutputStyle string

const (
	OutputStyleProse              OutputStyle = "prose"
	OutputStyleStructuredMarkdown OutputStyle = "structured_markdown"
	OutputStyleReportLongform     OutputStyle = "report_longform"
)

// FinalizeAction is the runtime branch after Agent Loop / inline stream.
type FinalizeAction string

const (
	FinalizeDirect   FinalizeAction = "direct"
	FinalizeEvidence FinalizeAction = "evidence"
	FinalizeReport   FinalizeAction = "report"
)
