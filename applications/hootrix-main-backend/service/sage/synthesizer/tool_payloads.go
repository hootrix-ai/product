package synthesizer

import (
	"encoding/json"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/stream"
)

// SynthesizeInput carries everything needed to produce a user-facing answer from tool data.
type SynthesizeInput struct {
	Locale      string
	UserMessage string
	Memory      MemorySnapshot
	Meta        *stream.Meta
	Scaffold    EvidenceReport
}

type toolFact struct {
	Source    string
	Reference string
	Detail    string
}

func collectToolFacts(meta *stream.Meta, locale string) []toolFact {
	if meta == nil {
		return nil
	}
	stepLabel := map[string]string{}
	for _, step := range meta.Steps {
		if step.Label != "" {
			stepLabel[step.ID] = step.Label
		}
	}
	out := make([]toolFact, 0, len(meta.Reasoning))
	for _, r := range meta.Reasoning {
		if strings.TrimSpace(r.Content) == "" || (r.Tool == "" && r.Render == "") {
			continue
		}
		ref := stepLabel[r.ID]
		if ref == "" {
			ref = userFacingToolReference(r.Tool, locale)
		}
		detail := humanizeToolPayload(r.Tool, r.Content, locale)
		if detail == "" {
			continue
		}
		out = append(out, toolFact{
			Source:    userFacingSourceKind(r.Tool, locale),
			Reference: ref,
			Detail:    detail,
		})
	}
	return out
}

func userFacingSourceKind(tool, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	switch strings.ToLower(strings.TrimSpace(tool)) {
	case "top_traces", "daily_cost", "behavior_delta", "find_traces_by_metadata":
		if zh {
			return "Workspace 统计"
		}
		return "Workspace metrics"
	case "get_error_summary", "get_latency_stats", "read_span", "scan", "search":
		if zh {
			return "Trace 数据"
		}
		return "Trace data"
	default:
		if zh {
			return "观测数据"
		}
		return "Observability"
	}
}

func userFacingToolReference(tool, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	switch strings.ToLower(strings.TrimSpace(tool)) {
	case "top_traces":
		if zh {
			return "Token 最高的 Trace"
		}
		return "Top traces by token"
	case "daily_cost":
		if zh {
			return "近七日 Token 花费"
		}
		return "7-day token spend"
	case "behavior_delta":
		if zh {
			return "指标变化"
		}
		return "Metric changes"
	case "get_error_summary":
		if zh {
			return "错误汇总"
		}
		return "Error summary"
	case "get_latency_stats":
		if zh {
			return "延迟分布"
		}
		return "Latency distribution"
	default:
		if zh {
			return "相关数据"
		}
		return "Related data"
	}
}

func humanizeToolPayload(tool, content, locale string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return ""
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(content), &payload); err != nil {
		return truncate(stripJSONNoise(content), 200)
	}
	switch strings.ToLower(strings.TrimSpace(tool)) {
	case "top_traces":
		return humanizeTopTraces(payload, locale)
	case "behavior_delta":
		return humanizeBehaviorDelta(payload, locale)
	case "daily_cost":
		return humanizeDailyCost(payload, locale)
	case "get_error_summary":
		return humanizeErrorSummary(payload, locale)
	case "get_latency_stats":
		return humanizeLatencyStats(payload, locale)
	default:
		return humanizeGenericPayload(payload, locale)
	}
}

func humanizeTopTraces(payload map[string]any, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	rows, _ := payload["rows"].([]any)
	if len(rows) == 0 {
		if zh {
			return "暂无 Trace 记录"
		}
		return "No traces"
	}
	var total int
	for _, raw := range rows {
		if row, ok := raw.(map[string]any); ok {
			total += intFromPayload(row["total_tokens"])
		}
	}
	if zh {
		return fmt.Sprintf("共 %d 条 Trace，合计 Token 约 %s", len(rows), formatTokenCount(total))
	}
	return fmt.Sprintf("%d traces, ~%s tokens total", len(rows), formatTokenCount(total))
}

func humanizeBehaviorDelta(payload map[string]any, locale string) string {
	delta, ok := payload["delta"].(map[string]any)
	if !ok || len(delta) == 0 {
		return humanizeGenericPayload(payload, locale)
	}
	prevMap, _ := payload["previous"].(map[string]any)
	currMap, _ := payload["current"].(map[string]any)
	zh := locale == "zh-CN" || locale == "zh"
	var parts []string
	for k, v := range delta {
		prev := intFromPayload(prevMap[k])
		curr := intFromPayload(currMap[k])
		label := metricHumanLabel(k, locale)
		if zh {
			parts = append(parts, fmt.Sprintf("%s从 %d 变为 %d", label, prev, curr))
		} else {
			parts = append(parts, fmt.Sprintf("%s: %d → %d", label, prev, curr))
		}
		_ = intFromPayload(v)
	}
	return strings.Join(parts, "；")
}

