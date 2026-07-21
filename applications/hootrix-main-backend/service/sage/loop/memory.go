package loop

import (
	"encoding/json"
	"strings"

	"hootrix-main-backend/service/sage/llm"
)

// WorkingMemory holds compressed agent findings across tool rounds.
type WorkingMemory struct {
	RootCause       string   `json:"rootCause,omitempty"`
	SuspectServices []string `json:"suspectServices,omitempty"`
	Checked         []string `json:"checked,omitempty"`
	Findings        []string `json:"findings,omitempty"`
	OpenQuestions   []string `json:"openQuestions,omitempty"`
}

func (m *WorkingMemory) IsEmpty() bool {
	if m == nil {
		return true
	}
	return m.RootCause == "" && len(m.SuspectServices) == 0 && len(m.Checked) == 0 &&
		len(m.Findings) == 0 && len(m.OpenQuestions) == 0
}

// MergeFindings incorporates extracted observation fields.
func (m *WorkingMemory) MergeFindings(patch WorkingMemory) {
	if m == nil {
		return
	}
	if patch.RootCause != "" {
		m.RootCause = patch.RootCause
	}
	m.SuspectServices = mergeStrings(m.SuspectServices, patch.SuspectServices)
	m.Checked = mergeStrings(m.Checked, patch.Checked)
	m.Findings = mergeStrings(m.Findings, patch.Findings)
	m.OpenQuestions = mergeStrings(m.OpenQuestions, patch.OpenQuestions)
	const maxFindings = 12
	if len(m.Findings) > maxFindings {
		m.Findings = m.Findings[len(m.Findings)-maxFindings:]
	}
}

func mergeStrings(existing, add []string) []string {
	seen := make(map[string]struct{}, len(existing)+len(add))
	out := make([]string, 0, len(existing)+len(add))
	for _, s := range append(existing, add...) {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		key := strings.ToLower(s)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, s)
	}
	return out
}

// FormatMemorySummary renders working memory for prompts and telemetry.
func FormatMemorySummary(m WorkingMemory, locale string) string {
	if m.IsEmpty() {
		return ""
	}
	zh := locale == "zh-CN" || locale == "zh"
	var b strings.Builder
	if zh {
		b.WriteString("## 工作记忆\n")
	} else {
		b.WriteString("## Working memory\n")
	}
	if m.RootCause != "" {
		if zh {
			b.WriteString("- 根因候选：")
		} else {
			b.WriteString("- Root cause: ")
		}
		b.WriteString(m.RootCause)
		b.WriteString("\n")
	}
	if len(m.SuspectServices) > 0 {
		if zh {
			b.WriteString("- 可疑服务：")
		} else {
			b.WriteString("- Suspect services: ")
		}
		b.WriteString(strings.Join(m.SuspectServices, ", "))
		b.WriteString("\n")
	}
	if len(m.Checked) > 0 {
		if zh {
			b.WriteString("- 已检查：")
		} else {
			b.WriteString("- Checked: ")
		}
		b.WriteString(strings.Join(m.Checked, ", "))
		b.WriteString("\n")
	}
	for _, f := range m.Findings {
		b.WriteString("- ")
		b.WriteString(f)
		b.WriteString("\n")
	}
	for _, q := range m.OpenQuestions {
		if zh {
			b.WriteString("- 待确认：")
		} else {
			b.WriteString("- Open: ")
		}
		b.WriteString(q)
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

// MemoryPromptBlock wraps working memory for injection into Think prompts.
func MemoryPromptBlock(m WorkingMemory, locale string) string {
	summary := FormatMemorySummary(m, locale)
	if summary == "" {
		return ""
	}
	raw, _ := json.Marshal(m)
	zh := locale == "zh-CN" || locale == "zh"
	var hint string
	if zh {
		hint = "以下是已提取的关键发现（替代完整工具输出历史）。请基于工作记忆继续推理；如需更多细节再调用工具。"
	} else {
		hint = "Key findings extracted so far (replaces full tool transcript history). Continue from working memory; call tools only if you need more detail."
	}
	return "<working_memory>\n" + summary + "\n\n" + hint + "\n\n" + string(raw) + "\n</working_memory>"
}

// BuildThinkMessages returns base context plus memory summary (stable prompt size).
func BuildThinkMessages(base []llm.ChatMessage, memory WorkingMemory, locale string) []llm.ChatMessage {
	if memory.IsEmpty() {
		out := make([]llm.ChatMessage, len(base))
		copy(out, base)
		return out
	}
	block := MemoryPromptBlock(memory, locale)
	if block == "" {
		out := make([]llm.ChatMessage, len(base))
		copy(out, base)
		return out
	}
	out := make([]llm.ChatMessage, 0, len(base)+1)
	out = append(out, base...)
	out = append(out, llm.ChatMessage{"role": "user", "content": block})
	return out
}

// CloneMessages copies chat messages for a frozen loop base.
func CloneMessages(msgs []llm.ChatMessage) []llm.ChatMessage {
	out := make([]llm.ChatMessage, len(msgs))
	copy(out, msgs)
	return out
}
