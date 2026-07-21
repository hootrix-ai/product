package feature

import (
	"sort"
	"strings"

	"hootrix-main-backend/service/sage/collector"
)

// TraceCard is a compact intermediate representation for LLM context (~1-2KB).
// Inspired by ClawTrace CostCraft — surfaces cost sinks, redundancy, and failures.
type TraceCard struct {
	CompressionTier  string           `json:"compression_tier,omitempty"`
	ScopeType        string           `json:"scope_type"`
	ScopeRef         string           `json:"scope_ref"`
	Model            string           `json:"model,omitempty"`
	TotalCostUSD     float64          `json:"total_cost_usd"`
	TotalTokens      int64            `json:"total_tokens"`
	DurationMs       int64            `json:"duration_ms"`
	LLMCallCount     int              `json:"llm_call_count"`
	ToolCallCount    int              `json:"tool_call_count"`
	ErrorSpanCount   int              `json:"error_span_count"`
	TopCostSpans       []CostSpan       `json:"top_cost_spans"`
	TopInputTokenSpans []CostSpan       `json:"top_input_token_spans,omitempty"`
	RedundantTools     []RedundantTool  `json:"redundant_tool_calls"`
	FailedSteps      []FailedStep     `json:"failed_steps"`
	SpanIndex        []SpanIndexEntry `json:"span_index,omitempty"`
	DrillDownHint    string           `json:"drill_down_hint,omitempty"`
	AuditSummary     map[string]any   `json:"audit_summary,omitempty"`
	Metrics          map[string]any   `json:"metrics,omitempty"`
}

type CostSpan struct {
	SpanID           string `json:"span_id"`
	Name             string `json:"name"`
	Kind             string `json:"kind,omitempty"`
	Tokens           int64  `json:"tokens"` // total tokens (input + output)
	PromptTokens     int64  `json:"prompt_tokens,omitempty"`
	CompletionTokens int64  `json:"completion_tokens,omitempty"`
	Duration         int64  `json:"duration_ms,omitempty"`
	Model            string `json:"model,omitempty"`
}

type RedundantTool struct {
	ToolName string `json:"tool_name"`
	Count    int    `json:"count"`
	Sample   string `json:"sample_args,omitempty"`
}

type FailedStep struct {
	SpanID string `json:"span_id"`
	Name   string `json:"name"`
	Error  string `json:"error"`
}

const traceCardTopSpans = 5
const traceCardMaxErrorLen = 120

