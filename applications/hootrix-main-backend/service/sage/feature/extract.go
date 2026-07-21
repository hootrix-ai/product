package feature

import (
	"math"
	"strings"

	"hootrix-main-backend/service/sage/collector"
)

// Snapshot deterministic L1 feature vector from a feature bundle.
type Snapshot struct {
	TotalTokens          int64              `json:"total_tokens"`
	TotalPromptTokens    int64              `json:"total_prompt_tokens"`
	TotalCompletionTokens int64             `json:"total_completion_tokens"`
	TotalCost            float64            `json:"total_cost"`
	DurationMs        int64              `json:"duration_ms"`
	ToolCallCount     int                  `json:"tool_call_count"`
	SkillCallCount    int                  `json:"skill_call_count"`
	SkillCallHist     map[string]int       `json:"skill_call_hist"`
	LLMSpanCount      int                  `json:"llm_span_count"`
	ErrorSpanCount    int                  `json:"error_span_count"`
	AgentLoopRatio    float64            `json:"agent_loop_ratio"`
	MaxSpanTokens     int64              `json:"max_span_tokens"`
	P95DurationMs     int64              `json:"p95_duration_ms"`
	TokensByModel     map[string]int64   `json:"tokens_by_model"`
	SemanticKindHist  map[string]int     `json:"semantic_kind_hist"`
	ToolCallHist      map[string]int     `json:"tool_call_hist"`
	DuplicateInputPairs int              `json:"duplicate_input_pairs"`
	TaskComplexity    float64            `json:"task_complexity_score"`
}

func Extract(bundle *collector.FeatureBundle) Snapshot {
		if bundle == nil {
		return Snapshot{
			TokensByModel:    map[string]int64{},
			SemanticKindHist: map[string]int{},
			ToolCallHist:     map[string]int{},
			SkillCallHist:    map[string]int{},
		}
	}
	s := Snapshot{
		TokensByModel:    copyTokens(bundle.Aggregates.TokensByModel),
		SemanticKindHist: copyIntMap(bundle.Aggregates.SemanticKindHist),
		ToolCallHist:     copyIntMap(bundle.Aggregates.ToolCallHist),
		SkillCallHist:    copyIntMap(bundle.Aggregates.SkillCallHist),
	}
	var durations []int64
	var spanTokens []int64
	prevInput := ""
	dupPairs := 0
	loopKind := 0
	totalSpans := len(bundle.Spans)
	for _, sp := range bundle.Spans {
		s.TotalTokens += sp.Tokens
		if sp.Tokens > s.MaxSpanTokens {
			s.MaxSpanTokens = sp.Tokens
		}
		if sp.DurationMs > 0 {
			durations = append(durations, sp.DurationMs)
			if sp.DurationMs > s.DurationMs {
				s.DurationMs = sp.DurationMs
			}
		}
		spanTokens = append(spanTokens, sp.Tokens)
		kind := strings.ToUpper(strings.TrimSpace(sp.SemanticKind))
		if kind == "" {
			kind = inferKind(sp.Name)
		}
		switch kind {
		case "TOOL":
			s.ToolCallCount++
		case "SKILL":
			s.SkillCallCount++
		case "LLM":
			s.LLMSpanCount++
			if sp.PromptTokens > 0 {
				s.TotalPromptTokens += sp.PromptTokens
			}
			if sp.CompletionTokens > 0 {
				s.TotalCompletionTokens += sp.CompletionTokens
			}
		case "AGENT_LOOP":
			loopKind++
		}
		if sp.Error != "" {
			s.ErrorSpanCount++
		}
		in := strings.TrimSpace(sp.InputSummary)
		if in != "" && prevInput != "" && jaccard(in, prevInput) > 0.85 {
			dupPairs++
		}
		if in != "" {
			prevInput = in
		}
	}
	for _, tr := range bundle.Traces {
		s.TotalCost += tr.TotalCost
		if tr.DurationMs > s.DurationMs {
			s.DurationMs = tr.DurationMs
		}
	}
	// When span rows are missing or lack usage, fall back to trace-level aggregates.
	if s.TotalTokens == 0 && len(bundle.Traces) > 0 {
		for _, tr := range bundle.Traces {
			s.TotalTokens += tr.TotalTokens
		}
	}
	if s.DurationMs == 0 && len(bundle.Traces) > 0 {
		for _, tr := range bundle.Traces {
			if tr.DurationMs > s.DurationMs {
				s.DurationMs = tr.DurationMs
			}
		}
	}
	s.DuplicateInputPairs = dupPairs
	if totalSpans > 0 {
		s.AgentLoopRatio = float64(loopKind) / float64(totalSpans)
	}
	s.P95DurationMs = p95(durations)
	s.TaskComplexity = computeComplexity(s)
	return s
}

func computeComplexity(s Snapshot) float64 {
	score := 0.0
	if s.ToolCallCount > 0 {
		score += 0.25
	}
	if s.ToolCallCount > 5 {
		score += 0.15
	}
	if s.TotalTokens > 8000 {
		score += 0.2
	}
	if s.ErrorSpanCount > 0 {
		score += 0.15
	}
	if s.AgentLoopRatio > 0.2 {
		score += 0.15
	}
	return math.Min(1.0, score)
}

func inferKind(name string) string {
	n := strings.ToLower(name)
	switch {
	case strings.Contains(n, "tool"):
		return "TOOL"
	case strings.Contains(n, "skill"):
		return "SKILL"
	case strings.Contains(n, "llm") || strings.Contains(n, "chat"):
		return "LLM"
	default:
		return "OTHER"
	}
}

func jaccard(a, b string) float64 {
	if a == b {
		return 1
	}
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	setA := map[rune]struct{}{}
	for _, r := range a {
		setA[r] = struct{}{}
	}
	inter := 0
	setB := map[rune]struct{}{}
	for _, r := range b {
		setB[r] = struct{}{}
		if _, ok := setA[r]; ok {
			inter++
		}
	}
	union := len(setA) + len(setB) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func p95(vals []int64) int64 {
	if len(vals) == 0 {
		return 0
	}
	sorted := append([]int64(nil), vals...)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j] < sorted[i] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	idx := int(float64(len(sorted)-1) * 0.95)
	return sorted[idx]
}

func copyTokens(m map[string]int64) map[string]int64 {
	out := map[string]int64{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

func copyIntMap(m map[string]int) map[string]int {
	out := map[string]int{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

// MetricsMap converts snapshot to generic metrics for recommendations.
func (s Snapshot) MetricsMap() map[string]any {
	return map[string]any{
		"total_tokens":            s.TotalTokens,
		"total_prompt_tokens":     s.TotalPromptTokens,
		"total_completion_tokens": s.TotalCompletionTokens,
		"total_cost":              s.TotalCost,
		"duration_ms":           s.DurationMs,
		"tool_call_count":       s.ToolCallCount,
		"skill_call_count":      s.SkillCallCount,
		"error_span_count":      s.ErrorSpanCount,
		"agent_loop_ratio":      s.AgentLoopRatio,
		"duplicate_input_pairs": s.DuplicateInputPairs,
		"task_complexity_score": s.TaskComplexity,
	}
}
