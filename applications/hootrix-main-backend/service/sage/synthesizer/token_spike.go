package synthesizer

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"hootrix-main-backend/service/sage/stream"
)

var monthDayRangeRE = regexp.MustCompile(`(?i)(?:最近\s*)?(\d{1,2})\s*月\s*(\d{1,2})\s*[–\-~至到]\s*(\d{1,2})\s*日?`)
var daysInMessageRE = regexp.MustCompile(`(?i)(?:最近\s*)?(\d{1,3})\s*天|last\s+(\d{1,3})\s+days?`)
var sparseCoverageOnlyDaysRE = regexp.MustCompile(`只有\s*\d+\s*天|仅有\s*\d+\s*天|only\s+\d+\s+day`)

type dayTokenRow struct {
	day    string
	tokens int
}

func summarizeTokenSpikeNarrative(userMsg string, meta *stream.Meta, locale string) string {
	daily := dailyCostPayload(meta)
	if daily == nil {
		return ""
	}
	rows := parseDayTokenRows(daily)
	if len(rows) == 0 {
		return ""
	}
	focus := extractFocusDays(userMsg, rows)
	return buildTokenSpikeNarrative(rows, focus, behaviorDeltaPayload(meta), meta, locale)
}

func summarizeTokenSpikeRecommendations(userMsg string, meta *stream.Meta, locale string) []string {
	daily := dailyCostPayload(meta)
	if daily == nil {
		return nil
	}
	rows := parseDayTokenRows(daily)
	if len(rows) == 0 {
		return nil
	}
	return buildTokenSpikeRecommendations(rows, behaviorDeltaPayload(meta), meta, locale)
}

func dailyCostPayload(meta *stream.Meta) map[string]any {
	if meta == nil {
		return nil
	}
	for _, r := range meta.Reasoning {
		if strings.ToLower(r.Tool) != "daily_cost" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(r.Content), &payload); err == nil {
			return payload
		}
	}
	return nil
}

func parseDayTokenRows(payload map[string]any) []dayTokenRow {
	raw, _ := payload["tokens_by_day"].([]any)
	out := make([]dayTokenRow, 0, len(raw))
	for _, item := range raw {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		day, _ := row["day"].(string)
		tokens := intFromPayload(row["tokens"])
		if day == "" || tokens <= 0 {
			continue
		}
		out = append(out, dayTokenRow{day: day, tokens: tokens})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].day < out[j].day })
	return out
}

type focusDayWindow struct {
	days  []string
	label string
}

func extractFocusDays(userMsg string, rows []dayTokenRow) focusDayWindow {
	if m := monthDayRangeRE.FindStringSubmatch(userMsg); len(m) == 4 {
		month := m[1]
		startDay := m[2]
		endDay := m[3]
		label := fmt.Sprintf("%s月%s–%s日", month, startDay, endDay)
		var days []string
		for _, r := range rows {
			if dayInMonthRange(r.day, month, startDay, endDay) {
				days = append(days, r.day)
			}
		}
		if len(days) > 0 {
			return focusDayWindow{days: days, label: label}
		}
	}
	if peak := peakDayCluster(rows); len(peak) > 0 {
		days := make([]string, 0, len(peak))
		for _, r := range peak {
			days = append(days, r.day)
		}
		return focusDayWindow{days: days, label: formatDayClusterLabel(days)}
	}
	return focusDayWindow{}
}

func dayInMonthRange(isoDay, month, startDay, endDay string) bool {
	parts := strings.Split(isoDay, "-")
	if len(parts) != 3 {
		return false
	}
	return strings.TrimLeft(parts[1], "0") == strings.TrimLeft(month, "0") &&
		dayNumGE(parts[2], startDay) && dayNumLE(parts[2], endDay)
}

func dayNumGE(day, min string) bool {
	return atoiDay(day) >= atoiDay(min)
}

func dayNumLE(day, max string) bool {
	return atoiDay(day) <= atoiDay(max)
}

