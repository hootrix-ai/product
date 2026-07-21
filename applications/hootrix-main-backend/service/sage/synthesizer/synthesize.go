package synthesizer

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"hootrix-main-backend/service/sage/prompt"
	"hootrix-main-backend/service/sage/stream"
)

// BuildEvidenceUserTurn formats the Evidence Builder user turn: user question + raw tool data for LLM only.
func BuildEvidenceUserTurn(locale, userMessage string, memory MemorySnapshot, toolPayloads string) string {
	zh := locale == "zh-CN" || locale == "zh"
	userMessage = strings.TrimSpace(userMessage)
	payloads := strings.TrimSpace(toolPayloads)
	memoryBlock := formatMemoryForLLM(memory, locale)

	if zh {
		msg := fmt.Sprintf("用户问题：\n%s\n", userMessage)
		if memoryBlock != "" {
			msg += fmt.Sprintf("\nAgent 工作记忆摘要：\n%s\n", memoryBlock)
		}
		if payloads != "" {
			msg += fmt.Sprintf("\n已收集的观测数据（JSON，仅供分析，禁止在回复中原样输出或暴露内部工具名）：\n%s\n", payloads)
		} else {
			msg += "\n（本轮未收集到工具返回数据）\n"
		}
		if IsSparseDailyCostCoverageQuestion(userMessage) {
			msg += "\n分析要求（Token 日消耗记录稀疏/覆盖率）：\n" +
				"1. **直接回答**：是 Agent 近期很少被调用（无 Trace 则无 Token），还是上报/Collector 配置异常。\n" +
				"2. 用 daily_cost 说明窗口内「有记录天数 / 窗口天数」及具体日期；无 Token 的日期通常表示当天无入库 Trace。\n" +
				"3. 结合 behavior_delta 的 traces/sessions：与稀疏活跃日一致则偏向调用频率低；Trace 明显多于有记录天数再怀疑上报链路。\n" +
				"4. ## 结论 必须围绕覆盖率归因，**不要**跑题分析 Token 峰值或输出 Top Trace 表格。\n" +
				"5. Trace ID、Model、错误信息等表格字段须**完整展示**，不要省略或缩写。\n"
		} else if IsTokenSpikeInvestigation(userMessage) {
			msg += "\n分析要求（Token 突增/原因类问题）：\n" +
				"1. 用 daily_cost 对比峰值日与基线日的 Token（倍数、合计）；说明是**整体流量上升**还是**少数 Trace 拉高**。\n" +
				"2. 结合 behavior_delta 说明 traces/sessions/tool_calls 哪项同步变化。\n" +
				"3. 用 top_traces 点名 1–3 条高 Token Trace（完整 trace_id、model、Token），说明集中度。\n" +
				"4. 建议必须针对上述归因（流量 vs 单次 context 膨胀），禁止空泛「检查 prompt/RAG」而不引用数据。\n"
		}
		if IsSparseDailyCostCoverageQuestion(userMessage) {
			msg += "\n请根据用户问题与以上数据，输出面向用户的 Markdown：**## 主要发现**（3–5 条，聚焦覆盖率）+ **## 结论**（直接回答 Agent 未调用 vs 上报配置）+ **## 建议**。不要输出 Top Trace 表格，不要输出 ## 依据，不要输出置信度。"
		} else {
			msg += "\n请根据用户问题与以上数据，输出面向用户的 Markdown：**## 主要发现**（3–5 条要点，可含 Top Trace 对比表格）+ **## 结论** + **## 建议**。不要输出 ## 依据 表格，不要输出置信度。"
		}
		return msg
	}
	msg := fmt.Sprintf("User question:\n%s\n", userMessage)
	if memoryBlock != "" {
		msg += fmt.Sprintf("\nAgent working memory:\n%s\n", memoryBlock)
	}
	if payloads != "" {
		msg += fmt.Sprintf("\nCollected observability data (JSON — analyze only; never echo raw JSON or internal tool names in the reply):\n%s\n", payloads)
	} else {
		msg += "\n(No tool payloads collected this turn.)\n"
	}
	if IsSparseDailyCostCoverageQuestion(userMessage) {
		msg += "\nAnalysis requirements (sparse daily token coverage):\n" +
			"1. **Answer directly**: low agent usage (no traces → no tokens) vs reporting/collector misconfiguration.\n" +
			"2. Use daily_cost for active-days vs window-days and list dates; gap days usually mean no ingested traces.\n" +
			"3. Use behavior_delta traces/sessions: aligned with sparse days → low usage; many more traces than active days → check reporting.\n" +
			"4. ## Conclusion must focus on coverage — do NOT pivot to token spikes or Top Trace tables.\n" +
			"5. Show full trace_id and other table fields — no abbreviations.\n"
	} else if IsTokenSpikeInvestigation(userMessage) {
		msg += "\nAnalysis requirements (token spike / why questions):\n" +
			"1. Compare peak vs baseline days from daily_cost (totals, multiplier); state **volume-driven** vs **few heavy traces**.\n" +
			"2. Use behavior_delta for traces/sessions/tool_calls shifts.\n" +
			"3. Name 1–3 top traces (full trace_id, model, tokens) and concentration.\n" +
			"4. Recommendations must follow that attribution — no generic prompt/RAG advice without citing numbers.\n"
	}
	if IsSparseDailyCostCoverageQuestion(userMessage) {
		msg += "\nAnswer in Markdown: **## Key findings** (coverage-focused) + **## Conclusion** (agent idle vs reporting) + **## Recommendations**. No Top Trace table, no ## Evidence, no confidence score."
	} else {
		msg += "\nAnswer in Markdown: **## Key findings** (3–5 bullets; optional Top Trace comparison table) + **## Conclusion** + **## Recommendations**. Do NOT output an ## Evidence table or confidence score."
	}
	return msg
}

