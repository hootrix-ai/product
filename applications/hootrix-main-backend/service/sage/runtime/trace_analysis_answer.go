package runtime

import (
	"fmt"
	"sort"
	"strings"

	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/turn"
)

func traceCardHasData(card feature.TraceCard) bool {
	return card.TotalTokens > 0 ||
		card.LLMCallCount > 0 ||
		card.ToolCallCount > 0 ||
		card.DurationMs > 0 ||
		len(card.TopCostSpans) > 0
}

func shouldUseTraceOverviewAnswer(userMsg, intent string) bool {
	kind, id := extractScopeRefFromMessage(userMsg)
	if kind != ScopeRefTrace || id == "" {
		return false
	}
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "input_tokens", "read_span", "span", "daily_cost", "top_traces", "behavior_delta":
		return false
	}
	lower := strings.ToLower(strings.TrimSpace(userMsg))
	if turn.IsDeepAnalysisPhrase(lower) && !strings.Contains(lower, "分析") && !strings.Contains(lower, "analyze") {
		return false
	}
	return strings.Contains(lower, "分析") ||
		strings.Contains(lower, "analyze") ||
		strings.Contains(lower, "trace id") ||
		strings.Contains(lower, "trace_id")
}

func buildTraceNotFoundAnswer(traceID string, chatCtx ChatContext) string {
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
	if zh {
		return fmt.Sprintf(
			"## 结论\n\n未找到消息 `%s` 的可读数据。请确认该消息属于当前账号，或在 Observe 中打开后再提问。\n",
			traceID,
		)
	}
	return fmt.Sprintf(
		"## Conclusion\n\nNo readable data for message `%s`. Confirm it belongs to your account, or open it in Observe before asking Sage.\n",
		traceID,
	)
}

func buildTraceAnalysisAnswer(card feature.TraceCard, chatCtx ChatContext) (string, bool) {
	if !traceCardHasData(card) {
		return "", false
	}
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
	scopeLabel := userFacingScopeLabel(card, zh)
	duration := formatDurationMs(card.DurationMs)
	model := strings.TrimSpace(card.Model)
	if model == "" && len(card.TopCostSpans) > 0 {
		model = strings.TrimSpace(card.TopCostSpans[0].Model)
	}
	failedCount := len(card.FailedSteps)
	if failedCount == 0 && card.ErrorSpanCount > 0 {
		failedCount = card.ErrorSpanCount
	}

	var b strings.Builder
	if zh {
		b.WriteString("## 结论\n\n")
		b.WriteString(fmt.Sprintf(
			"%s 包含 **%d** 次 LLM 与 **%d** 次工具调用",
			scopeLabel, card.LLMCallCount, card.ToolCallCount,
		))
		if card.TotalTokens > 0 {
			b.WriteString(fmt.Sprintf("，总 Token **%s**", formatIntComma(card.TotalTokens)))
		}
		if duration != "" {
			b.WriteString(fmt.Sprintf("，总耗时 **%s**", duration))
		}
		if model != "" {
			b.WriteString(fmt.Sprintf("，模型 **%s**", model))
		}
		b.WriteString("。")
		if failedCount > 0 {
			b.WriteString(fmt.Sprintf(" 其中 **%d** 个步骤失败。", failedCount))
		} else {
			b.WriteString(" 各步骤均正常完成。")
		}
		b.WriteString("\n\n## 分析\n\n")
		b.WriteString(traceExecutionAnalysis(card, zh))
		if len(card.TopCostSpans) > 0 {
			b.WriteString("\n\n## 依据\n\n")
			b.WriteString("| 步骤 | 类型 | Token | 耗时 |\n| --- | --- | --- | --- |\n")
			for _, sp := range card.TopCostSpans {
				kind := strings.TrimSpace(sp.Kind)
				if kind == "" {
					kind = "—"
				}
				b.WriteString(fmt.Sprintf(
					"| %s | %s | %s | %s |\n",
					sp.Name, kind, formatIntComma(sp.Tokens), formatDurationMs(sp.Duration),
				))
			}
		}
	} else {
		b.WriteString("## Conclusion\n\n")
		b.WriteString(fmt.Sprintf(
			"%s includes **%d** LLM and **%d** tool call(s)",
			scopeLabel, card.LLMCallCount, card.ToolCallCount,
		))
		if card.TotalTokens > 0 {
			b.WriteString(fmt.Sprintf(", **%s** total tokens", formatIntComma(card.TotalTokens)))
		}
		if duration != "" {
			b.WriteString(fmt.Sprintf(", **%s** total duration", duration))
		}
		if model != "" {
			b.WriteString(fmt.Sprintf(", model **%s**", model))
		}
		b.WriteString(".")
		if failedCount > 0 {
			b.WriteString(fmt.Sprintf(" **%d** step(s) failed.", failedCount))
		} else {
			b.WriteString(" All steps completed normally.")
		}
		b.WriteString("\n\n## Analysis\n\n")
		b.WriteString(traceExecutionAnalysis(card, zh))
	}
	return strings.TrimSpace(b.String()), true
}

