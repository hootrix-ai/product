package runtime

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"hootrix-main-backend/service/sage/collector"
)

func (a *Agent) fetchFeatureBundle(ctx context.Context, chatCtx ChatContext, days int) (*collector.FeatureBundle, error) {
	if a.col == nil {
		return nil, fmt.Errorf("collector not configured")
	}
	q := url.Values{}
	if chatCtx.TraceID != "" {
		q.Set("trace_id", chatCtx.TraceID)
	}
	if chatCtx.ThreadKey != "" {
		q.Set("thread_key", chatCtx.ThreadKey)
	}
	if agentID := scopedAgentID(chatCtx); agentID != "" {
		q.Set("agent_id", agentID)
	}
	if days > 0 {
		until := time.Now().UnixMilli()
		since := until - int64(days)*24*3600*1000
		q.Set("since_ms", strconv.FormatInt(since, 10))
		q.Set("until_ms", strconv.FormatInt(until, 10))
	}
	return a.col.FeatureBundle(ctx, chatCtx.OwnerUserID, q)
}

func (a *Agent) toolExecFindTracesByMetadata(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, args map[string]any) toolOutcome {
	if a.col == nil {
		return toolOutcome{Err: fmt.Errorf("collector not configured")}
	}
	key := strArg(args, "metadata_key", "")
	value := strArg(args, "metadata_value", "")
	if key == "" || value == "" {
		return toolOutcome{Err: fmt.Errorf("metadata_key and metadata_value required")}
	}
	stepID := "find_traces_by_metadata"
	_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "running", "tool")
	limit := intArg(args, "limit", 10)
	rows, err := a.col.FindTracesByMetadata(ctx, chatCtx.OwnerUserID, key, value, limit)
	if err != nil {
		_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "failed", "tool")
		return toolOutcome{Err: err}
	}
	outRows := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		outRows = append(outRows, map[string]any{
			"trace_id":      r.TraceID,
			"thread_id":     r.ThreadID,
			"total_tokens":  r.TotalTokens,
			"total_cost":    r.TotalCost,
			"duration_ms":   r.DurationMs,
			"error_info":    r.ErrorInfo,
			"model":         r.Model,
			"metadata_json": r.MetadataJSON,
		})
	}
	out := map[string]any{
		"metadata_key":   key,
		"metadata_value": value,
		"count":          len(outRows),
		"rows":           outRows,
	}
	_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "done", "tool")
	_ = emitToolResult(onEvent, meta, stepID, "find_traces_by_metadata", "table", out)
	return toolOutcome{Result: out, Render: "table", StepID: stepID}
}

func (a *Agent) toolExecErrorSummary(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, args map[string]any) toolOutcome {
	stepID := "get_error_summary"
	_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "running", "tool")
	days := intArg(args, "days", 7)
	bundle, err := a.fetchFeatureBundle(ctx, chatCtx, days)
	if err != nil {
		_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "failed", "tool")
		return toolOutcome{Err: err}
	}
	out := buildErrorSummary(bundle, days)
	_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "done", "tool")
	_ = emitToolResult(onEvent, meta, stepID, "get_error_summary", "table", out)
	return toolOutcome{Result: out, Render: "table", StepID: stepID}
}

func (a *Agent) toolExecLatencyStats(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, args map[string]any) toolOutcome {
	stepID := "get_latency_stats"
	_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "running", "tool")
	days := intArg(args, "days", 7)
	limit := intArg(args, "limit", 10)
	bundle, err := a.fetchFeatureBundle(ctx, chatCtx, days)
	if err != nil {
		_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "failed", "tool")
		return toolOutcome{Err: err}
	}
	out := buildLatencyStats(bundle, days, limit)
	_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "done", "tool")
	_ = emitToolResult(onEvent, meta, stepID, "get_latency_stats", "table", out)
	return toolOutcome{Result: out, Render: "table", StepID: stepID}
}