func atoiDay(s string) int {
	n := 0
	for _, ch := range strings.TrimLeft(s, "0") {
		if ch < '0' || ch > '9' {
			break
		}
		n = n*10 + int(ch-'0')
	}
	return n
}

func peakDayCluster(rows []dayTokenRow) []dayTokenRow {
	if len(rows) < 2 {
		if len(rows) == 1 {
			return rows
		}
		return nil
	}
	avg := 0
	for _, r := range rows {
		avg += r.tokens
	}
	avg /= len(rows)
	if avg <= 0 {
		return nil
	}
	threshold := avg * 2
	var peak []dayTokenRow
	for _, r := range rows {
		if r.tokens >= threshold {
			peak = append(peak, r)
		}
	}
	return peak
}

func formatDayClusterLabel(days []string) string {
	if len(days) == 0 {
		return ""
	}
	if len(days) == 1 {
		return shortDayLabel(days[0])
	}
	return shortDayLabel(days[0]) + "–" + shortDayLabel(days[len(days)-1])
}

func shortDayLabel(isoDay string) string {
	parts := strings.Split(isoDay, "-")
	if len(parts) == 3 {
		return parts[1] + "-" + parts[2]
	}
	return isoDay
}

func buildTokenSpikeNarrative(rows []dayTokenRow, focus focusDayWindow, delta map[string]any, meta *stream.Meta, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	focusSet := map[string]struct{}{}
	var focusTotal int
	for _, d := range focus.days {
		focusSet[d] = struct{}{}
	}
	var baselineTotal int
	var baselineDays int
	for _, r := range rows {
		if _, ok := focusSet[r.day]; ok {
			focusTotal += r.tokens
		} else {
			baselineTotal += r.tokens
			baselineDays++
		}
	}
	if focusTotal == 0 && len(focus.days) == 0 {
		sorted := append([]dayTokenRow(nil), rows...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].tokens > sorted[j].tokens })
		if len(sorted) > 0 {
			focus.days = []string{sorted[0].day}
			focus.label = shortDayLabel(sorted[0].day)
			focusTotal = sorted[0].tokens
			focusSet[sorted[0].day] = struct{}{}
			for _, r := range rows {
				if _, ok := focusSet[r.day]; !ok {
					baselineTotal += r.tokens
					baselineDays++
				}
			}
		}
	}
	if focusTotal == 0 {
		return humanizeDailyCost(map[string]any{
			"total_tokens":  sumDayTokens(rows),
			"tokens_by_day": dayRowsToAny(rows),
		}, locale)
	}

	baselineAvg := 0
	if baselineDays > 0 {
		baselineAvg = baselineTotal / baselineDays
	}
	focusAvg := focusTotal
	if len(focus.days) > 0 {
		focusAvg = focusTotal / len(focus.days)
	}
	multiplier := ""
	if baselineAvg > 0 && focusAvg > baselineAvg {
		ratio := float64(focusAvg) / float64(baselineAvg)
		if ratio >= 1.2 {
			multiplier = fmt.Sprintf("%.1f", ratio)
		}
	}

	window := focus.label
	if window == "" {
		window = formatDayClusterLabel(focus.days)
	}

	var parts []string
	if zh {
		parts = append(parts, fmt.Sprintf("%s 合计约 %s Token（%d 天）", window, formatTokenCount(focusTotal), len(focus.days)))
		if baselineAvg > 0 {
			parts = append(parts, fmt.Sprintf("同期其余日日均约 %s", formatTokenCount(baselineAvg)))
		}
		if multiplier != "" {
			parts = append(parts, fmt.Sprintf("峰值日均为其余日的约 %s 倍", multiplier))
		}
	} else {
		parts = append(parts, fmt.Sprintf("%s totaled ~%s tokens (%d day(s))", window, formatTokenCount(focusTotal), len(focus.days)))
		if baselineAvg > 0 {
			parts = append(parts, fmt.Sprintf("other days averaged ~%s", formatTokenCount(baselineAvg)))
		}
		if multiplier != "" {
			parts = append(parts, fmt.Sprintf("peak daily avg ~%sx the baseline", multiplier))
		}
	}

	if delta != nil {
		if line := behaviorDeltaTokenDrivers(delta, locale); line != "" {
			parts = append(parts, line)
		}
	}
	if line := topTraceAttribution(meta, focusTotal, locale); line != "" {
		parts = append(parts, line)
	}
	return strings.Join(parts, "；")
}

