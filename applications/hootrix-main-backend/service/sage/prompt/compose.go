package prompt

import "strings"

// Compose assembles layered prompts:
// System → Runtime → Task (incl. loop state) → Step Context → Format.
func Compose(c Context) string {
	var parts []string
	if sys := strings.TrimSpace(systemPrompt(c)); sys != "" {
		parts = append(parts, sys)
	}
	if rt := strings.TrimSpace(runtimePrompt(c)); rt != "" && hasRuntimeContent(c) {
		parts = append(parts, rt)
	}
	if task := strings.TrimSpace(taskPrompt(c)); task != "" && hasTaskContent(c) {
		parts = append(parts, task)
	}
	if step := strings.TrimSpace(stepContextPrompt(c)); step != "" && hasStepContextContent(c) {
		parts = append(parts, step)
	}
	if fmt := strings.TrimSpace(formatPrompt(c)); fmt != "" {
		parts = append(parts, fmt)
	}
	return strings.Join(parts, "\n\n")
}

// ComposeMinimal builds system + format only (fast chat / synthesis paths without full runtime).
func ComposeMinimal(c Context) string {
	c.Agentic = false
	c.Mode = ""
	c.MaxRounds = 0
	c.ToolBudget = 0
	c.ScopeFacts = ""
	c.OverviewTier = ""
	c.KnownObservations = nil
	c.CurrentTime = ""
	c.Loop = LoopState{}
	c.Step = StepContext{}
	return Compose(c)
}