func buildErrorSummary(bundle *collector.FeatureBundle, days int) map[string]any {
	out := map[string]any{
		"window_days": days,
	}
	if bundle == nil {
		out["error"] = "no data"
		return out
	}
	errorHist := map[string]int{}
	failedSpans := make([]map[string]any, 0, 10)
	failedSpanCount := 0
	for _, sp := range bundle.Spans {
		if strings.TrimSpace(sp.Error) == "" {
			continue
		}
		failedSpanCount++
		msg := truncateErrorMsg(sp.Error, 200)
		errorHist[msg]++
		if len(failedSpans) < 10 {
			failedSpans = append(failedSpans, map[string]any{
				"span_id":  sp.SpanID,
				"trace_id": sp.TraceID,
				"name":     sp.Name,
				"error":    msg,
			})
		}
	}
	failedTraceCount := 0
	traceErrors := make([]map[string]any, 0, 5)
	for _, tr := range bundle.Traces {
		if strings.TrimSpace(tr.ErrorInfo) == "" {
			continue
		}
		failedTraceCount++
		if len(traceErrors) < 5 {
			traceErrors = append(traceErrors, map[string]any{
				"trace_id":   tr.TraceID,
				"error_info": truncateErrorMsg(tr.ErrorInfo, 300),
			})
		}
	}
	out["audit_summary"] = map[string]any{
		"error_events":   bundle.AuditSummary.ErrorEvents,
		"loop_alerts":    bundle.AuditSummary.LoopAlerts,
		"top_risk_flags": bundle.AuditSummary.TopRiskFlags,
	}
	out["failed_trace_count"] = failedTraceCount
	out["failed_span_count"] = failedSpanCount
	out["top_error_messages"] = topErrorMessages(errorHist, 5)
	out["failed_traces"] = failedTraceCount
	out["top_errors"] = aliasTopErrors(out["top_error_messages"])
	out["failed_spans"] = failedSpans
	out["trace_errors"] = traceErrors
	if stats := buildTraceStatsSummary(bundle); stats != nil {
		out["trace_stats"] = stats
	}
	if bundle.Scope.TraceID != "" || bundle.Scope.ThreadKey != "" || bundle.Scope.AgentID != "" {
		out["scope"] = map[string]any{
			"trace_id":   bundle.Scope.TraceID,
			"thread_key": bundle.Scope.ThreadKey,
			"agent_id":   bundle.Scope.AgentID,
		}
	}
	return out
}

func buildLatencyStats(bundle *collector.FeatureBundle, days, limit int) map[string]any {
	out := map[string]any{
		"window_days": days,
	}
	if bundle == nil {
		out["error"] = "no data"
		return out
	}
	if limit <= 0 {
		limit = 10
	}
	type spanEntry struct {
		SpanID     string
		TraceID    string
		Name       string
		Kind       string
		DurationMs int64
	}
	var durations []int64
	var entries []spanEntry
	toolDurations := map[string][]int64{}

	for _, sp := range bundle.Spans {
		if sp.DurationMs <= 0 {
			continue
		}
		durations = append(durations, sp.DurationMs)
		entries = append(entries, spanEntry{
			SpanID: sp.SpanID, TraceID: sp.TraceID, Name: sp.Name,
			Kind: sp.SemanticKind, DurationMs: sp.DurationMs,
		})
		kind := strings.ToUpper(strings.TrimSpace(sp.SemanticKind))
		if kind == "TOOL" && sp.Name != "" {
			toolDurations[sp.Name] = append(toolDurations[sp.Name], sp.DurationMs)
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].DurationMs > entries[j].DurationMs
	})
	slowestSpans := make([]map[string]any, 0, limit)
	for i := 0; i < len(entries) && i < limit; i++ {
		e := entries[i]
		slowestSpans = append(slowestSpans, map[string]any{
			"span_id": e.SpanID, "trace_id": e.TraceID, "name": e.Name,
			"semantic_kind": e.Kind, "duration_ms": e.DurationMs,
		})
	}

	type toolStat struct {
		Name   string
		Calls  int
		MaxMs  int64
		AvgMs  int64
	}
	toolStats := make([]toolStat, 0, len(toolDurations))
	for name, ds := range toolDurations {
		var sum int64
		var max int64
		for _, d := range ds {
			sum += d
			if d > max {
				max = d
			}
		}
		toolStats = append(toolStats, toolStat{
			Name: name, Calls: len(ds), MaxMs: max, AvgMs: sum / int64(len(ds)),
		})
	}
	sort.Slice(toolStats, func(i, j int) bool {
		if toolStats[i].MaxMs == toolStats[j].MaxMs {
			return toolStats[i].AvgMs > toolStats[j].AvgMs
		}
		return toolStats[i].MaxMs > toolStats[j].MaxMs
	})
	slowestTools := make([]map[string]any, 0, limit)
	for i := 0; i < len(toolStats) && i < limit; i++ {
		ts := toolStats[i]
		slowestTools = append(slowestTools, map[string]any{
			"name": ts.Name, "calls": ts.Calls, "max_ms": ts.MaxMs, "avg_ms": ts.AvgMs,
		})
	}

	sorted := append([]int64(nil), durations...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	out["span_count"] = len(sorted)
	out["p50_ms"] = percentile(sorted, 0.5)
	out["p95_ms"] = percentile(sorted, 0.95)
	out["slowest_spans"] = slowestSpans
	out["slowest_tools"] = slowestTools
	if bundle.Scope.TraceID != "" || bundle.Scope.ThreadKey != "" || bundle.Scope.AgentID != "" {
		out["scope"] = map[string]any{
			"trace_id":   bundle.Scope.TraceID,
			"thread_key": bundle.Scope.ThreadKey,
			"agent_id":   bundle.Scope.AgentID,
		}
	}
	return out
}

