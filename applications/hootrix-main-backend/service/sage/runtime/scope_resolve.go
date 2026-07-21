package runtime

import (
	"context"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/feature"
)

func (a *Agent) resolveChatScopeFromMessage(ctx context.Context, chatCtx ChatContext, userMsg string) ChatContext {
	kind, id := extractScopeRefFromMessage(userMsg)
	if kind == "" || id == "" {
		return chatCtx
	}
	switch kind {
	case ScopeRefSpan:
		chatCtx.TraceID = ""
		if a.col != nil {
			if resolved, err := a.col.ResolveSpan(ctx, chatCtx.OwnerUserID, id); err == nil {
				if strings.TrimSpace(resolved.TraceID) != "" {
					chatCtx.TraceID = strings.TrimSpace(resolved.TraceID)
				}
				if strings.TrimSpace(resolved.ThreadID) != "" {
					chatCtx.ThreadKey = strings.TrimSpace(resolved.ThreadID)
				}
			}
		}
		if chatCtx.LocalContext == nil {
			chatCtx.LocalContext = map[string]any{}
		}
		chatCtx.LocalContext["span_id"] = id
	case ScopeRefTrace:
		chatCtx.TraceID = id
	case ScopeRefThread:
		chatCtx.ThreadKey = id
	}
	return chatCtx
}

func spanRefFromContext(chatCtx ChatContext, userMsg string) string {
	if chatCtx.LocalContext != nil {
		if s, _ := chatCtx.LocalContext["span_id"].(string); strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return extractSpanIDFromMessage(userMsg)
}

func shouldUseSpanAnalysisAnswer(userMsg, intent string) bool {
	kind, id := extractScopeRefFromMessage(userMsg)
	if kind != ScopeRefSpan || id == "" {
		return false
	}
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "daily_cost", "top_traces", "behavior_delta", "input_tokens":
		return false
	}
	lower := strings.ToLower(strings.TrimSpace(userMsg))
	return strings.Contains(lower, "分析") ||
		strings.Contains(lower, "analyze") ||
		strings.Contains(lower, "span id") ||
		strings.Contains(lower, "span_id") ||
		intent == "read_span" ||
		intent == "span"
}

func buildSpanNotFoundAnswer(spanID string, chatCtx ChatContext) string {
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
	if zh {
		return fmt.Sprintf(
			"## 结论\n\n未找到执行步骤 `%s` 的可读数据。请确认该步骤属于当前账号，或先分析其所属消息（Trace）后再查看步骤详情。\n",
			spanID,
		)
	}
	return fmt.Sprintf(
		"## Conclusion\n\nNo readable data for execution step `%s`. Confirm it belongs to your account, or analyze its parent message (trace) first.\n",
		spanID,
	)
}