func formatMemoryForLLM(mem MemorySnapshot, locale string) string {
	var lines []string
	if rc := strings.TrimSpace(mem.RootCause); rc != "" && !IsInternalWorkingMemoryFinding(rc) {
		lines = append(lines, "- root cause: "+rc)
	}
	for _, f := range FilterUserFacingFindings(mem.Findings) {
		lines = append(lines, "- "+f)
	}
	return strings.Join(lines, "\n")
}

// EvidenceBuilderInstruction guides the LLM to synthesize a user-facing answer from tool data.
func EvidenceBuilderInstruction(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	var body string
	if zh {
		body = `你是 Sage 的分析助手。根据「用户问题」与「已收集的观测数据」写**面向用户**的 Markdown 回复（不是工具执行日志）：
- 自主决定呈现方式：段落、Markdown 表格、要点列表；趋势/占比类问题可用 <Chart>{ECharts JSON}</Chart>（标准 xAxis/yAxis/series；不要用 markdown 代码围栏包裹）
- 图文并茂：概要（加粗关键数字）→ 表格/列表 → 过渡句 → 图表 → 洞察要点；表格与图表之间须有文字修饰
- 分析类问题可用 ## 主要发现 → ## 结论 → ## 建议；简单数据问答用短段落 + 表格即可，不要套固定卡片模板
- ## 主要发现：3–5 条要点；若有 Top Trace 数据，用 Markdown 表格对比（完整 trace_id、Model、Token、错误摘要），最多 5 行
- ## 结论：2–4 句完整中文，**直接回答用户问题**；把关键数字自然写进句子；不要复述用户原话、不要列工具名
- ## 建议：1–3 条**可执行**修复/配置动作（附验证方式）；Token 突增时区分「流量上升」与「单次 run context 膨胀」，并引用具体 Trace/日期/倍数；无错误时不要让用户去 read_span

禁止：
- 置信度 / Confidence 分数
- ## 依据 表格、工具函数名、JSON、done 状态、「Workspace 统计 | 拉取 xxx」类元数据行
- 描述 Agent 自身操作过程
- 调用更多工具`
	} else {
		body = `You are Sage's analysis assistant. Using the user question and observability data, write a **user-facing** Markdown reply (not a tool execution log):
- Choose the best format: prose, Markdown tables, bullet lists; use <Chart>{ECharts JSON}</Chart> for trends/shares when it helps (standard xAxis/yAxis/series; no markdown fences)
- Rich layout: summary with **bold key numbers** → table/list → transition → chart → insight bullets; never stack table and chart without prose
- For analysis questions use ## Key findings → ## Conclusion → ## Recommendations; for simple metric Q&A use short prose + tables — no fixed card templates
- ## Key findings: 3–5 bullets; when top-trace data exists, add a Markdown table (full trace_id, model, tokens, error summary), max 5 rows
- ## Conclusion: 2–4 sentences that **directly answer the question**; weave key numbers naturally; never list tool names
- ## Recommendations: 1–3 actionable fixes with verification; suggest context/model fixes when tokens are high

Forbidden:
- Confidence scores
- ## Evidence tables, tool function names, JSON, done status, metadata rows like "Workspace metrics | Fetch ..."
- Describing agent operations
- Calling more tools`
	}
	if contract := prompt.UserOutputContractPrompt(locale); contract != "" {
		body += "\n\n" + contract
	}
	return body
}

