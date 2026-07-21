package synthesizer

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"hootrix-main-backend/service/sage/stream"
)

var heuristicRootCauseRE = regexp.MustCompile(`(?i)^指标\s+\S+\s+从\s+\d+\s+变为\s+\d+$`)
var traceUUIDInMsgRE = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)

func containsTraceUUID(msg string) bool {
	return traceUUIDInMsgRE.MatchString(strings.TrimSpace(msg))
}

// SynthesizeFromToolData builds a user-facing narrative answer from tool payloads.
func SynthesizeFromToolData(in SynthesizeInput) string {
	zh := in.Locale == "zh-CN" || in.Locale == "zh"
	findings := buildFindingsBullets(in.UserMessage, in.Memory, in.Meta, in.Locale)
	table := buildTopTracesTable(in.UserMessage, in.Meta, in.Locale)
	conclusion := buildNarrativeConclusion(in.UserMessage, in.Memory, in.Meta, in.Locale)
	recs := actionableRecommendations(in.UserMessage, in.Meta, in.Locale)

	var b strings.Builder
	if zh {
		b.WriteString("## 主要发现\n\n")
	} else {
		b.WriteString("## Key findings\n\n")
	}
	if table != "" {
		b.WriteString(table)
		b.WriteString("\n\n")
	}
	for i, f := range findings {
		fmt.Fprintf(&b, "%d. %s\n", i+1, f)
	}
	if len(findings) == 0 && table == "" {
		if zh {
			b.WriteString("1. 当前尚无足够观测数据支撑 Trace 级结论；若问题是产品配置，请直接说明 Agent 名称与要调整的配置项。\n")
		} else {
			b.WriteString("1. Not enough trace observability data yet; for product configuration questions, name the agent and setting you want to change.\n")
		}
	}
	b.WriteString("\n")
	if zh {
		b.WriteString("## 结论\n\n")
	} else {
		b.WriteString("## Conclusion\n\n")
	}
	b.WriteString(conclusion)
	b.WriteString("\n\n")
	if zh {
		b.WriteString("## 建议\n\n")
	} else {
		b.WriteString("## Recommendations\n\n")
	}
	for i, r := range recs {
		fmt.Fprintf(&b, "%d. %s\n", i+1, r)
	}
	return strings.TrimSpace(b.String())
}

func buildFindingsBullets(userMsg string, mem MemorySnapshot, meta *stream.Meta, locale string) []string {
	var bullets []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		for _, existing := range bullets {
			if strings.Contains(existing, s) || strings.Contains(s, existing) {
				return
			}
		}
		bullets = append(bullets, s)
	}
	if errLine := summarizeErrorsNarrative(meta, locale); errLine != "" {
		add(errLine)
	}
	if lat := summarizeLatencyNarrative(meta, locale); lat != "" {
		add(lat)
	}
	if delta := summarizeBehaviorDeltaNarrative(meta, locale); delta != "" {
		add(delta)
	}
	if IsSparseDailyCostCoverageQuestion(userMsg) {
		if cov := summarizeSparseCoverageNarrative(userMsg, meta, locale); cov != "" {
			add(cov)
		}
	} else if IsTokenSpikeInvestigation(userMsg) {
		if spike := summarizeTokenSpikeNarrative(userMsg, meta, locale); spike != "" {
			add(spike)
		}
	} else if cost := summarizeDailyCostNarrative(meta, locale); cost != "" {
		add(cost)
	}
	if top := summarizeTopTracesNarrative(meta, locale); top != "" && !IsTokenSpikeInvestigation(userMsg) && !IsSparseDailyCostCoverageQuestion(userMsg) {
		add(top)
	}
	for _, f := range FilterUserFacingFindings(mem.Findings) {
		if !heuristicRootCauseRE.MatchString(f) {
			add(f)
		}
	}
	if rc := strings.TrimSpace(mem.RootCause); isSubstantiveRootCause(rc) {
		add(rc)
	}
	_ = userMsg
	if len(bullets) > 5 {
		bullets = bullets[:5]
	}
	return bullets
}

