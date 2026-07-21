package runtime

import (
	"encoding/json"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/prompt"
)

const maxLocalContextBytes = 20_000

func pageScope(chatCtx ChatContext) string {
	if chatCtx.TraceID != "" {
		return "trace_detail"
	}
	if chatCtx.ThreadKey != "" {
		return "thread_detail"
	}
	if scopedAgentID(chatCtx) != "" {
		return "agent_detail"
	}
	return "general"
}

// buildScopeFacts renders evidence-boundary facts for the runtime prompt layer.
func buildScopeFacts(chatCtx ChatContext) string {
	parts := []string{}
	scope := pageScope(chatCtx)
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"

	switch scope {
	case "trace_detail":
		if zh {
			parts = append(parts, fmt.Sprintf("- 主要证据范围：trace_id=%q 及其 spans", chatCtx.TraceID))
		} else {
			parts = append(parts, fmt.Sprintf("- Primary evidence: trace_id=%q and its spans", chatCtx.TraceID))
		}
	case "thread_detail":
		if zh {
			parts = append(parts, fmt.Sprintf("- 主要证据范围：thread_key=%q 及其 traces", chatCtx.ThreadKey))
		} else {
			parts = append(parts, fmt.Sprintf("- Primary evidence: thread_key=%q and its traces", chatCtx.ThreadKey))
		}
	case "agent_detail":
		agentID := scopedAgentID(chatCtx)
		if zh {
			parts = append(parts, fmt.Sprintf("- 主要证据范围：agent_id=%q 跨 session traces", agentID))
		} else {
			parts = append(parts, fmt.Sprintf("- Primary evidence: agent_id=%q traces across sessions", agentID))
		}
	default:
		if zh {
			parts = append(parts, "- 主要证据范围：当前 workspace 内全部 traces")
		} else {
			parts = append(parts, "- Primary evidence: all traces in the current workspace")
		}
	}

	if chatCtx.WorkspaceID > 0 {
		wsName := workspaceNameFromChatCtx(chatCtx)
		if zh {
			parts = append(parts, fmt.Sprintf("工作区名称: %q", wsName))
		} else {
			parts = append(parts, fmt.Sprintf("Workspace name: %q", wsName))
		}
	}

	if len(chatCtx.LocalContext) > 0 {
		ctxStr, _ := json.Marshal(chatCtx.LocalContext)
		s := string(ctxStr)
		if len(s) > maxLocalContextBytes {
			s = s[:maxLocalContextBytes] + "... [truncated]"
		}
		if zh {
			parts = append(parts, "页面数据:\n"+s)
		} else {
			parts = append(parts, "Page data:\n"+s)
		}
	}
	return strings.Join(parts, "\n")
}

// buildContextPrefix is kept for follow-up refine and legacy callers.
func buildContextPrefix(chatCtx ChatContext) string {
	return buildScopeFacts(chatCtx)
}

func composeSystemPrompt(pctx prompt.Context) string {
	return prompt.Compose(pctx)
}

func prependChatSystem(chatCtx ChatContext, pctx prompt.Context, msgs []map[string]string, extraSystem ...string) []map[string]string {
	if pctx.Locale == "" {
		pctx.Locale = chatCtx.Locale
	}
	if pctx.ScopeKind == "" {
		pctx.ScopeKind = pageScope(chatCtx)
	}
	if pctx.ScopeSummary == "" {
		pctx.ScopeSummary = scopeSummaryLine(chatCtx, pctx.ScopeKind)
	}
	if strings.TrimSpace(pctx.ScopeFacts) == "" {
		pctx.ScopeFacts = buildScopeFacts(chatCtx)
	}
	sys := composeSystemPrompt(pctx)
	for _, extra := range extraSystem {
		if strings.TrimSpace(extra) != "" {
			sys += "\n\n" + extra
		}
	}
	out := []map[string]string{{"role": "system", "content": sys}}
	for _, m := range msgs {
		if m["role"] == "system" {
			continue
		}
		out = append(out, m)
	}
	return out
}

