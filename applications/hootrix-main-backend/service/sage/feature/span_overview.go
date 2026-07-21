package feature

import (
	"math"
	"sort"
	"strconv"
	"strings"

	"hootrix-main-backend/service/sage/collector"
)

const (
	OverviewIOFloorCharLimit = 500
	overviewPromptOverhead   = 1500
	overviewSafetyFactor     = 0.5
)

// OverviewIOLimitLadder is largest → smallest per-field truncation limits (Opik parity).
var OverviewIOLimitLadder = []int{
	math.MaxInt,
	64_000,
	32_000,
	16_000,
	8_000,
	4_000,
	2_000,
	1_000,
	OverviewIOFloorCharLimit,
}

// ScopedOverview is the combined first-turn context for scoped Sage chat.
type ScopedOverview struct {
	TraceCard       TraceCard      `json:"trace_card"`
	SpanTree        SpanTreeView   `json:"span_tree"`
	OverviewMeta    OverviewMeta   `json:"overview_meta"`
}

type OverviewMeta struct {
	IOCharLimit     int  `json:"io_char_limit"`
	HasTruncations  bool `json:"has_truncations"`
	EstimatedTokens int  `json:"estimated_tokens,omitempty"`
}

type SpanTreeView struct {
	Scope  map[string]string `json:"scope,omitempty"`
	Traces []TraceOverview   `json:"traces,omitempty"`
	Spans  []SpanOverview    `json:"spans"`
}

type TraceOverview struct {
	TraceID     string `json:"trace_id"`
	ThreadID    string `json:"thread_id,omitempty"`
	DurationMs  int64  `json:"duration_ms,omitempty"`
	TotalTokens int64  `json:"total_tokens,omitempty"`
	HasError    bool   `json:"has_error"`
	Model       string `json:"model,omitempty"`
}

type SpanOverview struct {
	SpanID           string `json:"span_id"`
	TraceID          string `json:"trace_id"`
	ParentSpanID     string `json:"parent_span_id,omitempty"`
	Name             string `json:"name"`
	Kind             string `json:"kind,omitempty"`
	DurationMs       int64  `json:"duration_ms,omitempty"`
	Tokens           int64  `json:"tokens,omitempty"`
	PromptTokens     int64  `json:"prompt_tokens,omitempty"`
	CompletionTokens int64  `json:"completion_tokens,omitempty"`
	Model            string `json:"model,omitempty"`
	HasError         bool   `json:"has_error"`
	Error            string `json:"error,omitempty"`
	Input            string `json:"input,omitempty"`
	Output           string `json:"output,omitempty"`
}

// ComputeOverviewBudgetTokens derives inline overview budget from model context window.
func ComputeOverviewBudgetTokens(contextWindow int) int {
	if contextWindow <= 0 {
		contextWindow = 128_000
	}
	budget := int(float64(contextWindow)*overviewSafetyFactor) - overviewPromptOverhead
	if budget < OverviewIOFloorCharLimit {
		return OverviewIOFloorCharLimit
	}
	return budget
}

type sizedOverview struct {
	Limit           int
	Overview        ScopedOverview
	HasTruncations  bool
	EstimatedTokens int
}

// BuildBudgetAwareOverview builds trace_card + flat span_tree sized to model budget.
func BuildBudgetAwareOverview(bundle *collector.FeatureBundle, card TraceCard, budgetTokens int, locale string) sizedOverview {
	limit, tree, truncated := pickSpanTreeIOCharLimit(bundle, budgetTokens, locale)
	so := ScopedOverview{
		TraceCard: card,
		SpanTree:  tree,
	}
	so.OverviewMeta.IOCharLimit = limit
	so.OverviewMeta.HasTruncations = truncated || card.CompressionTier != string(TierFull)
	so.OverviewMeta.EstimatedTokens = EstimateTokens(so)
	return sizedOverview{
		Limit:           limit,
		Overview:        so,
		HasTruncations:  so.OverviewMeta.HasTruncations,
		EstimatedTokens: so.OverviewMeta.EstimatedTokens,
	}
}

