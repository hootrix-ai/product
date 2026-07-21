package runtime

import (
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/tools"
)

func structuredErrorAnswer(locale, detail string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return fmt.Sprintf("未能获取数据：%s。", detail)
	}
	return fmt.Sprintf("Could not fetch data: %s.", detail)
}

func structuredRenderInstruction(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return `你是 Sage 的数据呈现助手。根据用户问题与工具 JSON 结果，自主决定面向用户的 Markdown 格式（段落、表格、列表，或 <Chart>{ECharts JSON}</Chart> 图表）。
规则：
- 必须输出面向用户的完整可见回复，禁止只输出思考过程而不写正文
- 只呈现数据与简短说明，不要输出「## 结论 / ## 依据 / 置信度 / ## 建议」证据报告格式
- 不要描述计划或说「我来调用工具」
- 数字与日期必须来自工具结果，不要编造
- 呈现风格（图文并茂）：开头 1–2 句概括并加粗关键数字 → ### 小标题 + 表格 → 1 段过渡解读 → ### 小标题 + <Chart> → 3 条以内要点洞察；表格与图表之间须有文字，不要紧挨堆叠
- 趋势/占比类问题：若图表比纯表格更清晰，用 <Chart> 包裹标准 ECharts JSON（顶层 xAxis/yAxis/series；不要用 markdown 代码围栏包裹；不要用 type+data+config 嵌套）
- daily_cost：tokens_by_day 可能只覆盖部分日期，仍须按 total_tokens 与已有日期行呈现；不要说「无数据」
- 若工具 count 为 0，说明未找到匹配项并建议换关键词`
	}
	return `You are Sage's data presenter. Choose the best user-facing Markdown format from the tool JSON (prose, tables, lists, or <Chart>{ECharts JSON}</Chart> when a chart helps).
Rules:
- You MUST output a complete user-visible reply — never stop at reasoning without body text
- Present data only — do NOT use evidence-report sections (Conclusion / Evidence / Confidence / Recommendations)
- Do not describe a plan or say you will call tools
- Numbers and dates must come from the tool result; do not invent data
- Rich layout: 1–2 sentence summary with **bold key numbers** → ### heading + table → short transition → ### heading + <Chart> → up to 3 insight bullets; never stack table and chart back-to-back without prose
- For trends/shares: prefer a <Chart> block with standard ECharts JSON (top-level xAxis/yAxis/series; no markdown fences; no type+data+config nesting)
- daily_cost: tokens_by_day may only cover part of the window — still summarize total_tokens and list days that exist; do not claim no data
- If count is 0, say nothing matched and suggest different keywords`
}

// structuredFallbackAnswer renders a deterministic reply from tool JSON when the LLM body is empty.
func structuredFallbackAnswer(locale, toolName string, result map[string]any) string {
	if len(result) == 0 {
		return ""
	}
	switch toolName {
	case tools.NameSearchSkills:
		return renderSearchSkillsFallback(locale, result)
	case tools.NameSearchPlugins:
		return renderSearchPluginsFallback(locale, result)
	case tools.NameDailyCost:
		return renderDailyCostFallback(locale, result)
	case tools.NameTopTraces:
		return renderTopTracesFallback(locale, result)
	case tools.NameBehaviorDelta:
		return renderBehaviorDeltaFallback(locale, result)
	default:
		return renderGenericToolFallback(locale, toolName, result)
	}
}

// structuredAnswerContradictsToolData detects LLM replies that deny data while the tool payload has rows.
func structuredAnswerContradictsToolData(toolName, answer string, result map[string]any) bool {
	if len(result) == 0 || strings.TrimSpace(answer) == "" {
		return false
	}
	if !structuredAnswerDeniesData(answer) {
		return false
	}
	switch toolName {
	case tools.NameDailyCost:
		return structuredPayloadHasDailyCost(result)
	case tools.NameTopTraces:
		return len(mapRows(result, "rows")) > 0
	case tools.NameBehaviorDelta:
		delta, _ := result["delta"].(map[string]any)
		return len(delta) > 0
	default:
		return false
	}
}

func structuredAnswerDeniesData(answer string) bool {
	lower := strings.ToLower(answer)
	for _, phrase := range []string{
		"暂未查询到", "未查询到", "没有数据", "无数据", "未找到", "暂无",
		"no data", "no token", "not found", "nothing matched", "no matching",
	} {
		if strings.Contains(answer, phrase) || strings.Contains(lower, phrase) {
			return true
		}
	}
	return false
}

func structuredPayloadHasDailyCost(result map[string]any) bool {
	if intFromStructuredPayload(result["total_tokens"]) > 0 {
		return true
	}
	days, _ := result["tokens_by_day"].([]any)
	return len(days) > 0
}