func shouldInstructDocCitations(pctx prompt.Context) bool {
	if pctx.NeedAnalysisFormat {
		return false
	}
	if pctx.NeedProductExplainer {
		return true
	}
	switch strings.TrimSpace(strings.ToLower(pctx.Intent)) {
	case "create_skill", "skill_discovery", "skills", "plugin_discovery", "plugins":
		return true
	default:
		return false
	}
}

func citationInstruction(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "引用上述检索片段时，在相关句子末尾添加 [OpenClaw](url) 或 [ClawHub](url) 形式的来源 pill 链接；同一来源可复用。"
	}
	return "When using retrieved snippets above, add source pill links like [OpenClaw](url) or [ClawHub](url) at sentence ends; reuse the same pill for repeated citations."
}

func intentToolHint(intent, locale string) string {
	intent = strings.TrimSpace(strings.ToLower(intent))
	if intent == "" {
		return ""
	}
	zh := locale == "zh-CN" || locale == "zh"
	switch intent {
	case "analyze", "improve", "deep_analysis", "analysis":
		if zh {
			return "意图提示：深度分析 — scoped trace/thread 上按需调用 run_deep_analysis；trace 有错误或重复 tool 时用 search_skills 推荐 Skill 并说明原因与 [ClawHub](url)。"
		}
		return "Intent hint: deep analysis — call run_deep_analysis on scoped trace/thread when needed; use search_skills when errors or redundant tools appear."
	case "cost", "daily_cost":
		if zh {
			return "意图提示：花费趋势 — 优先 get_daily_cost。"
		}
		return "Intent hint: cost trend — prefer get_daily_cost."
	case "top", "top_traces":
		if zh {
			return "意图提示：Top Trace — 先 get_top_traces；input token 构成用 read_span 或 scan。"
		}
		return "Intent hint: top traces — get_top_traces first; use read_span or scan for input token breakdown."
	case "drift", "behavior_delta":
		if zh {
			return "意图提示：行为漂移 — 优先 get_behavior_delta。"
		}
		return "Intent hint: behavior drift — prefer get_behavior_delta."
	case "read_span", "span":
		if zh {
			return "意图提示：展开 Span — 使用 read_span（从用户消息提取 span_ref）。"
		}
		return "Intent hint: span drill-down — use read_span with span_ref from the user message."
	case "input_tokens":
		if zh {
			return "意图提示：input/prompt token 排名 — 以 trace_card.top_input_token_spans 为准；勿复述历史回答，勿将 Sage 步骤名当作 span 名；trace_id ≠ span_id。"
		}
		return "Intent hint: input/prompt token ranking — use trace_card.top_input_token_spans; do not repeat prior answers; Sage step names are not span names; trace_id ≠ span_id."
	case "create_skill":
		if zh {
			return "意图提示：自定义 Skill 创作 — 优先 search_knowledge 检索 OpenClaw/ClawHub 开发文档（SKILL.md）；直接讲解创建步骤，不要做 trace 根因分析。"
		}
		return "Intent hint: custom Skill authoring — prefer search_knowledge for OpenClaw/ClawHub docs (SKILL.md); explain creation steps directly, not trace root-cause analysis."
	case "skill_discovery", "skills":
		if zh {
			return "意图提示：Skill 发现 — 先分析用户问题提炼检索关键词，再 search_skills；从候选项中筛选相关 Skill，给出 install 命令与 [ClawHub](url)。"
		}
		return "Intent hint: skill discovery — analyze the question, derive search keywords, then search_skills; filter relevant skills with install commands and [ClawHub](url)."
	case "plugin_discovery", "plugins":
		if zh {
			return "意图提示：Plugin 发现 — 先分析用户问题提炼检索关键词，再 search_plugins；从候选项中筛选相关 Plugin，给出 install 命令与 [ClawHub](url)。"
		}
		return "Intent hint: plugin discovery — analyze the question, derive search keywords, then search_plugins; filter relevant plugins with install commands and [ClawHub](url)."
	default:
		return ""
	}
}