func pickSpanTreeIOCharLimit(bundle *collector.FeatureBundle, budgetTokens int, locale string) (int, SpanTreeView, bool) {
	ladder := OverviewIOLimitLadder
	if budgetTokens <= 0 {
		floor := ladder[len(ladder)-1]
		tree, truncated := serializeSpanTree(bundle, floor, locale)
		return floor, tree, truncated
	}
	var lastTree SpanTreeView
	var lastTruncated bool
	for _, limit := range ladder {
		tree, truncated := serializeSpanTree(bundle, limit, locale)
		if EstimateTokens(tree) <= budgetTokens {
			return limit, tree, truncated
		}
		lastTree = tree
		lastTruncated = truncated
	}
	floor := ladder[len(ladder)-1]
	return floor, lastTree, lastTruncated
}

func serializeSpanTree(bundle *collector.FeatureBundle, ioCharLimit int, locale string) (SpanTreeView, bool) {
	if bundle == nil {
		return SpanTreeView{}, false
	}
	view := SpanTreeView{
		Scope: map[string]string{},
	}
	if bundle.Scope.TraceID != "" {
		view.Scope["trace_id"] = bundle.Scope.TraceID
	}
	if bundle.Scope.ThreadKey != "" {
		view.Scope["thread_key"] = bundle.Scope.ThreadKey
	}
	for _, tr := range bundle.Traces {
		view.Traces = append(view.Traces, TraceOverview{
			TraceID:     tr.TraceID,
			ThreadID:    tr.ThreadID,
			DurationMs:  tr.DurationMs,
			TotalTokens: tr.TotalTokens,
			HasError:    strings.TrimSpace(tr.ErrorInfo) != "",
			Model:       tr.Model,
		})
	}
	anyTruncated := false
	nodes := make([]SpanOverview, 0, len(bundle.Spans))
	for _, sp := range bundle.Spans {
		kind := strings.TrimSpace(sp.SemanticKind)
		if kind == "" {
			kind = inferKind(sp.Name)
		}
		inField := truncateOverviewField(sp.InputSummary, sp.SpanID, "input", ioCharLimit, locale)
		outField := truncateOverviewField(sp.OutputSummary, sp.SpanID, "output", ioCharLimit, locale)
		errField := truncateOverviewField(sp.Error, sp.SpanID, "error", ioCharLimit, locale)
		anyTruncated = anyTruncated || inField.truncated || outField.truncated || errField.truncated
		nodes = append(nodes, SpanOverview{
			SpanID:           sp.SpanID,
			TraceID:          sp.TraceID,
			ParentSpanID:     sp.ParentSpanID,
			Name:             sp.Name,
			Kind:             kind,
			DurationMs:       sp.DurationMs,
			Tokens:           sp.Tokens,
			PromptTokens:     sp.PromptTokens,
			CompletionTokens: sp.CompletionTokens,
			Model:            sp.Model,
			HasError:         strings.TrimSpace(sp.Error) != "",
			Error:            errField.value,
			Input:            inField.value,
			Output:           outField.value,
		})
	}
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].DurationMs != nodes[j].DurationMs {
			return nodes[i].DurationMs < nodes[j].DurationMs
		}
		return nodes[i].SpanID < nodes[j].SpanID
	})
	view.Spans = nodes
	return view, anyTruncated
}

type truncatedField struct {
	value     string
	truncated bool
}

func truncateOverviewField(value, spanID, field string, limit int, locale string) truncatedField {
	value = strings.TrimSpace(value)
	if value == "" {
		return truncatedField{}
	}
	if limit <= 0 || limit == math.MaxInt || len(value) <= limit {
		return truncatedField{value: value}
	}
	dropped := len(value) - limit
	suffix := overviewTruncationSuffix(dropped, spanID, field, locale)
	return truncatedField{value: value[:limit] + suffix, truncated: true}
}

func overviewTruncationSuffix(dropped int, spanID, field, locale string) string {
	_ = locale
	return " [TRUNCATED " + strconv.Itoa(dropped) + " chars — use read_span(span_ref=\"" + spanID + "\") for full " + field + "]"
}

// EstimateBundleTokens approximates raw trace payload size for agentic routing.
func EstimateBundleTokens(bundle *collector.FeatureBundle) int {
	if bundle == nil {
		return 0
	}
	return EstimateTokens(bundle)
}