func buildTopTracesTable(userMsg string, meta *stream.Meta, locale string) string {
	if IsSparseDailyCostCoverageQuestion(userMsg) {
		return ""
	}
	if meta == nil {
		return ""
	}
	zh := locale == "zh-CN" || locale == "zh"
	for _, r := range meta.Reasoning {
		if strings.ToLower(r.Tool) != "top_traces" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(r.Content), &payload); err != nil {
			continue
		}
		rows, _ := payload["rows"].([]any)
		if len(rows) == 0 {
			return ""
		}
		limit := len(rows)
		if limit > 5 {
			limit = 5
		}
		var b strings.Builder
		if zh {
			b.WriteString("| Trace | Model | Token | 错误 |\n| --- | --- | --- | --- |\n")
		} else {
			b.WriteString("| Trace | Model | Tokens | Error |\n| --- | --- | --- | --- |\n")
		}
		for i := 0; i < limit; i++ {
			row, ok := rows[i].(map[string]any)
			if !ok {
				continue
			}
			id, _ := row["trace_id"].(string)
			model, _ := row["model"].(string)
			tokens := formatTokenCount(intFromPayload(row["total_tokens"]))
			errInfo, _ := row["error_info"].(string)
			if errInfo == "" {
				if zh {
					errInfo = "无"
				} else {
					errInfo = "—"
				}
			} else {
				errInfo = strings.TrimSpace(errInfo)
			}
			if model == "" {
				model = "—"
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", displayTraceID(id), model, tokens, errInfo)
		}
		return strings.TrimSpace(b.String())
	}
	return ""
}

func buildNarrativeConclusion(userMsg string, mem MemorySnapshot, meta *stream.Meta, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	var sentences []string

	if delta := summarizeBehaviorDeltaNarrative(meta, locale); delta != "" {
		sentences = append(sentences, delta)
	}
	if errLine := summarizeErrorsNarrative(meta, locale); errLine != "" {
		sentences = append(sentences, errLine)
	}
	if IsSparseDailyCostCoverageQuestion(userMsg) {
		if cov := summarizeSparseCoverageNarrative(userMsg, meta, locale); cov != "" {
			sentences = append(sentences, cov)
		}
	} else if IsTokenSpikeInvestigation(userMsg) {
		if spike := summarizeTokenSpikeNarrative(userMsg, meta, locale); spike != "" {
			sentences = append(sentences, spike)
		}
	} else {
		if top := summarizeTopTracesNarrative(meta, locale); top != "" {
			sentences = append(sentences, top)
		}
		if cost := summarizeDailyCostNarrative(meta, locale); cost != "" {
			sentences = append(sentences, cost)
		}
	}
	if lat := summarizeLatencyNarrative(meta, locale); lat != "" {
		sentences = append(sentences, lat)
	}

	if rc := strings.TrimSpace(mem.RootCause); isSubstantiveRootCause(rc) {
		if !sentenceAlreadyCovered(sentences, rc) {
			sentences = append(sentences, rc)
		}
	}

	if len(sentences) == 0 {
		if zh {
			return "当前数据不足以直接回答您的问题；请补充具体 Agent、Trace ID 或异常现象。"
		}
		return "Current data is insufficient to answer your question; specify the agent, trace ID, or symptom."
	}

	return composeConclusionParagraph(userMsg, sentences, locale)
}

func isSubstantiveRootCause(rc string) bool {
	rc = strings.TrimSpace(rc)
	if rc == "" {
		return false
	}
	if strings.Contains(strings.ToLower(rc), " rows:") {
		return false
	}
	return !heuristicRootCauseRE.MatchString(rc)
}

func sentenceAlreadyCovered(sentences []string, rc string) bool {
	lower := strings.ToLower(rc)
	for _, s := range sentences {
		if strings.Contains(strings.ToLower(s), lower) || strings.Contains(lower, strings.ToLower(s)) {
			return true
		}
	}
	return false
}

