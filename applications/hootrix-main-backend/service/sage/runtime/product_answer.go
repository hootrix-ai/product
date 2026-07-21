package runtime

import (
	"context"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/turn"
)

func (a *Agent) retryProductKnowledgeAnswer(
	ctx context.Context,
	chatCtx ChatContext,
	userMsg, knowledgeContext string,
	onUsage func(llm.UsageMeta),
) string {
	knowledgeContext = strings.TrimSpace(knowledgeContext)
	userMsg = strings.TrimSpace(userMsg)
	if knowledgeContext == "" || userMsg == "" || a == nil || a.llm == nil || !a.llmWouldRun(chatCtx.ModelProfileID) {
		return ""
	}
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
	var sys string
	if zh {
		sys = `你是 OpenClaw / ClawHub 产品文档助手。根据下方检索到的文档片段，用 Markdown 直接回答用户问题。
要求：
- 这是产品/操作指南，不是 trace 根因分析；不要使用「结论 / 依据 / 建议」模板。
- 只使用片段中的事实；相关句末添加 [OpenClaw](url) 或 [ClawHub](url)。
- 输出完整、可操作的步骤说明。`
	} else {
		sys = `You are an OpenClaw / ClawHub product doc assistant. Answer the user in Markdown using only the retrieved snippets below.
- Product/how-to guide only — not trace root-cause analysis; do not use Conclusion/Evidence/Recommendations templates.
- Cite facts with [OpenClaw](url) or [ClawHub](url) pills.
- Give complete, actionable steps.`
	}
	user := fmt.Sprintf("Retrieved snippets:\n%s\n\nUser question:\n%s", knowledgeContext, userMsg)
	raw, usage, err := a.llm.Complete(ctx, chatCtx.ModelProfileID, []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": user},
	}, 2048, 0.2)
	if onUsage != nil && usage.Billable() {
		onUsage(usage)
	}
	if err != nil {
		return ""
	}
	return strings.TrimSpace(sanitizeAssistantAnswer(raw))
}

func productCitationFallbackAnswer(chatCtx ChatContext, meta *StreamMeta) string {
	if meta == nil || len(meta.Citations) == 0 {
		return ""
	}
	if !turn.IsCreateSkillIntent(chatCtx.Intent) {
		return ""
	}
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
	var b strings.Builder
	if zh {
		b.WriteString("可以。ClawHub / OpenClaw 支持创建自定义 Skill。根据检索到的文档：\n\n")
	} else {
		b.WriteString("Yes — you can author custom Skills in OpenClaw / ClawHub. From retrieved docs:\n\n")
	}
	limit := 3
	for i, c := range meta.Citations {
		if i >= limit {
			break
		}
		snippet := strings.TrimSpace(c.Snippet)
		if snippet == "" {
			snippet = strings.TrimSpace(c.Title)
		}
		if snippet == "" {
			continue
		}
		title := strings.TrimSpace(c.Title)
		if title == "" {
			title = c.URL
		}
		if c.URL != "" {
			fmt.Fprintf(&b, "- %s — [%s](%s)\n", snippet, title, c.URL)
		} else {
			fmt.Fprintf(&b, "- %s\n", snippet)
		}
	}
	if b.Len() == 0 {
		return ""
	}
	if zh {
		b.WriteString("\n\n如需完整步骤，请说明你的运行环境（本地 OpenClaw 版本、是否已安装 CLI 等）。")
	} else {
		b.WriteString("\n\nFor full steps, share your OpenClaw version and whether the CLI is installed.")
	}
	return strings.TrimSpace(b.String())
}
