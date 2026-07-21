package loop

import (
	"encoding/json"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/llm"
)

// StepStatus tracks progress on a strategy step.
type StepStatus string

const (
	StepPending StepStatus = "pending"
	StepRunning StepStatus = "running"
	StepDone    StepStatus = "done"
	StepSkipped StepStatus = "skipped"
)

// StrategyStep is one planned action toward the goal.
type StrategyStep struct {
	ID          int        `json:"id"`
	Description string     `json:"description"`
	ToolHint    string     `json:"tool_hint,omitempty"`
	Status      StepStatus `json:"status,omitempty"`
}

// AgentPlan is the explicit Goal + Strategy produced before tool execution.
type AgentPlan struct {
	Goal           string         `json:"goal"`
	Steps          []StrategyStep `json:"steps"`
	CurrentStep    int            `json:"current_step,omitempty"`
	Revision       int            `json:"revision,omitempty"`
	FormattedBlock string         `json:"-"`
}

// PlanEvaluation is the result of the Evaluate phase.
type PlanEvaluation struct {
	GoalMet    bool
	NeedReplan bool
	Reason     string
}

// ParseAgentPlanJSON decodes LLM plan output.
func ParseAgentPlanJSON(raw string) (AgentPlan, error) {
	raw = extractPlanJSON(raw)
	var payload struct {
		Goal  string `json:"goal"`
		Steps []struct {
			ID          int    `json:"id"`
			Description string `json:"description"`
			ToolHint    string `json:"tool_hint"`
		} `json:"steps"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return AgentPlan{}, err
	}
	plan := AgentPlan{Goal: strings.TrimSpace(payload.Goal), Revision: 1}
	for i, s := range payload.Steps {
		id := s.ID
		if id <= 0 {
			id = i + 1
		}
		desc := strings.TrimSpace(s.Description)
		if desc == "" {
			continue
		}
		plan.Steps = append(plan.Steps, StrategyStep{
			ID:          id,
			Description: desc,
			ToolHint:    strings.TrimSpace(s.ToolHint),
			Status:      StepPending,
		})
	}
	if plan.Goal == "" || len(plan.Steps) == 0 {
		return AgentPlan{}, fmt.Errorf("plan missing goal or steps")
	}
	plan.FormattedBlock = FormatPlanBlock(plan, "en")
	return plan, nil
}

func extractPlanJSON(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") {
		raw = strings.TrimPrefix(raw, "```json")
		raw = strings.TrimPrefix(raw, "```")
		raw = strings.TrimSuffix(raw, "```")
		raw = strings.TrimSpace(raw)
	}
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start >= 0 && end > start {
		return raw[start : end+1]
	}
	return raw
}

// FormatPlanBlock renders Goal + Strategy for prompts and UI.
func FormatPlanBlock(plan AgentPlan, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	var b strings.Builder
	if zh {
		b.WriteString("## 目标\n")
		b.WriteString(plan.Goal)
		b.WriteString("\n\n## 策略\n")
	} else {
		b.WriteString("## Goal\n")
		b.WriteString(plan.Goal)
		b.WriteString("\n\n## Strategy\n")
	}
	for _, step := range plan.Steps {
		status := step.Status
		if status == "" {
			status = StepPending
		}
		line := fmt.Sprintf("%d. [%s] %s", step.ID, status, step.Description)
		if step.ToolHint != "" {
			line += fmt.Sprintf(" (%s)", step.ToolHint)
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	if plan.Revision > 1 {
		if zh {
			b.WriteString(fmt.Sprintf("\n(修订 #%d)", plan.Revision))
		} else {
			b.WriteString(fmt.Sprintf("\n(revision #%d)", plan.Revision))
		}
	}
	return strings.TrimSpace(b.String())
}

// AppendPlanContext injects the agent plan as a system addendum.
func AppendPlanContext(msgs []llm.ChatMessage, plan AgentPlan, locale string) []llm.ChatMessage {
	block := FormatPlanBlock(plan, locale)
	tag := "<agent_plan>\n" + block + "\n</agent_plan>\n\nFollow the strategy in order. Mark progress mentally; call tools for data-gathering steps before writing the final conclusion."
	out := make([]llm.ChatMessage, len(msgs))
	copy(out, msgs)
	for i := range out {
		if role, _ := out[i]["role"].(string); role != "system" {
			continue
		}
		content, _ := out[i]["content"].(string)
		out[i]["content"] = strings.TrimSpace(content) + "\n\n" + tag
		return out
	}
	out = append([]llm.ChatMessage{{"role": "system", "content": tag}}, out...)
	return out
}

// ReplanUserMessage builds the user nudge after Evaluate triggers Replan.
func ReplanUserMessage(plan AgentPlan, eval PlanEvaluation, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	block := FormatPlanBlock(plan, locale)
	if zh {
		return fmt.Sprintf("评估：%s\n\n请按更新后的策略继续执行：\n\n%s", eval.Reason, block)
	}
	return fmt.Sprintf("Evaluation: %s\n\nContinue with the updated strategy:\n\n%s", eval.Reason, block)
}

// ActiveStep returns the current pending/running step index, or -1 if all done.
func (p AgentPlan) ActiveStep() int {
	for i, s := range p.Steps {
		if s.Status == StepPending || s.Status == StepRunning {
			return i
		}
	}
	return -1
}

// MarkStepDone marks a step completed.
func (p *AgentPlan) MarkStepDone(index int) {
	if p == nil || index < 0 || index >= len(p.Steps) {
		return
	}
	p.Steps[index].Status = StepDone
	p.CurrentStep = index + 1
}

// MarkStepRunning marks the active step as running.
func (p *AgentPlan) MarkStepRunning(index int) {
	if p == nil || index < 0 || index >= len(p.Steps) {
		return
	}
	p.Steps[index].Status = StepRunning
}

// AllDataStepsDone returns true when every non-conclusion step is done.
func (p AgentPlan) AllDataStepsDone() bool {
	if len(p.Steps) == 0 {
		return false
	}
	for i, s := range p.Steps {
		if i == len(p.Steps)-1 {
			continue
		}
		if s.Status != StepDone && s.Status != StepSkipped {
			return false
		}
	}
	return true
}

// LooksLikeConclusion detects final-answer structure in Think output.
func LooksLikeConclusion(content string) bool {
	text := strings.TrimSpace(content)
	if text == "" {
		return false
	}
	lower := strings.ToLower(text)
	if strings.Contains(text, "## 结论") || strings.Contains(lower, "## conclusion") {
		return true
	}
	if strings.Contains(text, "## 主要发现") || strings.Contains(lower, "## key findings") {
		return true
	}
	if strings.Contains(text, "## 依据") || strings.Contains(lower, "## evidence") {
		return true
	}
	return strings.Contains(text, "## 建议") || strings.Contains(lower, "## recommendations")
}
