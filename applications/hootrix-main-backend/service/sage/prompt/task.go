package prompt

import "strings"

func taskPrompt(c Context) string {
	var parts []string
	if goal := taskGoalBlock(c); goal != "" {
		parts = append(parts, goal)
	}
	if loop := strings.TrimSpace(loopPrompt(c)); loop != "" && hasLoopContent(c) {
		parts = append(parts, loop)
	}
	if hint := taskHintBlock(c); hint != "" {
		parts = append(parts, hint)
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

func hasTaskContent(c Context) bool {
	return strings.TrimSpace(c.UserMsg) != "" || hasLoopContent(c) || taskHintBlock(c) != ""
}

func taskGoalBlock(c Context) string {
	goal := strings.TrimSpace(c.UserMsg)
	if goal == "" {
		return ""
	}
	if zh(c.Locale) {
		return "当前任务\n\n用户问题：\n" + goal
	}
	return "Current task\n\nUser question:\n" + goal
}

func taskHintBlock(c Context) string {
	if c.Agentic {
		if zh(c.Locale) {
			return taskPromptAgenticHintsZH()
		}
		return taskPromptAgenticHintsEN()
	}
	return taskPromptByIntent(c)
}

func taskPromptByIntent(c Context) string {
	intent := strings.TrimSpace(strings.ToLower(c.Intent))
	if zh(c.Locale) {
		switch intent {
		case "create_skill":
			return "任务指引：自定义 Skill 创建指导。优先 search_knowledge；讲解 SKILL.md 结构与创建步骤；引用文档来源。"
		case "skill_discovery", "skills":
			return "任务指引：Skill 发现与安装指导。优先检索 ClawHub；用表格列出 title、关联问题、推荐原因、预期效果、安装命令；安装命令列须用反引号包裹（如 `openclaw skills install ...`）；引用 [ClawHub](url)。"
		case "plugin_discovery", "plugins":
			return "任务指引：Plugin 发现与安装指导。优先检索 ClawHub 插件；用表格列出 title、package、推荐原因、预期效果、安装命令；安装命令须用反引号包裹；引用 [ClawHub](url)。"
		default:
			if c.NeedAnalysisFormat {
				return "任务指引：Trace 分析。基于 scope 内证据定位根因；根因明确时 ## 建议 每个问题一条最优修复（附可复制补丁/命令）；根因不确定时标注待验证；不要对同一根因列多个等价方案；不要给 OpenClaw/Hermes 源码或平台开发级改造方案。"
			}
			return ""
		}
	}
	switch intent {
	case "create_skill":
		return "Task guidance: Custom Skill authoring. Prefer search_knowledge for SKILL.md and dev docs; explain structure and steps; cite doc sources."
	case "skill_discovery", "skills":
		return "Task guidance: Skill discovery and install guidance. Search ClawHub; use a table with title, issue, rationale, expected effect, install command; wrap install commands in backticks (e.g. `openclaw skills install ...`); cite [ClawHub](url)."
	case "plugin_discovery", "plugins":
		return "Task guidance: Plugin discovery and install guidance. Search ClawHub plugins; use a table with title, package, rationale, expected effect, install command; wrap install commands in backticks; cite [ClawHub](url)."
	default:
		if c.NeedAnalysisFormat {
			return "Task guidance: Trace analysis. Use in-scope evidence for root cause; when clear, one best fix per issue with copy-paste patch/command; when uncertain, mark needs verification—no multiple equivalent options for the same root cause; not OpenClaw/Hermes source-code changes."
		}
		return ""
	}
}

func taskPromptAgenticHintsEN() string {
	return `Agent loop guidance
- Decide when to call tools; never invent data absent from observations or tool results.
- If the first user message includes a complete overview without [TRUNCATED], answer from it before redundant fetches.
- When output has [TRUNCATED] or drill_down_hint, expand via read_span or scan before concluding.
- search_skills / search_plugins: analyze the question first, derive query keywords, filter candidates before recommending.
- search_knowledge: analyze the question first, derive query keywords, filter irrelevant hits before answering. **If search_knowledge finds no relevant documents, answer based on the model's own knowledge; do not refuse to answer due to failed document retrieval. Document retrieval is an auxiliary aid, not a prerequisite.**
- Stop once evidence supports an answer; do not drill for thoroughness alone.
- Before calling tools, briefly explain reasoning in 1–3 sentences (shown to the user).`
}

func taskPromptAgenticHintsZH() string {
	return `Agent Loop 指引
- 自行决定何时调用工具；不要编造观察或工具结果中不存在的数据。
- 首条消息若含完整 overview 且无 [TRUNCATED]，优先据此回答，避免重复 get_trace_card。
- 输出含 [TRUNCATED] 或 drill_down_hint 时，先用 read_span 或 scan 展开再下结论。
- search_skills / search_plugins：先分析问题再调用，query 由 LLM 提炼；过滤候选项后再推荐。
- search_knowledge：先分析问题提炼 query 再检索；回答前过滤无关内容并总结。**如果 search_knowledge 未找到相关文档，应基于模型自身知识回答，不能因文档检索失败而拒绝回答。文档检索是辅助手段，不是必要条件。**
- 证据足够后立即回答，不要为 thorough 继续调工具。
- 调用工具前，用 1–3 句简要说明推理（会展示给用户）。`
}
