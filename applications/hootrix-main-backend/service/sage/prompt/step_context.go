package prompt

import "strings"

func stepContextPrompt(c Context) string {
	if zh(c.Locale) {
		return stepContextPromptZH(c)
	}
	return stepContextPromptEN(c)
}

func hasStepContextContent(c Context) bool {
	s := c.Step
	return strings.TrimSpace(s.RetrievedDocs) != "" ||
		len(s.PreviousActions) > 0 || strings.TrimSpace(s.PlanBlock) != "" ||
		strings.TrimSpace(s.NextObjective) != ""
}

func stepContextPromptEN(c Context) string {
	s := c.Step
	var parts []string
	if docs := strings.TrimSpace(s.RetrievedDocs); docs != "" {
		parts = append(parts, "Retrieved context:\n"+docs)
	}
	if block := strings.TrimSpace(s.PlanBlock); block != "" {
		parts = append(parts, "Current plan:\n"+block)
	}
	if obj := strings.TrimSpace(s.NextObjective); obj != "" {
		parts = append(parts, "Next objective:\n"+obj)
	}
	if len(s.PreviousActions) > 0 {
		var b strings.Builder
		b.WriteString("Previous actions:\n")
		for _, a := range s.PreviousActions {
			b.WriteString("- ")
			b.WriteString(a)
			b.WriteString("\n")
		}
		parts = append(parts, strings.TrimSpace(b.String()))
	}
	if len(parts) == 0 {
		return ""
	}
	return "Step context\n\n" + strings.Join(parts, "\n\n")
}

func stepContextPromptZH(c Context) string {
	s := c.Step
	var parts []string
	if docs := strings.TrimSpace(s.RetrievedDocs); docs != "" {
		parts = append(parts, "检索上下文：\n"+docs)
	}
	if block := strings.TrimSpace(s.PlanBlock); block != "" {
		parts = append(parts, "当前计划：\n"+block)
	}
	if obj := strings.TrimSpace(s.NextObjective); obj != "" {
		parts = append(parts, "下一步目标：\n"+obj)
	}
	if len(s.PreviousActions) > 0 {
		var b strings.Builder
		b.WriteString("先前操作：\n")
		for _, a := range s.PreviousActions {
			b.WriteString("- ")
			b.WriteString(a)
			b.WriteString("\n")
		}
		parts = append(parts, strings.TrimSpace(b.String()))
	}
	if len(parts) == 0 {
		return ""
	}
	return "步骤上下文\n\n" + strings.Join(parts, "\n\n")
}
