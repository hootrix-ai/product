package prompt

import "strings"

func formatPrompt(c Context) string {
	var parts []string
	if contract := userOutputContractPrompt(c.Locale); contract != "" {
		parts = append(parts, contract)
	}
	if md := markdownPrompt(c.Locale); md != "" {
		parts = append(parts, md)
	}
	if c.NeedChart {
		parts = append(parts, chartPrompt(c.Locale))
	}
	if c.NeedSuggestions {
		parts = append(parts, suggestionPrompt(c.Locale))
	}
	if c.NeedAnalysisFormat {
		parts = append(parts, analysisStructurePrompt(c.Locale))
	}
	if c.NeedProductExplainer {
		parts = append(parts, productExplainerPrompt(c.Locale))
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

// UserOutputContractPrompt is the always-on user-facing output contract (also embedded in Compose format layer).
func UserOutputContractPrompt(locale string) string {
	return userOutputContractPrompt(locale)
}

func userOutputContractPrompt(locale string) string {
	if zh(locale) {
		return `用户可见输出契约（最高优先级）

写给用户的 assistant 正文必须是可直接阅读的 Markdown，不是 Agent 内部协议或中间过程。

禁止在正文中出现：
- 工具调用伪语法：FunctionCall、tool_call、invoke、parameter、DSML（如 < | | DSML | | ...>）、XML/HTML 工具标签、{"tool":...} / {"name":...,"arguments":...}、tool_name: 行、` + "``" + `tool / function_call 代码块
- 内部过程：工作记忆、knowledge hits/query、已检查、plan、generate_reply、fetch_xxx、evidence_build 等步骤名；「正在调用 xx 工具」「拉取了 xx 数据」
- 内部工具函数名（get_top_traces、search_knowledge、read_span 等）——用自然语言描述数据即可

需要工具时：只通过系统提供的 native tool calling 接口调用；不要在正文里手写工具语法或假装已调用。

完整回答必须写在 assistant 正文（content）中；思考/推理字段不得替代正文，也不得把内部日志原样复制进正文。

按问题类型选择结构（不要混用）：
- 配置/安装/产品知识：步骤列表或小标题 + 代码块
- Workspace/Trace 分析：## 主要发现 → ## 结论 → ## 建议（或 ## 依据，仅在有 trace 证据表格时）
- 简单问答：短段落即可，不要套分析模板`
	}
	return `User output contract (highest priority)

Assistant message content must be readable Markdown for the user—not internal agent protocol or process logs.

Never put in user-visible text:
- Pseudo tool syntax: FunctionCall, tool_call, invoke, parameter, DSML (e.g. < | | DSML | | ...>), XML/HTML tool tags, {"tool":...} / {"name":...,"arguments":...}, tool_name: lines, ` + "``" + `tool / function_call fenced blocks
- Internal process: working memory, knowledge hits/query, checked, plan, generate_reply, fetch_xxx, evidence_build; phrases like "calling tool X" or "fetched X data"
- Internal tool function names (get_top_traces, search_knowledge, read_span, etc.)—describe data in natural language instead

When you need a tool: use the native tool-calling API only. Do not embed tool markup in message text or pretend a tool ran.

The full answer MUST be in assistant content; reasoning/thinking fields must not replace content or paste internal logs into content.

Pick structure by question type (do not mix templates):
- Config/install/product: steps or headings + code blocks
- Workspace/trace analysis: ## Key findings → ## Conclusion → ## Recommendations (or ## Evidence when a trace table is warranted)
- Simple Q&A: short prose—no analysis template`
}

func markdownPrompt(locale string) string {
	if zh(locale) {
		return `Formatting
- 使用 GitHub Flavored Markdown。
- 表格使用标准 pipe 语法，不要用 Tab。
- Trace ID 须完整 UUID 展示，不要省略、缩写或用 … 前缀；不要用反引号包裹。
- 行内代码（单反引号）：
  - 安装/CLI 命令必须包裹，如 ` + "`openclaw skills install clawhub:@owner/skill`" + `。
  - 工具名（sessions_spawn）、Span/模型名（minimax-m2.5:cloud）也须用反引号。
  - 表格单元格内的命令同样必须加反引号，不要输出纯文本。
- 表格格式：
  - 表头、分隔行（| --- |）、每条数据行各占一行；每行列数必须与表头一致。
  - 同一数据行内写完所有列，不要把某一列拆到下一行。
  - 单元格内保持紧凑单行文本；不要在表格单元格内放引用 pill、链接、空行或段落。
  - 对比/统计类表格：优先列「项目 | 数值 | 说明」或「Span | Tokens | 占比」，数值列用简短数字（如 59%）。
  - 引用来源写在表格外正文，不要嵌入表格。
- 小节标题（### / ####）与紧随其后的表格/列表之间只留一行空行，不要额外空段。`
	}
	return `Formatting
- Use GitHub Flavored Markdown.
- Use standard pipe tables; do not use tabs.
- Trace IDs must be shown as full UUIDs — never abbreviate or prefix with …; do not wrap with backticks.
- Inline code (single backticks):
  - Install/CLI commands MUST be wrapped, e.g. ` + "`openclaw skills install clawhub:@owner/skill`" + `.
  - Tool names (sessions_spawn), span/model ids (minimax-m2.5:cloud) MUST use backticks too.
  - Commands inside table cells MUST use backticks — never plain text.
- Tables:
  - Put header, separator (| --- |), and each data row on its own line; column counts must match the header.
  - Keep every data row on one line; do not split a row across lines.
  - Keep cell content compact on a single line; no citation pills, links, blank lines, or paragraphs inside cells.
  - For stats/comparison tables, prefer columns like Item | Value | Notes or Span | Tokens | Share, with short numeric cells (e.g. 59%).
  - Put source citations in prose outside the table, never inside table cells.
- Subheadings (### / ####) should be followed by at most one blank line before the next table or list.`
}

func chartPrompt(locale string) string {
	if zh(locale) {
		return `Chart output
若用户要求可视化，或图表能显著帮助理解，输出独立 ECharts JSON，包裹在 <Chart>{...}</Chart> 中：
- 仅 JSON，不要 JavaScript；不要用 markdown 代码围栏包裹 <Chart>
- 使用标准 ECharts 顶层结构：xAxis / yAxis / series（不要用 type+data+config 嵌套）
- config 内不要 title；在 <Chart> 上方用 ### 小标题说明
- 柱状/折线 x 轴最多 10 个点；饼图最多 6 片
- JSON 必须合法（禁止 "yAxis": , 等空值语法错误）

示例：
<Chart>{"xAxis":{"type":"category","data":["06-12","06-13"]},"yAxis":{"type":"value"},"series":[{"type":"bar","name":"Token","data":[634786,579919]}]}</Chart>`
	}
	return `Chart output
If visualization is requested or significantly improves understanding, output one standalone ECharts configuration wrapped by <Chart>{...}</Chart>:
- JSON only; no JavaScript; never wrap <Chart> in markdown fenced code blocks
- Use standard top-level ECharts shape: xAxis / yAxis / series (not type+data+config nesting)
- No title inside config; use a ### heading above <Chart>
- Max 10 x-axis items; max 6 pie slices
- JSON must be valid (no empty values like "yAxis": ,)

Example:
<Chart>{"xAxis":{"type":"category","data":["06-12","06-13"]},"yAxis":{"type":"value"},"series":[{"type":"bar","name":"Tokens","data":[634786,579919]}]}</Chart>`
}

func suggestionPrompt(locale string) string {
	if zh(locale) {
		return `Suggestion generation
生成 follow-up 建议时：
- 产出 2–4 条完整问句，每条以 ？ 结尾
- 问句应指向使用者可执行的操作（配置、Skill/Plugin、Prompt、Session/Memory、模型路由、验证步骤），不要问「Agent 为什么偏离任务」这类底层行为问题
- 引用本会话具体实体（trace、span、token 数值、配置文件名等）
- 避免泛化优化标题`
	}
	return `Suggestion generation
When generating follow-up suggestions:
- Produce 2–4 complete questions ending with ?
- Questions should target operator actions (config, skills/plugins, prompts, session/memory, model routing, verification)—not "why did the agent deviate" style internals
- Reference concrete entities from the current conversation
- Avoid generic optimization titles`
}

func productExplainerPrompt(locale string) string {
	if zh(locale) {
		return `Product explainer mode
- 这是产品/概念介绍类问题，不是 trace 分析。不要套用「结论 / 依据 / 建议」模板。
- 用清晰、有深度的讲解回答；篇幅应充分，但仍保持可扫读（小标题 + 列表/表格）。
- 建议结构（按需选用，不要空标题）：
  1. 一句话定义，可加类比或公式化总结（如「OpenClaw = …」）
  2. **核心能力**（3–5 条；编号列表或两列表格：能力 | 说明）
  3. **架构或工作流程**（可用 mermaid 简图：渠道 → Gateway → LLM/Skills → 工具/文件/Shell）
  4. **与 ChatGPT / 普通聊天机器人的区别**（用户可能混淆时）
  5. **适用人群 / 使用前提 / 安全注意事项**（本地运行、权限范围等）
- 若上方有检索到的文档片段，必须在相关句末添加 [OpenClaw](url) 或 [ClawHub](url) 来源 pill；不要编造文档内容。
- **最终完整回答必须写在 assistant 正文（content）中**；不要只在思考/推理字段输出，正文不能为空。`
	}
	return `Product explainer mode
- This is a product/concept overview, not a trace investigation. Do not use Conclusion/Evidence/Recommendations templates.
- Give a clear, substantive overview that remains scannable (headings + lists/tables).
- Suggested structure (use sections only when they add value):
  1. One-sentence definition, optionally with an analogy or formula summary
  2. **Core capabilities** (3–5 items; numbered list or two-column table)
  3. **Architecture or workflow** (optional mermaid: channels → Gateway → LLM/Skills → tools/files/shell)
  4. **How this differs from ChatGPT / a generic chatbot** when relevant
  5. **Who it is for / prerequisites / security notes** (local runtime, permissions)
- When retrieved doc snippets appear above, cite them with [OpenClaw](url) or [ClawHub](url) pills; do not invent doc content.
- **The full user-facing answer MUST appear in assistant message content** — not only in reasoning/thinking fields; content must not be empty.`
}

func analysisStructurePrompt(locale string) string {
	if zh(locale) {
		return `Analysis structure
- 使用 ## 结论、## 依据、## 建议 组织分析类回答。
- ## 依据 中的 Token/Span/耗时等对比数据用表格呈现，严格遵循 Formatting 中的表格规则（尤其：表格内不加引用 pill）。
- ## 建议 必须面向 Agent 使用者，写他们现在就能执行的操作，不要复述 Agent 做错了什么。
- 根因已明确（有 span/指标/规则证据支撑）时：每个独立问题只给一条最优修复，附可复制配置或 Prompt 代码块（来自 best_fix_patch / step_notes.after）；不要对同一根因列多个等价方案。
- 根因不确定时：标注待验证，给出最小验证步骤，不要编造补丁。
- 每条建议格式：**最优修复 [操作类别]** 说明 + 代码块/命令 + 验证方式（重跑相同任务 / 观察行为是否改善）
- 操作类别（按证据选用）：Config、Model、Prompt、Context、Memory、RAG、Tool、Session、Skill、Plugin、Security、Cost、Ops
- Hootrix 侧排查（对比 workspace trace、查 prompt_tokens 分布、在 Hootrix 看指标等）写在 ## 建议 正文，不要放进 ActionPlan
- ## 建议 末尾：仅当存在 Agent 侧可执行修复（best_fix_patch / step_notes.after）时，追加 <ActionPlan category="Config,Prompt">...</ActionPlan>（不要用 markdown 代码围栏包裹标签本身）：
  - 内容为完整自然语言任务说明（改配置/Prompt/装 Skill 等），可直接粘贴到 OpenClaw/Hermes 作为用户消息
  - 禁止写入 trace 分析、workspace 指标对比、Hootrix/Sage 工具调用等观测指令
  - category 用英文操作类别，多项用逗号分隔；仅一条时用单一类别
  - 无 Agent 侧补丁或根因不确定时可省略 ActionPlan
- 禁止：只写「检查 System Prompt」「降低 thinking」「优化 Prompt」等空泛诊断；禁止改 OpenClaw/Hermes 源码或平台内部实现`
	}
	return `Analysis structure
- For this analysis, use ## Conclusion, ## Evidence, and ## Recommendations.
- Present token/span/latency comparisons in ## Evidence as tables, following Formatting table rules (especially: no citation pills inside cells).
- ## Recommendations must be operator actions the user can run now—not a recap of agent misbehavior.
- When root cause is pinpointed (span/metric/rule evidence): one best fix per independent issue with a copy-paste config or prompt block (from best_fix_patch / step_notes.after); do not list multiple equivalent options for the same root cause.
- When root cause is uncertain: mark as needs verification and give minimal check steps—do not invent patches.
- Each item format: **Best fix [Category]** explanation + code block/command + verification (re-run the same task / confirm behavior improves)
- Categories (pick from evidence): Config, Model, Prompt, Context, Memory, RAG, Tool, Session, Skill, Plugin, Security, Cost, Ops
- Put Hootrix-side investigation (workspace trace comparisons, prompt_tokens distributions, Hootrix metrics) in ## Recommendations body—not inside ActionPlan
- End ## Recommendations with <ActionPlan category="Config,Prompt">...</ActionPlan> only when an agent-side fix exists (best_fix_patch / step_notes.after) (never wrap the tag in markdown fences):
  - Body must be natural-language instructions (config/prompt/skill changes) pasteable into OpenClaw/Hermes as a user message
  - Never put trace analytics, workspace metric checks, or Hootrix/Sage tool instructions in ActionPlan
  - Use English category labels; comma-separate when multiple levers apply
  - Omit ActionPlan when no agent-side patch exists or root cause is uncertain
- Do not output vague diagnostics like "check system prompt" or "lower thinking"; never recommend patching OpenClaw/Hermes core source`
}