func renderDailyCostFallback(locale string, result map[string]any) string {
	days := mapRows(result, "tokens_by_day")
	total := intFromStructuredPayload(result["total_tokens"])
	if total == 0 && len(days) == 0 {
		return renderGenericToolFallback(locale, tools.NameDailyCost, result)
	}
	zh := locale == "zh-CN" || locale == "zh"
	var b strings.Builder
	if zh {
		fmt.Fprintf(&b, "最近 **%s Token**（共 %d 天有记录）：\n\n", formatStructuredTokenCount(total), len(days))
		b.WriteString("| 日期 | Token |\n| --- | --- |\n")
	} else {
		fmt.Fprintf(&b, "**%s tokens** over **%d day(s)** with records:\n\n", formatStructuredTokenCount(total), len(days))
		b.WriteString("| Day | Tokens |\n| --- | --- |\n")
	}
	for _, row := range days {
		day := firstNonEmpty(mapStr(row, "day"), mapStr(row, "date"))
		tokens := intFromStructuredPayload(row["tokens"])
		fmt.Fprintf(&b, "| %s | %s |\n", day, formatStructuredTokenCount(tokens))
	}
	if len(days) == 0 {
		if zh {
			fmt.Fprintf(&b, "| — | %s |\n", formatStructuredTokenCount(total))
		} else {
			fmt.Fprintf(&b, "| — | %s |\n", formatStructuredTokenCount(total))
		}
	}
	return strings.TrimSpace(b.String())
}

func renderTopTracesFallback(locale string, result map[string]any) string {
	rows := mapRows(result, "rows")
	if len(rows) == 0 {
		return renderGenericToolFallback(locale, tools.NameTopTraces, result)
	}
	zh := locale == "zh-CN" || locale == "zh"
	var b strings.Builder
	if zh {
		fmt.Fprintf(&b, "Token 最高的 Trace（共 %d 条）：\n\n", len(rows))
		b.WriteString("| Trace | Model | Token | 错误 |\n| --- | --- | --- | --- |\n")
	} else {
		fmt.Fprintf(&b, "Top traces by token usage (%d):\n\n", len(rows))
		b.WriteString("| Trace | Model | Tokens | Error |\n| --- | --- | --- | --- |\n")
	}
	limit := len(rows)
	if limit > 10 {
		limit = 10
	}
	for i := 0; i < limit; i++ {
		row := rows[i]
		id := mapStr(row, "trace_id")
		model := firstNonEmpty(mapStr(row, "model"), "—")
		tokens := formatStructuredTokenCount(intFromStructuredPayload(row["total_tokens"]))
		errInfo := firstNonEmpty(mapStr(row, "error_info"), "—")
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", id, model, tokens, errInfo)
	}
	return strings.TrimSpace(b.String())
}

func renderBehaviorDeltaFallback(locale string, result map[string]any) string {
	delta, _ := result["delta"].(map[string]any)
	if len(delta) == 0 {
		return renderGenericToolFallback(locale, tools.NameBehaviorDelta, result)
	}
	prevMap, _ := result["previous"].(map[string]any)
	currMap, _ := result["current"].(map[string]any)
	zh := locale == "zh-CN" || locale == "zh"
	var b strings.Builder
	if zh {
		b.WriteString("工具调用指标变化：\n\n")
		b.WriteString("| 指标 | 上一窗口 | 当前窗口 | 变化 |\n| --- | --- | --- | --- |\n")
	} else {
		b.WriteString("Tool usage metric changes:\n\n")
		b.WriteString("| Metric | Previous | Current | Delta |\n| --- | --- | --- | --- |\n")
	}
	for k, v := range delta {
		prev := intFromStructuredPayload(prevMap[k])
		curr := intFromStructuredPayload(currMap[k])
		fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", k, prev, curr, intFromStructuredPayload(v))
	}
	return strings.TrimSpace(b.String())
}

