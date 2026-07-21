package stream

import "hootrix-main-backend/service/sage/llm"

// LoopMetrics captures one agent-loop round for dashboards.
type LoopMetrics struct {
	Round              int     `json:"round"`
	PromptTokens       int     `json:"prompt_tokens,omitempty"`
	CompletionTokens   int     `json:"completion_tokens,omitempty"`
	ReasoningTokens    int     `json:"reasoning_tokens,omitempty"`
	ThinkLatencyMs     int64   `json:"think_latency_ms,omitempty"`
	ToolLatencyMs      int64   `json:"tool_latency_ms,omitempty"`
	ToolCount          int     `json:"tool_count,omitempty"`
	ReasoningLatencyMs int64   `json:"reasoning_latency_ms,omitempty"`
	PlanChanges        int     `json:"plan_changes,omitempty"`
	Confidence         float32 `json:"confidence,omitempty"`
}

// TurnMetrics aggregates a full Sage turn for dashboards.
type TurnMetrics struct {
	Path                   string        `json:"path,omitempty"`
	TotalPromptTokens      int           `json:"total_prompt_tokens,omitempty"`
	TotalCompletionTokens  int           `json:"total_completion_tokens,omitempty"`
	TotalReasoningTokens   int           `json:"total_reasoning_tokens,omitempty"`
	PlanPromptTokens       int           `json:"plan_prompt_tokens,omitempty"`
	PlanCompletionTokens   int           `json:"plan_completion_tokens,omitempty"`
	TotalThinkLatencyMs    int64         `json:"total_think_latency_ms,omitempty"`
	TotalToolLatencyMs     int64         `json:"total_tool_latency_ms,omitempty"`
	TotalReasoningLatencyMs int64        `json:"total_reasoning_latency_ms,omitempty"`
	TotalToolCalls         int           `json:"total_tool_calls,omitempty"`
	RejectedToolCalls      int           `json:"rejected_tool_calls,omitempty"`
	Rounds                 int           `json:"rounds,omitempty"`
	PlanChanges            int           `json:"plan_changes,omitempty"`
	ReplanCount            int           `json:"replan_count,omitempty"`
	Confidence             float32       `json:"confidence,omitempty"`
	TurnLatencyMs          int64         `json:"turn_latency_ms,omitempty"`
	SynthesisLatencyMs     int64         `json:"synthesis_latency_ms,omitempty"`
	Loops                  []LoopMetrics `json:"loops,omitempty"`
}

// RecordUsage accumulates LLM token usage into turn metrics.
func (m *Meta) RecordUsage(u llm.UsageMeta) {
	if m == nil || !u.Billable() {
		return
	}
	if m.TurnMetrics == nil {
		m.TurnMetrics = &TurnMetrics{Path: m.Path}
	}
	m.TurnMetrics.TotalPromptTokens += u.PromptTokens
	m.TurnMetrics.TotalCompletionTokens += u.CompletionTokens
	m.TurnMetrics.TotalReasoningTokens += u.ReasoningTokens
}

// FinalizeTurnMetrics completes turn-level aggregates from loop rounds.
func (m *Meta) FinalizeTurnMetrics(loops []LoopMetrics, replanCount, planPrompt, planCompletion int, turnMs, synthesisMs int64, confidence float32) {
	if m == nil {
		return
	}
	if m.TurnMetrics == nil {
		m.TurnMetrics = &TurnMetrics{Path: m.Path}
	}
	tm := m.TurnMetrics
	if m.Path != "" {
		tm.Path = m.Path
	}
	tm.Loops = loops
	tm.ReplanCount = replanCount
	tm.PlanChanges = replanCount
	tm.PlanPromptTokens = planPrompt
	tm.PlanCompletionTokens = planCompletion
	tm.TurnLatencyMs = turnMs
	tm.SynthesisLatencyMs = synthesisMs
	if confidence > 0 {
		tm.Confidence = confidence
	}

	var thinkMs, toolMs, reasoningMs int64
	var toolCalls int
	for _, r := range loops {
		thinkMs += r.ThinkLatencyMs
		toolMs += r.ToolLatencyMs
		reasoningMs += r.ReasoningLatencyMs
		toolCalls += r.ToolCount
		if r.PlanChanges > tm.PlanChanges {
			tm.PlanChanges = r.PlanChanges
		}
	}
	tm.TotalThinkLatencyMs = thinkMs
	tm.TotalToolLatencyMs = toolMs
	tm.TotalReasoningLatencyMs = reasoningMs
	tm.TotalToolCalls = toolCalls
	tm.Rounds = len(loops)
}