func traceExecutionAnalysis(card feature.TraceCard, zh bool) string {
	var parts []string
	if card.LLMCallCount == 1 && card.ToolCallCount > 0 {
		if zh {
			parts = append(parts, "执行模式为 **单轮 LLM + 多工具链**：模型先规划，再依次调用工具完成子任务。")
		} else {
			parts = append(parts, "Pattern: **single LLM pass + tool chain** — the model plans once, then invokes tools sequentially.")
		}
	}
	if card.TotalTokens > 0 && len(card.TopCostSpans) > 0 && card.TopCostSpans[0].Tokens > 0 {
		top := card.TopCostSpans[0]
		pct := float64(top.Tokens) * 100 / float64(card.TotalTokens)
		if pct >= 50 {
			if zh {
				parts = append(parts, fmt.Sprintf(
					"**Token 主要集中在 `%s` 步骤**（约 %.0f%%），说明成本/上下文压力主要来自 LLM 推理而非工具本身。",
					top.Name, pct,
				))
			} else {
				parts = append(parts, fmt.Sprintf(
					"**Tokens concentrate in `%s`** (~%.0f%%), so cost/context pressure comes mainly from LLM reasoning.",
					top.Name, pct,
				))
			}
		}
	}
	if slow := slowestCostSpan(card.TopCostSpans); slow != nil && slow.Duration > 0 {
		if zh {
			parts = append(parts, fmt.Sprintf(
				"**耗时最长的是 `%s` 步骤**（%s）；若用户感知延迟，应优先查看该步骤的输入/输出与外部依赖。",
				slow.Name, formatDurationMs(slow.Duration),
			))
		} else {
			parts = append(parts, fmt.Sprintf(
				"**Slowest step: `%s`** (%s); inspect its I/O and external dependencies first when latency is reported.",
				slow.Name, formatDurationMs(slow.Duration),
			))
		}
	}
	if len(card.RedundantTools) > 0 {
		if zh {
			parts = append(parts, "存在 **重复工具调用** 迹象，可考虑合并查询或减少往返。")
		} else {
			parts = append(parts, "**Redundant tool calls** detected — consider batching or deduplicating requests.")
		}
	}
	if len(parts) == 0 {
		if zh {
			return "整体执行结构清晰，未发现明显异常模式。"
		}
		return "Execution structure looks straightforward with no obvious anomaly."
	}
	return strings.Join(parts, " ")
}

func slowestCostSpan(spans []feature.CostSpan) *feature.CostSpan {
	if len(spans) == 0 {
		return nil
	}
	sorted := append([]feature.CostSpan(nil), spans...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Duration > sorted[j].Duration
	})
	return &sorted[0]
}

func formatDurationMs(ms int64) string {
	if ms <= 0 {
		return ""
	}
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	sec := float64(ms) / 1000
	if sec < 60 {
		return fmt.Sprintf("%.1fs", sec)
	}
	return fmt.Sprintf("%.1fm", sec/60)
}

func formatIntComma(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var out strings.Builder
	start := len(s) % 3
	if start > 0 {
		out.WriteString(s[:start])
		if len(s) > start {
			out.WriteByte(',')
		}
	}
	for i := start; i < len(s); i += 3 {
		if i > start {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}