func buildSpanAnalysisAnswer(detail *feature.SpanDetail, chatCtx ChatContext) (string, bool) {
	if detail == nil || strings.TrimSpace(detail.SpanID) == "" {
		return "", false
	}
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
	kind := strings.TrimSpace(detail.SemanticKind)
	if kind == "" {
		kind = "OTHER"
	}
	duration := formatDurationMs(detail.DurationMs)

	var b strings.Builder
	if zh {
		b.WriteString("## 结论\n\n")
		b.WriteString(fmt.Sprintf(
			"执行步骤 **%s**（`%s`）属于消息 `%s`，类型 **%s**",
			detail.Name, detail.SpanID, detail.TraceID, kind,
		))
		if detail.Tokens > 0 {
			b.WriteString(fmt.Sprintf("，Token **%s**", formatIntComma(detail.Tokens)))
			if detail.PromptTokens > 0 || detail.CompletionTokens > 0 {
				b.WriteString(fmt.Sprintf("（输入 %s / 输出 %s）",
					formatIntComma(detail.PromptTokens), formatIntComma(detail.CompletionTokens)))
			}
		}
		if duration != "" {
			b.WriteString(fmt.Sprintf("，耗时 **%s**", duration))
		}
		if strings.TrimSpace(detail.Model) != "" {
			b.WriteString(fmt.Sprintf("，模型 **%s**", detail.Model))
		}
		b.WriteString("。")
		if strings.TrimSpace(detail.Error) != "" {
			b.WriteString(fmt.Sprintf(" 该步骤失败：**%s**。", truncateUserText(detail.Error, 160)))
		} else {
			b.WriteString(" 该步骤执行正常。")
		}
		b.WriteString("\n\n## 分析\n\n")
		b.WriteString(spanRoleAnalysis(detail, zh))
		if strings.TrimSpace(detail.InputSummary) != "" || strings.TrimSpace(detail.OutputSummary) != "" {
			b.WriteString("\n\n## 依据\n\n")
			if strings.TrimSpace(detail.InputSummary) != "" {
				b.WriteString(fmt.Sprintf("- **输入摘要**：%s\n", truncateUserText(detail.InputSummary, 240)))
			}
			if strings.TrimSpace(detail.OutputSummary) != "" {
				b.WriteString(fmt.Sprintf("- **输出摘要**：%s\n", truncateUserText(detail.OutputSummary, 240)))
			}
		}
	} else {
		b.WriteString("## Conclusion\n\n")
		b.WriteString(fmt.Sprintf(
			"Execution step **%s** (`%s`) belongs to message `%s`, kind **%s**",
			detail.Name, detail.SpanID, detail.TraceID, kind,
		))
		if detail.Tokens > 0 {
			b.WriteString(fmt.Sprintf(", **%s** tokens", formatIntComma(detail.Tokens)))
		}
		if duration != "" {
			b.WriteString(fmt.Sprintf(", **%s** duration", duration))
		}
		b.WriteString(".")
		if strings.TrimSpace(detail.Error) != "" {
			b.WriteString(fmt.Sprintf(" Failed: **%s**.", truncateUserText(detail.Error, 160)))
		} else {
			b.WriteString(" Completed normally.")
		}
		b.WriteString("\n\n## Analysis\n\n")
		b.WriteString(spanRoleAnalysis(detail, zh))
	}
	return strings.TrimSpace(b.String()), true
}

func spanRoleAnalysis(detail *feature.SpanDetail, zh bool) string {
	kind := strings.ToUpper(strings.TrimSpace(detail.SemanticKind))
	name := strings.ToLower(strings.TrimSpace(detail.Name))
	switch {
	case kind == "LLM" || strings.Contains(name, "llm"):
		if zh {
			return "这是该消息中的 **LLM 推理步骤**，通常承载主要 Token 与耗时；若消息整体偏慢，优先检查此步骤的 prompt 体积与模型响应时间。"
		}
		return "This is the **LLM reasoning step** for the message; it usually dominates tokens and latency."
	case kind == "TOOL" || strings.Contains(name, "tool"):
		if strings.Contains(name, "browser") {
			if zh {
				return "这是 **browser 工具步骤**，通常用于页面交互；若耗时偏高，可能是页面加载、DOM 操作或网络等待导致。"
			}
			return "This is a **browser tool step**; high latency often comes from page load or network waits."
		}
		if strings.Contains(name, "exec") || strings.Contains(name, "bash") {
			if zh {
				return "这是 **命令执行步骤**；可结合输入摘要判断命令目标，并关注是否出现超时或空输出。"
			}
			return "This is a **command execution step**; review the input summary for intent and empty/slow output."
		}
		if zh {
			return fmt.Sprintf("这是 **%s 工具步骤**，属于消息执行链中的具体操作环节。", detail.Name)
		}
		return fmt.Sprintf("This is the **%s tool step** in the execution chain.", detail.Name)
	default:
		if zh {
			return "这是消息执行链中的一个辅助步骤；若需完整上下文，可继续分析其所属消息的全部步骤。"
		}
		return "This is an auxiliary step in the message execution chain; analyze the parent message for full context."
	}
}

func truncateUserText(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

func userFacingScopeLabel(card feature.TraceCard, zh bool) string {
	switch card.ScopeType {
	case "trace":
		if card.ScopeRef != "" {
			if zh {
				return fmt.Sprintf("该消息（`%s`）", card.ScopeRef)
			}
			return fmt.Sprintf("message `%s`", card.ScopeRef)
		}
	case "thread":
		if card.ScopeRef != "" {
			if zh {
				return fmt.Sprintf("该会话（`%s`）", card.ScopeRef)
			}
			return fmt.Sprintf("session `%s`", card.ScopeRef)
		}
	}
	if zh {
		return "当前范围"
	}
	return "the current scope"
}