func humanizeDailyCost(payload map[string]any, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	total := intFromPayload(payload["total_tokens"])
	days, _ := payload["tokens_by_day"].([]any)
	if zh {
		return fmt.Sprintf("近 %d 天 Token 合计 %s", len(days), formatTokenCount(total))
	}
	return fmt.Sprintf("%d-day tokens: %s", len(days), formatTokenCount(total))
}

func humanizeErrorSummary(payload map[string]any, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	failed := intFromPayload(payload["failed_traces"])
	if failed == 0 {
		failed = intFromPayload(payload["failed_trace_count"])
	}
	top, _ := payload["top_errors"].([]any)
	if len(top) == 0 {
		if alt, ok := payload["top_error_messages"].([]any); ok {
			top = alt
		}
	}
	if failed == 0 && len(top) == 0 {
		if stats, ok := payload["trace_stats"].(map[string]any); ok {
			spanCount := intFromPayload(stats["span_count"])
			if spanCount > 0 {
				llm := intFromPayload(stats["llm_calls"])
				tool := intFromPayload(stats["tool_calls"])
				tokens := intFromPayload(stats["total_tokens"])
				if zh {
					return fmt.Sprintf(
						"该 Trace 执行正常：共 %d 步，LLM %d 次、Tool %d 次，Token %s",
						spanCount, llm, tool, formatTokenCount(tokens),
					)
				}
				return fmt.Sprintf(
					"This trace completed normally: %d steps, %d LLM / %d tool call(s), %s tokens",
					spanCount, llm, tool, formatTokenCount(tokens),
				)
			}
		}
		if zh {
			return "未发现失败 Trace 或集中错误"
		}
		return "No failed traces or error cluster"
	}
	parts := []string{}
	if failed > 0 {
		if zh {
			parts = append(parts, fmt.Sprintf("%d 条失败 Trace", failed))
		} else {
			parts = append(parts, fmt.Sprintf("%d failed traces", failed))
		}
	}
	if len(top) > 0 {
		if row, ok := top[0].(map[string]any); ok {
			msg, _ := row["message"].(string)
			if msg == "" {
				msg, _ = row["error"].(string)
			}
			if msg != "" {
				if zh {
					parts = append(parts, "主要错误："+truncate(msg, 80))
				} else {
					parts = append(parts, "top error: "+truncate(msg, 80))
				}
			}
		}
	}
	return strings.Join(parts, "；")
}

func humanizeLatencyStats(payload map[string]any, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	p95 := intFromPayload(payload["p95_ms"])
	if p95 == 0 {
		if zh {
			return "延迟样本不足，暂无法判断性能瓶颈"
		}
		return "Insufficient latency samples"
	}
	if zh {
		return fmt.Sprintf("P95 延迟约 %dms", p95)
	}
	return fmt.Sprintf("P95 latency ~%dms", p95)
}

func humanizeGenericPayload(payload map[string]any, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if msg, ok := payload["message"].(string); ok && msg != "" {
		return truncate(msg, 160)
	}
	if zh {
		return "包含观测字段"
	}
	return "Contains observability fields"
}

func intFromPayload(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return 0
	}
}

func stripJSONNoise(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
		return ""
	}
	return s
}

const (
	toolPayloadMaxPerBlock = 2400
	toolPayloadMaxTotal    = 12000
)

// ToolPayloadsSummary serializes tool result payloads for Evidence Builder prompts.
func ToolPayloadsSummary(meta *stream.Meta) string {
	if meta == nil || len(meta.Reasoning) == 0 {
		return ""
	}
	var b strings.Builder
	total := 0
	for _, r := range meta.Reasoning {
		if strings.TrimSpace(r.Content) == "" {
			continue
		}
		if r.Tool == "" && r.Render == "" {
			continue
		}
		title := strings.TrimSpace(r.Title)
		if title == "" {
			title = r.Tool
		}
		if title == "" {
			title = r.ID
		}
		body := truncate(strings.TrimSpace(r.Content), toolPayloadMaxPerBlock)
		if body == "" {
			continue
		}
		chunk := fmt.Sprintf("### %s (%s)\n%s\n", title, r.Tool, body)
		if total+len(chunk) > toolPayloadMaxTotal {
			b.WriteString("…（工具结果已截断）\n")
			break
		}
		b.WriteString(chunk)
		total += len(chunk)
	}
	return strings.TrimSpace(b.String())
}

func evidenceKindForTool(tool string) string {
	switch strings.ToLower(strings.TrimSpace(tool)) {
	case "top_traces", "daily_cost", "behavior_delta", "find_traces_by_metadata":
		return "workspace"
	case "read_span", "scan", "search", "get_trace_card":
		return "trace"
	case "get_error_summary", "get_latency_stats":
		return "trace"
	default:
		if tool != "" {
			return "tool"
		}
		return "trace"
	}
}

func isToolStepDetail(detail string) bool {
	detail = strings.TrimSpace(detail)
	return strings.HasPrefix(detail, "done (") || strings.HasPrefix(detail, "failed (") ||
		strings.HasPrefix(detail, "running (")
}
