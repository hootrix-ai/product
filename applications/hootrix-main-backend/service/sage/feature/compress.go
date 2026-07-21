package feature

import (
	"fmt"
	"sort"
	"strings"

	"hootrix-main-backend/service/sage/collector"
)

// SpanBloat is one high-token span contributing disproportionately to trace cost.
type SpanBloat struct {
	SpanID   string  `json:"span_id"`
	Name     string  `json:"name"`
	Kind     string  `json:"kind"`
	Tokens   int64   `json:"tokens"`
	SharePct float64 `json:"share_pct"`
}

// CompressionDiagnosis trace-grounded prompt compression signals.
type CompressionDiagnosis struct {
	TopBloat           []SpanBloat `json:"top_bloat"`
	DominantKind       string      `json:"dominant_kind"`
	SuggestedStrategy  string      `json:"suggested_strategy"`
	NeedsContextTrim   bool        `json:"needs_context_trim"`
	TopSpanSharePct    float64     `json:"top_span_share_pct"`
}

const contextBloatShareThreshold = 35.0

// AnalyzeCompression finds which spans drive token bloat and suggests a strategy.
func AnalyzeCompression(bundle *collector.FeatureBundle, snap Snapshot) CompressionDiagnosis {
	diag := CompressionDiagnosis{}
	if bundle == nil || snap.TotalTokens <= 0 {
		return diag
	}
	type row struct {
		sp    collector.SpanRow
		kind  string
		share float64
	}
	var rows []row
	for _, sp := range bundle.Spans {
		if sp.Tokens <= 0 {
			continue
		}
		kind := strings.ToUpper(strings.TrimSpace(sp.SemanticKind))
		if kind == "" {
			kind = inferKind(sp.Name)
		}
		share := float64(sp.Tokens) / float64(snap.TotalTokens) * 100
		rows = append(rows, row{sp: sp, kind: kind, share: share})
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].sp.Tokens > rows[j].sp.Tokens
	})
	limit := 3
	if len(rows) < limit {
		limit = len(rows)
	}
	for i := 0; i < limit; i++ {
		r := rows[i]
		diag.TopBloat = append(diag.TopBloat, SpanBloat{
			SpanID: r.sp.SpanID, Name: r.sp.Name, Kind: r.kind,
			Tokens: r.sp.Tokens, SharePct: r.share,
		})
	}
	if len(diag.TopBloat) > 0 {
		diag.TopSpanSharePct = diag.TopBloat[0].SharePct
		diag.DominantKind = diag.TopBloat[0].Kind
		diag.NeedsContextTrim = diag.TopSpanSharePct >= contextBloatShareThreshold
		diag.SuggestedStrategy = strategyForKind(diag.DominantKind)
	}
	return diag
}

func strategyForKind(kind string) string {
	switch kind {
	case "TOOL":
		return "cap_tool_output"
	case "SKILL":
		return "cap_skill_output"
	case "LLM":
		return "trim_history"
	default:
		return "trim_history"
	}
}

// TraceUserText best-effort extraction of user-facing task text from spans.
func TraceUserText(bundle *collector.FeatureBundle) string {
	if bundle == nil {
		return ""
	}
	var parts []string
	for _, sp := range bundle.Spans {
		in := strings.TrimSpace(sp.InputSummary)
		if in == "" {
			continue
		}
		kind := strings.ToUpper(strings.TrimSpace(sp.SemanticKind))
		if kind == "" {
			kind = inferKind(sp.Name)
		}
		if kind == "LLM" || strings.Contains(strings.ToLower(sp.Name), "user") {
			parts = append(parts, in)
		}
	}
	if len(parts) == 0 && len(bundle.Traces) > 0 {
		return bundle.Traces[0].TraceID
	}
	combined := strings.Join(parts, " ")
	if len(combined) > 2000 {
		return combined[:2000]
	}
	return combined
}

// TopSkillFromHist returns the most-called skill name and count.
func TopSkillFromHist(hist map[string]int) (string, int) {
	topName := ""
	topCount := 0
	for name, count := range hist {
		if count > topCount {
			topName = name
			topCount = count
		}
	}
	return topName, topCount
}

// FormatBloatSummary returns a short human-readable bloat summary.
func FormatBloatSummary(d CompressionDiagnosis, zh bool) string {
	if len(d.TopBloat) == 0 {
		return ""
	}
	b := d.TopBloat[0]
	if zh {
		return fmt.Sprintf("Span %q（%s）占约 %.0f%% token（%d）", b.Name, b.Kind, b.SharePct, b.Tokens)
	}
	return fmt.Sprintf("Span %q (%s) uses ~%.0f%% of tokens (%d)", b.Name, b.Kind, b.SharePct, b.Tokens)
}
