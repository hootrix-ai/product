package tools

// Outcome is the result of one ToolCall execution.
type Outcome struct {
	Result any
	Render string
	StepID string
	Err    error
}