func percentile(sorted []int64, p float64) int64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p)
	if idx < 0 {
		idx = 0
	}
	return sorted[idx]
}

func topErrorMessages(hist map[string]int, limit int) []map[string]any {
	type pair struct {
		msg   string
		count int
	}
	pairs := make([]pair, 0, len(hist))
	for msg, count := range hist {
		pairs = append(pairs, pair{msg, count})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count == pairs[j].count {
			return pairs[i].msg < pairs[j].msg
		}
		return pairs[i].count > pairs[j].count
	})
	if limit <= 0 {
		limit = 5
	}
	out := make([]map[string]any, 0, limit)
	for i := 0; i < len(pairs) && i < limit; i++ {
		out = append(out, map[string]any{"message": pairs[i].msg, "count": pairs[i].count})
	}
	return out
}

func aliasTopErrors(raw any) []map[string]any {
	src, ok := raw.([]map[string]any)
	if !ok || len(src) == 0 {
		return []map[string]any{}
	}
	out := make([]map[string]any, 0, len(src))
	for _, row := range src {
		msg, _ := row["message"].(string)
		out = append(out, map[string]any{
			"message": msg,
			"error":   msg,
			"count":   row["count"],
		})
	}
	return out
}

func buildTraceStatsSummary(bundle *collector.FeatureBundle) map[string]any {
	if bundle == nil || len(bundle.Spans) == 0 {
		return nil
	}
	scoped := strings.TrimSpace(bundle.Scope.TraceID) != "" ||
		strings.TrimSpace(bundle.Scope.ThreadKey) != "" ||
		strings.TrimSpace(bundle.Scope.AgentID) != ""
	if !scoped && len(bundle.Traces) != 1 {
		return nil
	}
	llm, tool, other := 0, 0, 0
	var totalTokens int64
	for _, sp := range bundle.Spans {
		kind := strings.ToUpper(strings.TrimSpace(sp.SemanticKind))
		switch kind {
		case "LLM":
			llm++
		case "TOOL":
			tool++
		default:
			other++
		}
		totalTokens += sp.Tokens
	}
	return map[string]any{
		"span_count":   len(bundle.Spans),
		"llm_calls":    llm,
		"tool_calls":   tool,
		"other_spans":  other,
		"total_tokens": totalTokens,
	}
}

func truncateErrorMsg(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	if maxRunes <= 0 || len(s) <= maxRunes {
		return s
	}
	return s[:maxRunes] + "…"
}