func behaviorDeltaTokenDrivers(delta map[string]any, locale string) string {
	prevMap, _ := delta["previous"].(map[string]any)
	currMap, _ := delta["current"].(map[string]any)
	deltaMap, _ := delta["delta"].(map[string]any)
	if len(deltaMap) == 0 {
		return ""
	}
	zh := locale == "zh-CN" || locale == "zh"
	type shift struct {
		key  string
		prev int
		curr int
		abs  int
	}
	var shifts []shift
	for k, v := range deltaMap {
		prev := intFromPayload(prevMap[k])
		curr := intFromPayload(currMap[k])
		n := intFromPayload(v)
		absN := n
		if absN < 0 {
			absN = -absN
		}
		shifts = append(shifts, shift{key: k, prev: prev, curr: curr, abs: absN})
	}
	sort.Slice(shifts, func(i, j int) bool { return shifts[i].abs > shifts[j].abs })
	if len(shifts) == 0 {
		return ""
	}
	top := shifts[0]
	label := metricHumanLabel(top.key, locale)
	if zh {
		switch top.key {
		case "traces", "sessions":
			if top.curr > top.prev {
				return fmt.Sprintf("同期 Trace/会话数从 %d 增至 %d，属于**流量型**增长", top.prev, top.curr)
			}
		case "tokens":
			if top.curr > top.prev && top.prev > 0 {
				return fmt.Sprintf("统计窗口内 Token 总量从 %s 增至 %s", formatTokenCount(top.prev), formatTokenCount(top.curr))
			}
		default:
			if top.curr > top.prev {
				return fmt.Sprintf("%s从 %d 增至 %d，与 Token 上升同步", label, top.prev, top.curr)
			}
		}
		return fmt.Sprintf("%s从 %d 变为 %d", label, top.prev, top.curr)
	}
	switch top.key {
	case "traces", "sessions":
		if top.curr > top.prev {
			return fmt.Sprintf("trace/session count rose from %d to %d — a **volume-driven** spike", top.prev, top.curr)
		}
	case "tokens":
		if top.curr > top.prev && top.prev > 0 {
			return fmt.Sprintf("window tokens rose from %s to %s", formatTokenCount(top.prev), formatTokenCount(top.curr))
		}
	}
	return fmt.Sprintf("%s shifted from %d to %d", label, top.prev, top.curr)
}

func topTraceAttribution(meta *stream.Meta, focusTotal int, locale string) string {
	if meta == nil || focusTotal <= 0 {
		return ""
	}
	rows := topTraceRows(meta)
	if len(rows) == 0 {
		return ""
	}
	zh := locale == "zh-CN" || locale == "zh"
	top := rows[0]
	topTokens := intFromPayload(top["total_tokens"])
	if topTokens <= 0 {
		return ""
	}
	id, _ := top["trace_id"].(string)
	model, _ := top["model"].(string)
	top3 := 0
	limit := 3
	if limit > len(rows) {
		limit = len(rows)
	}
	for i := 0; i < limit; i++ {
		top3 += intFromPayload(rows[i]["total_tokens"])
	}
	top3Share := float64(top3) * 100 / float64(focusTotal)
	if zh {
		line := fmt.Sprintf("Top Trace %s 单条约 %s Token", displayTraceID(id), formatTokenCount(topTokens))
		if model != "" {
			line += fmt.Sprintf("（model=%s）", model)
		}
		if top3Share >= 40 {
			line += fmt.Sprintf("；Top %d 条合计约占峰值窗口 %d%%", limit, int(top3Share+0.5))
		}
		return line
	}
	line := fmt.Sprintf("top trace %s ~%s tokens", displayTraceID(id), formatTokenCount(topTokens))
	if model != "" {
		line += fmt.Sprintf(" (model=%s)", model)
	}
	if top3Share >= 40 {
		line += fmt.Sprintf("; top %d traces ~%d%% of peak-window tokens", limit, int(top3Share+0.5))
	}
	return line
}