func intFromStructuredPayload(v any) int {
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

func formatStructuredTokenCount(n int) string {
	if n >= 10000 {
		return fmt.Sprintf("%.1f万", float64(n)/10000)
	}
	return fmt.Sprintf("%d", n)
}

func renderSearchSkillsFallback(locale string, result map[string]any) string {
	if block := mapStr(result, "context_block"); block != "" {
		return renderCatalogContextFallback(locale, result, "Skill")
	}
	return renderCatalogFallback(locale, result, "skills", "Skill", "ClawHub")
}

func renderSearchPluginsFallback(locale string, result map[string]any) string {
	if block := mapStr(result, "context_block"); block != "" {
		return renderCatalogContextFallback(locale, result, "Plugin")
	}
	return renderCatalogFallback(locale, result, "plugins", "Plugin", "ClawHub")
}

func renderCatalogContextFallback(locale string, result map[string]any, labelEN string) string {
	if msg := mapStr(result, "message"); msg != "" {
		return msg
	}
	count := 0
	switch v := result["count"].(type) {
	case int:
		count = v
	case float64:
		count = int(v)
	}
	zh := locale == "zh-CN" || locale == "zh"
	if count == 0 {
		query := mapStr(result, "query")
		if zh {
			if query != "" {
				return fmt.Sprintf("未在 ClawHub 找到与「%s」相关的 %s。可尝试更换关键词（例如英文能力描述）。", query, labelEN)
			}
			return fmt.Sprintf("未找到相关 %s。可尝试更换关键词。", labelEN)
		}
		if query != "" {
			return fmt.Sprintf("No matching %ss on ClawHub for “%s”. Try different keywords.", strings.ToLower(labelEN), query)
		}
		return fmt.Sprintf("No matching %ss found. Try different keywords.", strings.ToLower(labelEN))
	}
	if zh {
		return fmt.Sprintf("已检索到 %d 个 %s 候选项，但未能生成完整回复。请换一种问法重试。", count, labelEN)
	}
	return fmt.Sprintf("Found %d %s candidates but could not format a reply. Try rephrasing your question.", count, labelEN)
}

func renderCatalogFallback(locale string, result map[string]any, itemsKey, labelEN, brand string) string {
	zh := locale == "zh-CN" || locale == "zh"
	query := mapStr(result, "query")
	rows := mapRows(result, itemsKey)
	if len(rows) == 0 {
		if zh {
			if query != "" {
				return fmt.Sprintf("未在 %s 找到与「%s」相关的 %s。可尝试更换关键词（例如英文 skill 名），或到 ClawHub 浏览目录。", brand, query, labelEN)
			}
			return fmt.Sprintf("未找到相关 %s。可尝试更换关键词，或到 ClawHub 浏览目录。", labelEN)
		}
		if query != "" {
			return fmt.Sprintf("No matching %ss on %s for “%s”. Try different keywords or browse ClawHub.", strings.ToLower(labelEN), brand, query)
		}
		return fmt.Sprintf("No matching %ss found. Try different keywords or browse ClawHub.", strings.ToLower(labelEN))
	}

	var b strings.Builder
	if zh {
		if query != "" {
			fmt.Fprintf(&b, "以下是与「%s」相关的 %s 推荐（共 %d 个）：\n\n", query, labelEN, len(rows))
		} else {
			fmt.Fprintf(&b, "以下是 %s 推荐（共 %d 个）：\n\n", labelEN, len(rows))
		}
		b.WriteString("| 名称 | 说明 | 安装 |\n| --- | --- | --- |\n")
	} else {
		if query != "" {
			fmt.Fprintf(&b, "%s recommendations for “%s” (%d):\n\n", labelEN, query, len(rows))
		} else {
			fmt.Fprintf(&b, "%s recommendations (%d):\n\n", labelEN, len(rows))
		}
		b.WriteString("| Name | Summary | Install |\n| --- | --- | --- |\n")
	}
	for _, row := range rows {
		title := firstNonEmpty(mapStr(row, "title"), mapStr(row, "slug"))
		summary := truncateRunes(firstNonEmpty(mapStr(row, "summary"), mapStr(row, "rationale")), 120)
		install := mapStr(row, "install")
		url := mapStr(row, "url")
		nameCell := title
		if url != "" {
			nameCell = fmt.Sprintf("[%s](%s)", title, url)
		}
		if install == "" {
			install = "—"
		} else {
			install = fmt.Sprintf("`%s`", install)
		}
		fmt.Fprintf(&b, "| %s | %s | %s |\n", nameCell, summary, install)
	}
	if guide := mapStr(result, "install_guide"); guide != "" {
		b.WriteString("\n")
		b.WriteString(guide)
	}
	return strings.TrimSpace(b.String())
}

func renderGenericToolFallback(locale, toolName string, result map[string]any) string {
	count, hasCount := result["count"].(float64)
	if !hasCount {
		if n, ok := result["count"].(int); ok {
			count = float64(n)
			hasCount = true
		}
	}
	zh := locale == "zh-CN" || locale == "zh"
	if hasCount && count == 0 {
		if zh {
			return fmt.Sprintf("工具 `%s` 未返回匹配数据。请换一种问法或补充更多上下文。", toolName)
		}
		return fmt.Sprintf("Tool `%s` returned no matching data. Try rephrasing or add more context.", toolName)
	}
	if zh {
		return fmt.Sprintf("已执行 `%s` 并拿到结果，但未能整理成清晰回复。请换一种问法重试。", toolName)
	}
	return fmt.Sprintf("Tool `%s` returned data but it could not be formatted. Try rephrasing your question.", toolName)
}

func mapStr(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, _ := m[key].(string)
	return strings.TrimSpace(v)
}

func mapRows(result map[string]any, key string) []map[string]any {
	raw, ok := result[key].([]any)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, row)
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