func composeConclusionParagraph(userMsg string, sentences []string, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	body := strings.Join(sentences, "。")
	if !strings.HasSuffix(body, "。") && !strings.HasSuffix(body, ".") {
		body += "。"
	}

	intent := inferUserIntent(userMsg, locale)
	if intent != "" {
		if zh {
			return intent + body
		}
		return intent + " " + body
	}
	return body
}

func inferUserIntent(userMsg, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	lower := strings.ToLower(strings.TrimSpace(userMsg))
	if lower == "" {
		return ""
	}
	switch {
	case IsSparseDailyCostCoverageQuestion(userMsg):
		if zh {
			return "针对您关心的 Token 日消耗记录覆盖率，"
		}
		return "On sparse daily token records,"
	case strings.Contains(lower, "优化") || strings.Contains(lower, "optimize"):
		if zh {
			return "基于近期 Trace 与 Workspace 指标，当前主要发现如下："
		}
		return "Based on recent traces and workspace metrics:"
	case strings.Contains(lower, "问题") || strings.Contains(lower, "problem") || strings.Contains(lower, "issue"):
		if zh {
			return "针对您关心的异常，当前观测结果如下："
		}
		return "Regarding the issues you asked about:"
	case strings.Contains(lower, "分析") || strings.Contains(lower, "analyze") || strings.Contains(lower, "analysis"):
		if containsTraceUUID(userMsg) {
			if zh {
				return "针对指定 Trace 的分析："
			}
			return "Analysis for the specified trace:"
		}
		if zh {
			return "近期 Workspace 观测摘要："
		}
		return "Recent workspace summary:"
	default:
		return ""
	}
}

func summarizeBehaviorDeltaNarrative(meta *stream.Meta, locale string) string {
	payload := behaviorDeltaPayload(meta)
	if payload == nil {
		return ""
	}
	delta, _ := payload["delta"].(map[string]any)
	if len(delta) == 0 {
		return ""
	}
	prevMap, _ := payload["previous"].(map[string]any)
	currMap, _ := payload["current"].(map[string]any)
	zh := locale == "zh-CN" || locale == "zh"

	bestKey := ""
	bestAbs := -1
	for k, v := range delta {
		n := intFromPayload(v)
		absN := n
		if absN < 0 {
			absN = -absN
		}
		if absN > bestAbs {
			bestAbs = absN
			bestKey = k
		}
	}
	if bestKey == "" {
		return ""
	}
	prev := intFromPayload(prevMap[bestKey])
	curr := intFromPayload(currMap[bestKey])
	label := metricHumanLabel(bestKey, locale)

	if zh {
		line := fmt.Sprintf("对比上一统计窗口，%s从 %d 次变为 %d 次，是变化最显著的指标", label, prev, curr)
		if prev > 0 && curr == 0 {
			line += "，可能意味着该类工具近期未被调用，或会话/采集链路中断"
		} else if curr > prev*2 && prev > 0 {
			line += "，调用量明显上升，建议关注是否出现重复调用或异常循环"
		}
		return line
	}
	line := fmt.Sprintf("vs. the prior window, %s went from %d to %d — the largest shift", label, prev, curr)
	if prev > 0 && curr == 0 {
		line += "; this may indicate those tools stopped running or session ingestion broke"
	}
	return line
}

func summarizeErrorsNarrative(meta *stream.Meta, locale string) string {
	if meta == nil {
		return ""
	}
	for _, r := range meta.Reasoning {
		if strings.ToLower(r.Tool) != "get_error_summary" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(r.Content), &payload); err != nil {
			continue
		}
		return humanizeErrorSummary(payload, locale)
	}
	return ""
}

func summarizeDailyCostNarrative(meta *stream.Meta, locale string) string {
	if meta == nil {
		return ""
	}
	for _, r := range meta.Reasoning {
		if strings.ToLower(r.Tool) != "daily_cost" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(r.Content), &payload); err != nil {
			continue
		}
		total := intFromPayload(payload["total_tokens"])
		if total <= 0 {
			continue
		}
		return humanizeDailyCost(payload, locale)
	}
	return ""
}

