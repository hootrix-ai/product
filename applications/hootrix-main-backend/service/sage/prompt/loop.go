package prompt

import (
	"fmt"
	"strings"
)

func loopPrompt(c Context) string {
	if zh(c.Locale) {
		return loopPromptZH(c)
	}
	return loopPromptEN(c)
}

func hasLoopContent(c Context) bool {
	l := c.Loop
	return l.Iteration > 0 || l.FailureCount > 0 || l.RemainingBudget > 0 ||
		len(l.CompletedSteps) > 0 || len(l.PendingSteps) > 0
}

func loopPromptEN(c Context) string {
	l := c.Loop
	var b strings.Builder
	b.WriteString("Loop state\n")
	if l.Iteration > 0 && l.MaxIterations > 0 {
		b.WriteString(fmt.Sprintf("- Iteration: %d / %d\n", l.Iteration, l.MaxIterations))
	} else if l.MaxIterations > 0 {
		b.WriteString(fmt.Sprintf("- Max iterations: %d\n", l.MaxIterations))
	}
	if l.MaxBudget > 0 {
		if l.RemainingBudget > 0 {
			b.WriteString(fmt.Sprintf("- Tool output budget: %d remaining / %d\n", l.RemainingBudget, l.MaxBudget))
		} else {
			b.WriteString(fmt.Sprintf("- Tool output budget cap: %d\n", l.MaxBudget))
		}
	}
	if l.FailureCount > 0 {
		b.WriteString(fmt.Sprintf("- Failure / duplicate calls: %d\n", l.FailureCount))
	}
	if len(l.CompletedSteps) > 0 {
		b.WriteString("\nCompleted subgoals:\n")
		for _, s := range l.CompletedSteps {
			b.WriteString("- ")
			b.WriteString(s)
			b.WriteString("\n")
		}
	}
	if len(l.PendingSteps) > 0 {
		b.WriteString("\nRemaining:\n")
		for _, s := range l.PendingSteps {
			b.WriteString("- ")
			b.WriteString(s)
			b.WriteString("\n")
		}
	}
	return strings.TrimSpace(b.String())
}

func loopPromptZH(c Context) string {
	l := c.Loop
	var b strings.Builder
	b.WriteString("循环状态\n")
	if l.Iteration > 0 && l.MaxIterations > 0 {
		b.WriteString(fmt.Sprintf("- 轮次：%d / %d\n", l.Iteration, l.MaxIterations))
	} else if l.MaxIterations > 0 {
		b.WriteString(fmt.Sprintf("- 最大轮次：%d\n", l.MaxIterations))
	}
	if l.MaxBudget > 0 {
		if l.RemainingBudget > 0 {
			b.WriteString(fmt.Sprintf("- 工具输出预算：剩余 %d / %d\n", l.RemainingBudget, l.MaxBudget))
		} else {
			b.WriteString(fmt.Sprintf("- 工具输出预算上限：%d\n", l.MaxBudget))
		}
	}
	if l.FailureCount > 0 {
		b.WriteString(fmt.Sprintf("- 失败 / 重复调用：%d\n", l.FailureCount))
	}
	if len(l.CompletedSteps) > 0 {
		b.WriteString("\n已完成子目标：\n")
		for _, s := range l.CompletedSteps {
			b.WriteString("- ")
			b.WriteString(s)
			b.WriteString("\n")
		}
	}
	if len(l.PendingSteps) > 0 {
		b.WriteString("\n待完成：\n")
		for _, s := range l.PendingSteps {
			b.WriteString("- ")
			b.WriteString(s)
			b.WriteString("\n")
		}
	}
	return strings.TrimSpace(b.String())
}
