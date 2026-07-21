package runtime

import (
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/turn"
)

// buildInputTokenRankingAnswer renders a deterministic answer from trace_card metrics.
func buildInputTokenRankingAnswer(card feature.TraceCard, chatCtx ChatContext) (string, bool) {
	if len(card.TopInputTokenSpans) == 0 {
		return "", false
	}
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
	totalPrompt := int64(0)
	if card.Metrics != nil {
		if v, ok := card.Metrics["total_prompt_tokens"]; ok {
			switch n := v.(type) {
			case int:
				totalPrompt = int64(n)
			case int64:
				totalPrompt = n
			case float64:
				totalPrompt = int64(n)
			}
		}
	}
	if totalPrompt <= 0 {
		for _, sp := range card.TopInputTokenSpans {
			totalPrompt += sp.PromptTokens
		}
	}

	top := card.TopInputTokenSpans[0]
	scopeLabel := formatScopeLabel(card, zh)

	var b strings.Builder
	if zh {
		b.WriteString("## 结论\n\n")
		b.WriteString(fmt.Sprintf(
			"在%s内，**input token（prompt_tokens）最高**的 LLM span 是 **%s**（span_id: `%s`），prompt_tokens 为 **%d**",
			scopeLabel, top.Name, top.SpanID, top.PromptTokens,
		))
		if totalPrompt > 0 && top.PromptTokens > 0 {
			pct := float64(top.PromptTokens) * 100 / float64(totalPrompt)
			b.WriteString(fmt.Sprintf("，约占该 scope LLM input 合计的 **%.1f%%**", pct))
		}
		b.WriteString("。\n\n")
		b.WriteString("## 依据\n\n")
		b.WriteString("| 排名 | Span 名称 | Span ID | Input tokens | Output tokens | 总 tokens |\n")
		b.WriteString("| --- | --- | --- | --- | --- | --- |\n")
		for i, sp := range card.TopInputTokenSpans {
			b.WriteString(fmt.Sprintf(
				"| %d | %s | `%s` | %d | %d | %d |\n",
				i+1, sp.Name, sp.SpanID, sp.PromptTokens, sp.CompletionTokens, sp.Tokens,
			))
		}
		b.WriteString("\n数据来源：`trace_card.top_input_token_spans`（仅含 LLM span 的 prompt_tokens；`tokens` 列为 input+output 总量）。\n")
		b.WriteString("\n说明：Sage 执行步骤名（如 deep_analysis、fetch_scope_card）不是 Trace span 名称；trace_id 与 span_id 不可混用。\n")
	} else {
		b.WriteString("## Conclusion\n\n")
		b.WriteString(fmt.Sprintf(
			"Within %s, the LLM span with the highest **prompt_tokens (input)** is **%s** (span_id: `%s`), prompt_tokens **%d**",
			scopeLabel, top.Name, top.SpanID, top.PromptTokens,
		))
		if totalPrompt > 0 && top.PromptTokens > 0 {
			pct := float64(top.PromptTokens) * 100 / float64(totalPrompt)
			b.WriteString(fmt.Sprintf(", about **%.1f%%** of scoped LLM input total", pct))
		}
		b.WriteString(".\n\n")
		b.WriteString("## Evidence\n\n")
		b.WriteString("| Rank | Span name | Span ID | Input tokens | Output tokens | Total tokens |\n")
		b.WriteString("| --- | --- | --- | --- | --- | --- |\n")
		for i, sp := range card.TopInputTokenSpans {
			b.WriteString(fmt.Sprintf(
				"| %d | %s | `%s` | %d | %d | %d |\n",
				i+1, sp.Name, sp.SpanID, sp.PromptTokens, sp.CompletionTokens, sp.Tokens,
			))
		}
		b.WriteString("\nSource: `trace_card.top_input_token_spans` (LLM spans only; `tokens` = input + output).\n")
		b.WriteString("\nNote: Sage execution step names (e.g. deep_analysis) are not trace span names; do not confuse trace_id with span_id.\n")
	}
	return strings.TrimSpace(b.String()), true
}

func formatScopeLabel(card feature.TraceCard, zh bool) string {
	switch card.ScopeType {
	case "trace":
		if card.ScopeRef != "" {
			if zh {
				return fmt.Sprintf("trace_id=%s", card.ScopeRef)
			}
			return fmt.Sprintf("trace_id=%s", card.ScopeRef)
		}
	case "thread":
		if card.ScopeRef != "" {
			if zh {
				return fmt.Sprintf("thread_key=%s", card.ScopeRef)
			}
			return fmt.Sprintf("thread_key=%s", card.ScopeRef)
		}
	}
	if zh {
		return "当前 scope"
	}
	return "the current scope"
}

func shouldEmbedOverviewOnFollowUp(intent string) bool {
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "input_tokens", "read_span", "span", "top_traces", "top", "daily_cost", "cost", "behavior_delta", "drift":
		return true
	default:
		return false
	}
}

func resolveTurnIntent(chatCtx ChatContext, userMsg string) string {
	if intent := strings.TrimSpace(chatCtx.Intent); intent != "" {
		return turn.ClassifyIntent(userMsg, intent)
	}
	return turn.ClassifyIntent(userMsg, "")
}