// ToolResultsSummary builds a markdown list of tool steps for synthesis prompts.
func ToolResultsSummary(meta *stream.Meta) string {
	if meta == nil || len(meta.Steps) == 0 {
		return "（无工具调用记录）"
	}
	var b strings.Builder
	for _, step := range meta.Steps {
		if step.Kind == "llm" || step.ID == "generate_reply" || step.ID == "plan" {
			continue
		}
		fmt.Fprintf(&b, "- %s (%s): %s\n", step.Label, step.ID, step.Status)
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "（无工具调用记录）"
	}
	return out
}

// FinalAnswerInstruction delegates to Evidence Builder.
func FinalAnswerInstruction(locale string) string {
	return EvidenceBuilderInstruction(locale)
}

// MergeLLMOutput prefers acceptable LLM markdown; otherwise synthesizes from tool data.
func MergeLLMOutput(locale, userMessage, llmText string, in SynthesizeInput) string {
	text := strings.TrimSpace(llmText)
	if IsAcceptableEvidenceAnswer(text) {
		return strings.TrimSpace(StripConfidenceFromAnswer(text))
	}
	return SynthesizeFromToolData(in)
}

// IsAcceptableEvidenceAnswer reports whether loop or evidence-builder output is ready for the user.
func IsAcceptableEvidenceAnswer(text string) bool {
	return isAcceptableLLMReport(text)
}

func isAcceptableLLMReport(text string) bool {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) < 40 {
		return false
	}
	if !strings.Contains(text, "## ") {
		return false
	}
	lower := strings.ToLower(text)
	hasFindings := strings.Contains(text, "## 主要发现") || strings.Contains(lower, "## key findings") ||
		strings.Contains(text, "## 发现") || strings.Contains(lower, "## findings")
	if !(strings.Contains(text, "## 结论") || strings.Contains(lower, "## conclusion")) {
		return false
	}
	if !(strings.Contains(text, "## 建议") || strings.Contains(lower, "## recommendation")) {
		return false
	}
	if containsOnlyInternalFindings(text) {
		return false
	}
	if !hasFindings && utf8.RuneCountInString(text) < 120 {
		return false
	}
	if strings.Contains(text, "## 依据") || strings.Contains(lower, "## evidence") {
		if strings.Contains(text, "| 来源 |") || strings.Contains(lower, "| source |") {
			return false
		}
	}
	for _, forbidden := range []string{
		"未能从现有证据确定根因",
		"root cause could not be determined",
		"done (fetch_", "done (get_",
		"根据上表数据，指出",
		"from the evidence above, state",
		"knowledge hits:",
		"knowledge query:",
	} {
		if strings.Contains(text, forbidden) || strings.Contains(lower, forbidden) {
			return false
		}
	}
	for _, toolName := range []string{
		"top_traces", "get_error_summary", "get_latency_stats", "fetch_top_traces",
		"fetch_daily_cost", "fetch_behavior_delta", "behavior_delta", "daily_cost",
	} {
		if strings.Contains(lower, toolName) {
			return false
		}
	}
	if strings.Contains(text, `{"`) || strings.Contains(text, `"audit_summary"`) {
		return false
	}
	return true
}

func containsOnlyInternalFindings(text string) bool {
	section := extractMarkdownSection(text, []string{"主要发现", "key findings", "发现", "findings"})
	if section == "" {
		return false
	}
	lines := strings.Split(section, "\n")
	substantive := 0
	for _, line := range lines {
		line = strings.TrimSpace(strings.TrimLeft(line, "0123456789.-) "))
		if line == "" || strings.HasPrefix(line, "|") || strings.HasPrefix(line, "---") {
			continue
		}
		if IsInternalWorkingMemoryFinding(line) {
			continue
		}
		substantive++
	}
	return substantive == 0 && strings.TrimSpace(section) != ""
}

func extractMarkdownSection(text string, headings []string) string {
	lower := strings.ToLower(text)
	start := -1
	for _, h := range headings {
		marker := "## " + strings.ToLower(h)
		if idx := strings.Index(lower, marker); idx >= 0 {
			start = idx + len(marker)
			break
		}
	}
	if start < 0 {
		return ""
	}
	rest := text[start:]
	next := strings.Index(rest, "\n## ")
	if next >= 0 {
		return strings.TrimSpace(rest[:next])
	}
	return strings.TrimSpace(rest)
}

// RenderMarkdown renders a user-facing report from scaffold (delegates to data synthesis).
func RenderMarkdown(report EvidenceReport, locale string) string {
	return SynthesizeFromToolData(SynthesizeInput{
		Locale:   locale,
		Scaffold: report,
	})
}
