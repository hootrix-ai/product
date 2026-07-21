package feature

import (
	"strings"

	"hootrix-main-backend/service/sage/collector"
)

const spanDetailMaxFieldLen = 2048

// SpanDetail is an expanded single-span view for agentic drill-down.
type SpanDetail struct {
	SpanID           string `json:"span_id"`
	TraceID          string `json:"trace_id"`
	ParentSpanID     string `json:"parent_span_id,omitempty"`
	Name             string `json:"name"`
	SemanticKind     string `json:"semantic_kind,omitempty"`
	Model            string `json:"model,omitempty"`
	Tokens           int64  `json:"tokens"`
	PromptTokens     int64  `json:"prompt_tokens,omitempty"`
	CompletionTokens int64  `json:"completion_tokens,omitempty"`
	DurationMs       int64  `json:"duration_ms,omitempty"`
	Error            string `json:"error,omitempty"`
	InputSummary     string `json:"input_summary,omitempty"`
	OutputSummary    string `json:"output_summary,omitempty"`
}

// SpanIndexEntry is a lightweight span pointer for SKELETON trace cards.
type SpanIndexEntry struct {
	SpanID string `json:"span_id"`
	Name   string `json:"name"`
	Kind   string `json:"kind,omitempty"`
	Tokens int64  `json:"tokens,omitempty"`
}

const spanIndexMaxEntries = 25

// BuildSpanIndex lists spans for drill-down hints on compressed cards.
func BuildSpanIndex(bundle *collector.FeatureBundle) []SpanIndexEntry {
	if bundle == nil || len(bundle.Spans) == 0 {
		return nil
	}
	limit := len(bundle.Spans)
	if limit > spanIndexMaxEntries {
		limit = spanIndexMaxEntries
	}
	out := make([]SpanIndexEntry, 0, limit)
	for i := 0; i < limit; i++ {
		sp := bundle.Spans[i]
		kind := strings.TrimSpace(sp.SemanticKind)
		if kind == "" {
			kind = inferKind(sp.Name)
		}
		out = append(out, SpanIndexEntry{
			SpanID: sp.SpanID,
			Name:   sp.Name,
			Kind:   kind,
			Tokens: sp.Tokens,
		})
	}
	return out
}

// FindSpanInBundle resolves a span by id, exact name, or id suffix.
func FindSpanInBundle(bundle *collector.FeatureBundle, ref string) (*SpanDetail, bool) {
	if bundle == nil {
		return nil, false
	}
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, false
	}
	refLower := strings.ToLower(ref)

	var suffixMatch *collector.SpanRow
	for i := range bundle.Spans {
		sp := &bundle.Spans[i]
		if strings.EqualFold(sp.SpanID, ref) || strings.EqualFold(sp.Name, ref) {
			return expandSpanRow(sp), true
		}
		if len(refLower) >= 6 && strings.HasSuffix(strings.ToLower(sp.SpanID), refLower) {
			suffixMatch = sp
		}
	}
	if suffixMatch != nil {
		return expandSpanRow(suffixMatch), true
	}
	return nil, false
}

// ExpandSpanForAgent returns span detail with actionable truncation hints for the agent loop.
func ExpandSpanForAgent(sp *collector.SpanRow, locale string) *SpanDetail {
	kind := strings.TrimSpace(sp.SemanticKind)
	if kind == "" {
		kind = inferKind(sp.Name)
	}
	return &SpanDetail{
		SpanID:           sp.SpanID,
		TraceID:          sp.TraceID,
		ParentSpanID:     sp.ParentSpanID,
		Name:             sp.Name,
		SemanticKind:     kind,
		Model:            sp.Model,
		Tokens:           sp.Tokens,
		PromptTokens:     sp.PromptTokens,
		CompletionTokens: sp.CompletionTokens,
		DurationMs:       sp.DurationMs,
		Error:            truncateSpanFieldWithHint(sp.Error, sp.SpanID, "error", locale),
		InputSummary:     truncateSpanFieldWithHint(sp.InputSummary, sp.SpanID, "input", locale),
		OutputSummary:    truncateSpanFieldWithHint(sp.OutputSummary, sp.SpanID, "output", locale),
	}
}

func expandSpanRow(sp *collector.SpanRow) *SpanDetail {
	kind := strings.TrimSpace(sp.SemanticKind)
	if kind == "" {
		kind = inferKind(sp.Name)
	}
	return &SpanDetail{
		SpanID:           sp.SpanID,
		TraceID:          sp.TraceID,
		ParentSpanID:     sp.ParentSpanID,
		Name:             sp.Name,
		SemanticKind:     kind,
		Model:            sp.Model,
		Tokens:           sp.Tokens,
		PromptTokens:     sp.PromptTokens,
		CompletionTokens: sp.CompletionTokens,
		DurationMs:       sp.DurationMs,
		Error:            truncateSpanField(sp.Error),
		InputSummary:     truncateSpanField(sp.InputSummary),
		OutputSummary:    truncateSpanField(sp.OutputSummary),
	}
}

func truncateSpanField(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= spanDetailMaxFieldLen {
		return s
	}
	return s[:spanDetailMaxFieldLen] + "…"
}

// TruncationMarkerPrefix marks fields shortened for LLM context; agents should drill in via read_span.
const TruncationMarkerPrefix = "[TRUNCATED"

func truncateSpanFieldWithHint(s, spanID, field, locale string) string {
	s = strings.TrimSpace(s)
	if len(s) <= spanDetailMaxFieldLen {
		return s
	}
	return s[:spanDetailMaxFieldLen] + "… " + spanFieldTruncationSuffix(spanID, field, locale)
}

func spanFieldTruncationSuffix(spanID, field, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return TruncationMarkerPrefix + " — use read_span(span_ref=\"" + spanID + "\") for full " + field + "]"
	}
	return TruncationMarkerPrefix + " — use read_span(span_ref=\"" + spanID + "\") for full " + field + "]"
}

// SpanDetailHasTruncation reports whether any field carries a truncation marker.
func SpanDetailHasTruncation(d *SpanDetail) bool {
	if d == nil {
		return false
	}
	for _, s := range []string{d.InputSummary, d.OutputSummary, d.Error} {
		if strings.Contains(s, TruncationMarkerPrefix) {
			return true
		}
	}
	return false
}

func TraceCardDrillDownHint(locale, tier string) string {
	if tier == "" || tier == string(TierFull) {
		return ""
	}
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "Trace 摘要已压缩（" + tier + "）。可用 /span <span_id> 或询问「展开 span …」获取完整 input/output。"
	}
	return "Trace card is compressed (" + tier + "). Use /span <span_id> or ask to read a specific span for full input/output."
}