func topTraceRows(meta *stream.Meta) []map[string]any {
	for _, r := range meta.Reasoning {
		if strings.ToLower(r.Tool) != "top_traces" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(r.Content), &payload); err != nil {
			continue
		}
		raw, _ := payload["rows"].([]any)
		out := make([]map[string]any, 0, len(raw))
		for _, item := range raw {
			if row, ok := item.(map[string]any); ok {
				out = append(out, row)
			}
		}
		return out
	}
	return nil
}

func buildTokenSpikeRecommendations(rows []dayTokenRow, delta map[string]any, meta *stream.Meta, locale string) []string {
	zh := locale == "zh-CN" || locale == "zh"
	var recs []string

	traceVolumeUp := false
	perTraceUp := false
	if delta != nil {
		prevMap, _ := delta["previous"].(map[string]any)
		currMap, _ := delta["current"].(map[string]any)
		prevTraces := intFromPayload(prevMap["traces"])
		currTraces := intFromPayload(currMap["traces"])
		if currTraces > prevTraces && prevTraces > 0 {
			traceVolumeUp = true
		}
		prevTok := intFromPayload(prevMap["tokens"])
		currTok := intFromPayload(currMap["tokens"])
		if prevTraces > 0 && currTraces > 0 {
			avgPrev := prevTok / prevTraces
			avgCurr := currTok / currTraces
			if avgCurr > avgPrev*12/10 {
				perTraceUp = true
			}
		}
	}

	topRows := topTraceRows(meta)
	topID := ""
	topModel := ""
	if len(topRows) > 0 {
		topID, _ = topRows[0]["trace_id"].(string)
		topModel, _ = topRows[0]["model"].(string)
	}

	if traceVolumeUp {
		if zh {
			recs = append(recs, "峰值期间 Trace 数量上升：排查是否有新 Agent 上线、定时任务频率提高，或 retry/loop 导致重复 run；对比峰值日前后 Top Trace 的 agent/thread_key 分布。")
		} else {
			recs = append(recs, "Trace volume rose during the peak: check new agents, cron frequency, or retry loops; compare agent/thread_key mix before vs during the spike.")
		}
	}
	if perTraceUp || (!traceVolumeUp && len(topRows) > 0) {
		if topID != "" {
			if zh {
				rec := fmt.Sprintf("单次 run Token 偏高：优先打开 trace %s", displayTraceID(topID))
				if topModel != "" {
					rec += fmt.Sprintf("（model=%s）", topModel)
				}
				rec += "，检查 system prompt / history / RAG / tool result 是否在该时段膨胀；启用 session compaction 或下调 max_history_turns。"
				recs = append(recs, rec)
			} else {
				rec := fmt.Sprintf("Per-run tokens are high — inspect trace %s", displayTraceID(topID))
				if topModel != "" {
					rec += fmt.Sprintf(" (model=%s)", topModel)
				}
				rec += " for prompt/history/RAG/tool-result bloat; enable session compaction or lower max_history_turns."
				recs = append(recs, rec)
			}
		}
	}
	if len(recs) == 0 && len(rows) > 0 {
		if zh {
			recs = append(recs, "对比峰值日与基线日的 daily token 曲线与 Top Trace model/错误字段，确认是集中少数 Trace 还是整体抬升；必要时缩短统计窗口到峰值日逐天排查。")
		} else {
			recs = append(recs, "Compare peak vs baseline daily curves and top-trace models/errors to see concentration vs broad lift; narrow the window to peak days if needed.")
		}
	}
	if len(recs) > 3 {
		recs = recs[:3]
	}
	return recs
}