// BuildTraceCard compacts a feature bundle + snapshot into an LLM-friendly card.
func BuildTraceCard(bundle *collector.FeatureBundle, snap Snapshot) TraceCard {
	card := TraceCard{
		Metrics: snap.MetricsMap(),
	}
	if bundle == nil {
		return card
	}
	if bundle.Scope.TraceID != "" {
		card.ScopeType = "trace"
		card.ScopeRef = bundle.Scope.TraceID
	} else if bundle.Scope.ThreadKey != "" {
		card.ScopeType = "thread"
		card.ScopeRef = bundle.Scope.ThreadKey
	} else if len(bundle.Traces) == 1 && strings.TrimSpace(bundle.Traces[0].TraceID) != "" {
		card.ScopeType = "trace"
		card.ScopeRef = bundle.Traces[0].TraceID
	} else if bundle.Scope.AgentID != "" {
		card.ScopeType = "agent"
		card.ScopeRef = bundle.Scope.AgentID
	} else if len(bundle.Traces) > 1 {
		card.ScopeType = "thread"
		if bundle.Traces[0].ThreadID != "" {
			card.ScopeRef = bundle.Traces[0].ThreadID
		}
	}
	card.TotalTokens = snap.TotalTokens
	card.TotalCostUSD = snap.TotalCost
	card.DurationMs = snap.DurationMs
	card.LLMCallCount = snap.LLMSpanCount
	card.ToolCallCount = snap.ToolCallCount
	card.ErrorSpanCount = snap.ErrorSpanCount

	if bundle.AuditSummary.ErrorEvents > 0 || len(bundle.AuditSummary.TopRiskFlags) > 0 {
		card.AuditSummary = map[string]any{
			"error_events":   bundle.AuditSummary.ErrorEvents,
			"loop_alerts":    bundle.AuditSummary.LoopAlerts,
			"top_risk_flags": bundle.AuditSummary.TopRiskFlags,
		}
	}

	for _, tr := range bundle.Traces {
		if tr.Model != "" && card.Model == "" {
			card.Model = tr.Model
		}
	}

	type ranked struct {
		sp collector.SpanRow
	}
	rankedSpans := make([]ranked, 0, len(bundle.Spans))
	for _, sp := range bundle.Spans {
		rankedSpans = append(rankedSpans, ranked{sp: sp})
	}
	sort.Slice(rankedSpans, func(i, j int) bool {
		return rankedSpans[i].sp.Tokens > rankedSpans[j].sp.Tokens
	})
	limit := traceCardTopSpans
	if len(rankedSpans) < limit {
		limit = len(rankedSpans)
	}
	for i := 0; i < limit; i++ {
		sp := rankedSpans[i].sp
		kind := strings.TrimSpace(sp.SemanticKind)
		if kind == "" {
			kind = inferKind(sp.Name)
		}
		card.TopCostSpans = append(card.TopCostSpans, costSpanFromRow(sp, kind))
	}

	inputRanked := make([]ranked, 0, len(bundle.Spans))
	for _, sp := range bundle.Spans {
		if sp.PromptTokens <= 0 {
			continue
		}
		kind := strings.TrimSpace(sp.SemanticKind)
		if kind == "" {
			kind = inferKind(sp.Name)
		}
		if kind != "LLM" {
			continue
		}
		inputRanked = append(inputRanked, ranked{sp: sp})
	}
	sort.Slice(inputRanked, func(i, j int) bool {
		return inputRanked[i].sp.PromptTokens > inputRanked[j].sp.PromptTokens
	})
	inputLimit := traceCardTopSpans
	if len(inputRanked) < inputLimit {
		inputLimit = len(inputRanked)
	}
	for i := 0; i < inputLimit; i++ {
		sp := inputRanked[i].sp
		kind := strings.TrimSpace(sp.SemanticKind)
		if kind == "" {
			kind = inferKind(sp.Name)
		}
		card.TopInputTokenSpans = append(card.TopInputTokenSpans, costSpanFromRow(sp, kind))
	}

	toolInputs := map[string][]string{}
	for _, sp := range bundle.Spans {
		kind := strings.ToUpper(strings.TrimSpace(sp.SemanticKind))
		if kind == "" {
			kind = inferKind(sp.Name)
		}
		if kind != "TOOL" {
			continue
		}
		name := strings.TrimSpace(sp.Name)
		if name == "" {
			name = "tool"
		}
		in := strings.TrimSpace(sp.InputSummary)
		if in != "" {
			toolInputs[name] = append(toolInputs[name], in)
		}
	}
	for name, inputs := range toolInputs {
		if len(inputs) < 2 {
			continue
		}
		dup := 0
		for i := 1; i < len(inputs); i++ {
			if jaccard(inputs[i-1], inputs[i]) > 0.85 {
				dup++
			}
		}
		if dup > 0 {
			sample := inputs[0]
			if len(sample) > 80 {
				sample = sample[:80] + "…"
			}
			card.RedundantTools = append(card.RedundantTools, RedundantTool{
				ToolName: name, Count: dup + 1, Sample: sample,
			})
		}
	}
	sort.Slice(card.RedundantTools, func(i, j int) bool {
		return card.RedundantTools[i].Count > card.RedundantTools[j].Count
	})

	for _, sp := range bundle.Spans {
		if strings.TrimSpace(sp.Error) == "" {
			continue
		}
		errMsg := sp.Error
		if len(errMsg) > traceCardMaxErrorLen {
			errMsg = errMsg[:traceCardMaxErrorLen] + "…"
		}
		card.FailedSteps = append(card.FailedSteps, FailedStep{
			SpanID: sp.SpanID, Name: sp.Name, Error: errMsg,
		})
		if len(card.FailedSteps) >= traceCardTopSpans {
			break
		}
	}
	spanCount := len(bundle.Spans)
	tier := PickTraceCardTier(spanCount, card)
	card = ApplyTraceCardTier(card, tier)
	if tier == TierSkeleton {
		card.SpanIndex = BuildSpanIndex(bundle)
	}
	if tier != TierFull {
		card.DrillDownHint = TraceCardDrillDownHint("", string(tier))
	}
	return card
}

func costSpanFromRow(sp collector.SpanRow, kind string) CostSpan {
	cs := CostSpan{
		SpanID: sp.SpanID, Name: sp.Name, Kind: kind,
		Tokens: sp.Tokens, Duration: sp.DurationMs, Model: sp.Model,
	}
	if sp.PromptTokens > 0 {
		cs.PromptTokens = sp.PromptTokens
	}
	if sp.CompletionTokens > 0 {
		cs.CompletionTokens = sp.CompletionTokens
	}
	return cs
}