func summarizeLatencyNarrative(meta *stream.Meta, locale string) string {
	if meta == nil {
		return ""
	}
	for _, r := range meta.Reasoning {
		if strings.ToLower(r.Tool) != "get_latency_stats" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(r.Content), &payload); err != nil {
			continue
		}
		return humanizeLatencyStats(payload, locale)
	}
	return ""
}

func behaviorDeltaPayload(meta *stream.Meta) map[string]any {
	if meta == nil {
		return nil
	}
	for _, r := range meta.Reasoning {
		if strings.ToLower(r.Tool) != "behavior_delta" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(r.Content), &payload); err == nil {
			return payload
		}
	}
	return nil
}

func metricHumanLabel(key, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	labels := map[string]struct{ zh, en string }{
		"exec":           {"exec 工具调用", "exec tool calls"},
		"bash":           {"bash 工具调用", "bash tool calls"},
		"read":           {"read 工具调用", "read tool calls"},
		"write":          {"write 工具调用", "write tool calls"},
		"sessions":       {"会话数", "session count"},
		"traces":         {"Trace 数量", "trace count"},
		"sessions_yield": {"会话入库率", "session yield"},
		"tokens":         {"Token 消耗", "token usage"},
		"tool_calls":     {"工具调用总量", "total tool calls"},
	}
	if l, ok := labels[strings.ToLower(key)]; ok {
		if zh {
			return l.zh
		}
		return l.en
	}
	if zh {
		return key + " 指标"
	}
	return key + " metric"
}

func summarizeTopTracesNarrative(meta *stream.Meta, locale string) string {
	if meta == nil {
		return ""
	}
	for _, r := range meta.Reasoning {
		if strings.ToLower(r.Tool) != "top_traces" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(r.Content), &payload); err != nil {
			continue
		}
		rows, _ := payload["rows"].([]any)
		if len(rows) == 0 {
			continue
		}
		zh := locale == "zh-CN" || locale == "zh"
		var totalTokens int
		var topID, topModel, topErr string
		for i, raw := range rows {
			row, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			totalTokens += intFromPayload(row["total_tokens"])
			if i == 0 {
				topID, _ = row["trace_id"].(string)
				topModel, _ = row["model"].(string)
				topErr, _ = row["error_info"].(string)
			}
		}
		if zh {
			line := fmt.Sprintf("共 %d 条高 Token Trace，合计约 %s Token", len(rows), formatTokenCount(totalTokens))
			if topModel != "" {
				line += fmt.Sprintf("；最高的一条使用 model=%s", topModel)
			}
			if topID != "" {
				line += fmt.Sprintf("（trace %s）", displayTraceID(topID))
			}
			if topErr != "" {
				line += "，且含错误：" + strings.TrimSpace(topErr)
			}
			return line
		}
		line := fmt.Sprintf("%d high-token traces (~%s tokens total)", len(rows), formatTokenCount(totalTokens))
		if topModel != "" {
			line += fmt.Sprintf("; top uses %s", topModel)
		}
		if topErr != "" {
			line += ", with error: " + strings.TrimSpace(topErr)
		}
		return line
	}
	return ""
}