func sumDayTokens(rows []dayTokenRow) int {
	total := 0
	for _, r := range rows {
		total += r.tokens
	}
	return total
}

func dayRowsToAny(rows []dayTokenRow) []any {
	out := make([]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{"day": r.day, "tokens": r.tokens})
	}
	return out
}

// IsSparseDailyCostCoverageQuestion reports questions about missing/sparse daily token records
// (agent idle vs reporting misconfiguration), not token spike analysis.
func IsSparseDailyCostCoverageQuestion(userMsg string) bool {
	lower := strings.ToLower(strings.TrimSpace(userMsg))
	if lower == "" {
		return false
	}
	hasToken := strings.Contains(lower, "token") || strings.Contains(userMsg, "消耗") ||
		strings.Contains(userMsg, "用量") || strings.Contains(lower, "cost")
	if !hasToken {
		return false
	}
	coverageTerms := []string{
		"只有", "仅有", "没有记录", "无记录", "缺失", "不完整", "没有被调用", "未被调用", "未调用",
		"没调用", "没调用", "上报", "采集", "配置有问题", "配置问题", "入库",
		"sparse", "missing", "no record", "not being called", "not called", "reporting", "ingestion",
	}
	for _, term := range coverageTerms {
		if strings.Contains(lower, term) || strings.Contains(userMsg, term) {
			return true
		}
	}
	return sparseCoverageOnlyDaysRE.MatchString(userMsg)
}

func parseWindowDaysFromMessage(msg string, defaultDays int) int {
	if m := daysInMessageRE.FindStringSubmatch(msg); len(m) > 0 {
		for i := 1; i < len(m); i++ {
			if m[i] == "" {
				continue
			}
			var n int
			if _, err := fmt.Sscanf(m[i], "%d", &n); err == nil && n > 0 && n <= 90 {
				return n
			}
		}
	}
	if strings.Contains(strings.ToLower(msg), "today") || strings.Contains(msg, "今天") {
		return 1
	}
	return defaultDays
}

func summarizeSparseCoverageNarrative(userMsg string, meta *stream.Meta, locale string) string {
	daily := dailyCostPayload(meta)
	if daily == nil {
		return ""
	}
	rows := parseDayTokenRows(daily)
	windowDays := parseWindowDaysFromMessage(userMsg, 30)
	if windowDays <= 0 {
		windowDays = 30
	}
	recordedDays := len(rows)
	if recordedDays == 0 {
		return ""
	}
	total := intFromPayload(daily["total_tokens"])
	delta := behaviorDeltaPayload(meta)
	zh := locale == "zh-CN" || locale == "zh"

	var dayList []string
	for _, r := range rows {
		dayList = append(dayList, r.day)
	}
	daySummary := strings.Join(dayList, "、")
	if len(dayList) > 6 {
		daySummary = strings.Join(dayList[:3], "、") + "…" + dayList[len(dayList)-1]
	}

	currTraces := 0
	if delta != nil {
		if curr, ok := delta["current"].(map[string]any); ok {
			currTraces = intFromPayload(curr["traces"])
		}
	}

	if zh {
		line := fmt.Sprintf("查询窗口约 **%d 天**，daily_cost 仅有 **%d 天**有 Token 记录（合计 **%s**），活跃日期：%s。",
			windowDays, recordedDays, formatTokenCount(total), daySummary)
		if recordedDays < windowDays {
			line += fmt.Sprintf("其余 **%d 天**无入库 Trace，通常表示 Agent 当天未被调用或未产生可观测 run，**不等于**采集链路故障。",
				windowDays-recordedDays)
		}
		if currTraces > 0 && currTraces <= recordedDays*3 {
			line += fmt.Sprintf(" behavior_delta 显示当前窗口约 **%d** 条 Trace，与稀疏活跃日一致，**更偏向 Agent 调用频率低**。", currTraces)
		} else if currTraces > recordedDays*3 {
			line += fmt.Sprintf(" behavior_delta 显示当前窗口 **%d** 条 Trace，明显高于有 Token 记录的天数，需排查 **上报/Collector 配置** 或聚合口径。", currTraces)
		}
		return line
	}
	line := fmt.Sprintf("In a ~**%d-day** window, daily_cost has token records on only **%d day(s)** (~**%s** total); active days: %s.",
		windowDays, recordedDays, formatTokenCount(total), daySummary)
	if recordedDays < windowDays {
		line += fmt.Sprintf(" The other **%d** day(s) have no ingested traces — usually idle agents, not necessarily a reporting failure.", windowDays-recordedDays)
	}
	if currTraces > 0 && currTraces <= recordedDays*3 {
		line += fmt.Sprintf(" behavior_delta shows ~**%d** traces in-window, consistent with **low agent usage**.", currTraces)
	} else if currTraces > recordedDays*3 {
		line += fmt.Sprintf(" behavior_delta shows **%d** traces vs sparse daily rows — check **reporting/collector** configuration.", currTraces)
	}
	return line
}

