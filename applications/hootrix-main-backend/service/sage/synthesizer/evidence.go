package synthesizer

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"hootrix-main-backend/service/sage/stream"
)

// EvidenceItem is one cited source in the final report.
type EvidenceItem struct {
	Kind   string `json:"kind"`
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
}

// EvidenceReport is the structured SYNTHESIZER output (Evidence Builder).
type EvidenceReport struct {
	Conclusion      string         `json:"conclusion"`
	RootCause       string         `json:"rootCause,omitempty"`
	Evidence        []EvidenceItem `json:"evidence"`
	Confidence      float32        `json:"confidence"`
	Recommendations []string       `json:"recommendations,omitempty"`
}

// MemorySnapshot carries working-memory fields without importing loop.
type MemorySnapshot struct {
	RootCause       string
	SuspectServices []string
	Checked         []string
	Findings        []string
}

// BuildInput gathers synthesis context from runtime facts (memory, meta).
type BuildInput struct {
	Locale string
	Memory MemorySnapshot
	Meta   *stream.Meta
}

// BuildScaffold assembles an evidence report from memory, tool steps, and citations.
func BuildScaffold(in BuildInput) EvidenceReport {
	report := EvidenceReport{Confidence: 0.55}
	if in.Memory.RootCause != "" {
		report.RootCause = strings.TrimSpace(in.Memory.RootCause)
		report.Conclusion = report.RootCause
	}

	for _, f := range in.Memory.Findings {
		f = strings.TrimSpace(f)
		if f == "" || IsInternalWorkingMemoryFinding(f) {
			continue
		}
		report.Evidence = append(report.Evidence, EvidenceItem{
			Kind:   memoryEvidenceKind(in.Memory.Checked),
			Label:  truncate(f, 80),
			Detail: f,
		})
	}

	if in.Meta != nil {
		reasoningByStep := map[string]struct{}{}
		for _, r := range in.Meta.Reasoning {
			content := strings.TrimSpace(r.Content)
			if content == "" {
				continue
			}
			if r.Tool == "" && r.Render == "" {
				continue
			}
			if r.ID != "" {
				reasoningByStep[r.ID] = struct{}{}
			}
			label := strings.TrimSpace(r.Title)
			if label == "" {
				label = r.Tool
			}
			report.Evidence = append(report.Evidence, EvidenceItem{
				Kind:   evidenceKindForTool(r.Tool),
				Label:  label,
				Detail: truncate(content, 200),
			})
		}
		for _, step := range in.Meta.Steps {
			if step.Kind == "llm" || step.ID == "generate_reply" || step.ID == "plan" ||
				step.ID == "agent_strategy" || step.ID == "agent_evaluate" || step.ID == "agent_memory" {
				continue
			}
			if _, ok := reasoningByStep[step.ID]; ok {
				continue
			}
			if step.Status != "failed" {
				continue
			}
			report.Evidence = append(report.Evidence, EvidenceItem{
				Kind:   "tool",
				Label:  stepLabelOrID(step),
				Detail: fmt.Sprintf("%s (%s)", step.Status, step.ID),
			})
		}
		for _, c := range in.Meta.Citations {
			label := strings.TrimSpace(c.Title)
			if label == "" {
				label = c.URL
			}
			report.Evidence = append(report.Evidence, EvidenceItem{
				Kind:   citationKind(c.Source),
				Label:  label,
				Detail: strings.TrimSpace(c.Snippet),
			})
		}
	}

	report.Evidence = dedupeEvidence(report.Evidence)
	report.Confidence = estimateConfidence(report)
	return report
}

func memoryEvidenceKind(checked []string) string {
	if len(checked) == 0 {
		return "trace"
	}
	return checked[len(checked)-1]
}

func citationKind(source string) string {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "openclaw_docs", "docs":
		return "knowledge"
	case "clawhub_skills", "clawhub_plugins", "skills", "plugins":
		return "knowledge"
	default:
		if source != "" {
			return "knowledge"
		}
		return "knowledge"
	}
}

func stepLabelOrID(step stream.Step) string {
	if strings.TrimSpace(step.Label) != "" {
		return step.Label
	}
	return step.ID
}

func dedupeEvidence(items []EvidenceItem) []EvidenceItem {
	seen := make(map[string]struct{}, len(items))
	out := make([]EvidenceItem, 0, len(items))
	for _, it := range items {
		key := strings.ToLower(it.Kind + "\x00" + it.Label + "\x00" + it.Detail)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, it)
	}
	const maxItems = 12
	if len(out) > maxItems {
		out = out[:maxItems]
	}
	return out
}

func estimateConfidence(report EvidenceReport) float32 {
	conf := float32(0.45)
	if report.RootCause != "" {
		conf += 0.2
	}
	conf += float32(math.Min(float64(len(report.Evidence))*0.06, 0.35))
	if conf > 0.98 {
		conf = 0.98
	}
	if len(report.Evidence) == 0 {
		conf = 0.35
	}
	return float32(math.Round(float64(conf)*100) / 100)
}

func escapeCell(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(strings.TrimSpace(s), "\n", " ")
	return truncate(s, 160)
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

// ScaffoldSummaryForLLM compresses scaffold findings for the evidence-builder user turn.
func ScaffoldSummaryForLLM(report EvidenceReport, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	var lines []string
	if rc := strings.TrimSpace(report.RootCause); rc != "" {
		if zh {
			lines = append(lines, "工作记忆根因线索："+rc)
		} else {
			lines = append(lines, "Working-memory root cause hint: "+rc)
		}
	}
	for i, ev := range report.Evidence {
		if i >= 6 {
			break
		}
		detail := strings.TrimSpace(ev.Detail)
		if detail == "" {
			detail = ev.Label
		}
		if detail != "" && !IsInternalWorkingMemoryFinding(detail) {
			lines = append(lines, "- "+truncate(detail, 200))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	if zh {
		return "结构化证据摘要（仅供分析）：\n" + strings.Join(lines, "\n")
	}
	return "Structured evidence summary (analyze only):\n" + strings.Join(lines, "\n")
}

// ScaffoldJSON serializes the report scaffold for the synthesis LLM.
func ScaffoldJSON(report EvidenceReport) string {
	b, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(b)
}

// MemoryFromAgentLoop copies persisted working memory into a snapshot.
func MemoryFromAgentLoop(loop *stream.AgentLoop) MemorySnapshot {
	if loop == nil || loop.WorkingMemory == nil {
		return MemorySnapshot{}
	}
	wm := loop.WorkingMemory
	return MemorySnapshot{
		RootCause:       wm.RootCause,
		SuspectServices: append([]string(nil), wm.SuspectServices...),
		Checked:         append([]string(nil), wm.Checked...),
		Findings:        append([]string(nil), wm.Findings...),
	}
}