func actionableRecommendations(userMsg string, meta *stream.Meta, locale string) []string {
	zh := locale == "zh-CN" || locale == "zh"

	if IsSparseDailyCostCoverageQuestion(userMsg) {
		if recs := summarizeSparseCoverageRecommendations(meta, locale); len(recs) > 0 {
			return recs
		}
	}

	if IsTokenSpikeInvestigation(userMsg) {
		if recs := summarizeTokenSpikeRecommendations(userMsg, meta, locale); len(recs) > 0 {
			return recs
		}
	}

	hasErrors := errorClusterFromMeta(meta)
	hasMetricShift := behaviorDeltaPayload(meta) != nil
	hasHighTokens := totalTokensFromMeta(meta) >= 50000

	if hasMetricShift {
		if delta := summarizeBehaviorDeltaNarrative(meta, locale); strings.Contains(delta, "0 次") || strings.Contains(delta, "to 0") {
			if zh {
				return []string{
					"检查 OpenClaw session / channel binding / thread_key 映射是否在近期变更，导致 Trace 或工具调用未被采集入库。",
					"对比指标变化前后 Top Trace 的 model 与 tool 调用结构，确认是真实流量下降还是采集链路故障。",
				}
			}
			return []string{
				"Verify OpenClaw session, channel binding, and thread_key mapping for recent regressions.",
				"Compare top traces before/after the metric shift for model and tool-call patterns.",
			}
		}
	}
	if hasErrors {
		if zh {
			return []string{
				"打开错误率最高的 Trace，定位首个 error span，并对照 model/provider 配置给出一条可复制的修复（附验证命令）。",
			}
		}
		return []string{
			"Open the highest-error trace, locate the first error span, and apply one copy-paste config fix with verification steps.",
		}
	}
	if hasHighTokens {
		if zh {
			recs := []string{
				"Top Trace Token 偏高：检查 system prompt / RAG 注入 / memory 是否膨胀；优先裁剪 context 或换更小 context 窗口的模型。",
			}
			if id := highestTokenTraceID(meta); id != "" {
				recs = append(recs, fmt.Sprintf("建议先深入分析 trace %s 的 input token 构成（prompt、history、tool result 占比）。", displayTraceID(id)))
			}
			return recs
		}
		recs := []string{
			"High token usage: trim system prompt / RAG / memory bloat; consider a smaller context model.",
		}
		if id := highestTokenTraceID(meta); id != "" {
			recs = append(recs, fmt.Sprintf("Deep-dive trace %s for input token breakdown (prompt, history, tool results).", displayTraceID(id)))
		}
		return recs
	}
	if zh {
		return []string{
			"当前观测面较健康（无集中错误）；若仍有业务异常，请指明 Agent 名称、时间范围或 Trace ID，以便给出带配置补丁的定向修复。",
		}
	}
	return []string{
		"Observability looks healthy (no error cluster); if the business issue persists, name the agent, time range, or trace ID for a targeted fix.",
	}
}

func highestTokenTraceID(meta *stream.Meta) string {
	if meta == nil {
		return ""
	}
	for _, r := range meta.Reasoning {
		if strings.ToLower(r.Tool) != "top_traces" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(r.Content), &payload); err != nil {
			continue
		}
		rows, _ := payload["rows"].([]any)
		if len(rows) == 0 {
			continue
		}
		if row, ok := rows[0].(map[string]any); ok {
			if id, _ := row["trace_id"].(string); id != "" {
				return id
			}
		}
	}
	return ""
}

func formatTokenCount(n int) string {
	if n >= 10000 {
		return fmt.Sprintf("%.1f万", float64(n)/10000)
	}
	return fmt.Sprintf("%d", n)
}

func displayTraceID(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return "—"
	}
	return id
}

func tailID(id string, n int) string {
	id = strings.TrimSpace(id)
	if len(id) <= n {
		return id
	}
	return id[len(id)-n:]
}

func truncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max]) + "…"
}

func errorClusterFromMeta(meta *stream.Meta) bool {
	if meta == nil {
		return false
	}
	for _, r := range meta.Reasoning {
		if strings.ToLower(r.Tool) != "get_error_summary" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(r.Content), &payload); err != nil {
			continue
		}
		if intFromPayload(payload["failed_traces"]) > 0 {
			return true
		}
		if top, _ := payload["top_errors"].([]any); len(top) > 0 {
			return true
		}
	}
	return false
}

func totalTokensFromMeta(meta *stream.Meta) int {
	if meta == nil {
		return 0
	}
	for _, r := range meta.Reasoning {
		if strings.ToLower(r.Tool) != "top_traces" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(r.Content), &payload); err != nil {
			continue
		}
		rows, _ := payload["rows"].([]any)
		total := 0
		for _, raw := range rows {
			if row, ok := raw.(map[string]any); ok {
				total += intFromPayload(row["total_tokens"])
			}
		}
		return total
	}
	return 0
}