func summarizeSparseCoverageRecommendations(meta *stream.Meta, locale string) []string {
	zh := locale == "zh-CN" || locale == "zh"
	daily := dailyCostPayload(meta)
	rows := parseDayTokenRows(daily)
	recordedDays := len(rows)
	currTraces := 0
	if delta := behaviorDeltaPayload(meta); delta != nil {
		if curr, ok := delta["current"].(map[string]any); ok {
			currTraces = intFromPayload(curr["traces"])
		}
	}
	if zh {
		recs := []string{
			"确认 OpenClaw Gateway / channel 在缺失日期是否仍有用户消息或 scheduled job；无消息则 Token 为空属正常。",
		}
		if currTraces > recordedDays*3 {
			recs = append(recs, "核对 Collector 地址、workspace token、Gateway trace 上报开关；在 Trace 列表按日期筛选，看 gap 日是否完全无 Trace。")
		} else {
			recs = append(recs, "若业务上应有每日调用：检查 Agent 绑定 channel、cron/heartbeat 是否停用，并在有 Trace 的日期对比 model 与 session 来源。")
		}
		return recs
	}
	recs := []string{
		"Verify OpenClaw gateway/channels had traffic on gap days — no runs means empty daily_cost is expected.",
	}
	if currTraces > recordedDays*3 {
		recs = append(recs, "Validate collector URL, workspace token, and gateway trace export; filter traces by date for true gaps.")
	} else {
		recs = append(recs, "If daily usage is expected, check channel binding, cron/heartbeat, and session sources on active days.")
	}
	return recs
}

// IsTokenSpikeInvestigation reports user questions about why token usage spiked.
func IsTokenSpikeInvestigation(userMsg string) bool {
	if IsSparseDailyCostCoverageQuestion(userMsg) {
		return false
	}
	lower := strings.ToLower(strings.TrimSpace(userMsg))
	if lower == "" {
		return false
	}
	hasWhy := strings.Contains(lower, "为什么") || strings.Contains(lower, "为何") ||
		strings.Contains(lower, "why ") || strings.Contains(lower, "what caused") ||
		strings.Contains(lower, "根因") || strings.Contains(lower, "原因")
	if !hasWhy {
		return false
	}
	for _, term := range []string{"token", "tokens", "用量", "消耗", "花费", "cost", "暴涨", "激增", "突然", "spike", "surged"} {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return monthDayRangeRE.MatchString(userMsg) && (strings.Contains(lower, "token") || strings.Contains(userMsg, "用量"))
}
