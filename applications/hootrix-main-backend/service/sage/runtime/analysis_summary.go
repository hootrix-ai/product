package runtime

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/playbook"
)

var (
	actionPlanBlockRE = regexp.MustCompile(`(?is)<ActionPlan(\s+[^>]*)?>([\s\S]*?)</ActionPlan>`)
	hootrixObservabilityPlanRes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)prompt_tokens`),
		regexp.MustCompile(`(?i)(同类型|类似|近期|最近).{0,24}trace`),
		regexp.MustCompile(`(?i)trace.{0,32}(分布|对比|排查|分析|列表|指标|数据)`),
		regexp.MustCompile(`(?i)(检查|查看|对比|分析).{0,32}(workspace|工作区).{0,32}(trace|token)`),
		regexp.MustCompile(`(?i)(get_top_traces|list_traces|read_span|run_deep_analysis|trace_card|get_daily_cost|get_behavior_delta)`),
		regexp.MustCompile(`(?i)\bhootrix\b|\bsage\b`),
		regexp.MustCompile(`(?i)\d+\s*[-~到至]\s*\d+\s*条.{0,12}trace`),
	}
)

// analysisSummaryItems extracts LLM-facing text fields from validated job output.
// Omits playbook reports, step patches, and actions — chat UI only shows the assistant summary.
func analysisSummaryItems(validatedJSON string) []map[string]any {
	if validatedJSON == "" {
		return nil
	}
	var out llm.AnalysisOutput
	if err := json.Unmarshal([]byte(validatedJSON), &out); err != nil {
		return nil
	}
	items := make([]map[string]any, 0, len(out.Recommendations))
	for _, r := range out.Recommendations {
		title := r.ProblemHeadline
		if title == "" {
			title = r.Title
		}
		if title == "" {
			continue
		}
		item := map[string]any{
			"title":      title,
			"pillar":     r.Pillar,
			"type":       r.Type,
			"confidence": r.Confidence,
		}
		if r.StrategySummary != "" {
			item["strategy_summary"] = r.StrategySummary
		} else if r.Rationale != "" {
			item["rationale"] = r.Rationale
		}
		if r.RootCause != "" {
			item["root_cause"] = r.RootCause
		}
		if len(r.Symptoms) > 0 {
			item["symptoms"] = r.Symptoms
		}
		if r.Category != "" {
			item["category"] = r.Category
		}
		if len(r.StrategyDirections) > 0 {
			item["strategy_directions"] = r.StrategyDirections
			item["primary_lever"] = leverFromDirection(r.StrategyDirections[0])
		}
		if len(r.StepNotes) > 0 {
			notes := make([]map[string]any, 0, len(r.StepNotes))
			for _, n := range r.StepNotes {
				note := map[string]any{"order": n.Order, "description": n.Description}
				if n.After != "" {
					note["after"] = n.After
				}
				notes = append(notes, note)
			}
			item["step_notes"] = notes
			if desc, patch := playbook.BestFixPatch(r.StepNotes); patch != "" {
				item["best_fix_description"] = desc
				item["best_fix_patch"] = patch
			}
		}
		if est := r.EstAfter; len(est) > 0 {
			item["estimated_metrics_after"] = est
		}
		items = append(items, item)
	}
	sort.SliceStable(items, func(i, j int) bool {
		ci, _ := items[i]["confidence"].(float64)
		cj, _ := items[j]["confidence"].(float64)
		return ci > cj
	})
	return items
}

func leverFromDirection(dir string) string {
	dir = strings.TrimSpace(dir)
	if i := strings.Index(dir, "："); i > 0 {
		return strings.ToLower(strings.TrimSpace(dir[:i]))
	}
	if i := strings.Index(dir, ":"); i > 0 {
		return strings.ToLower(strings.TrimSpace(dir[:i]))
	}
	return ""
}

func formatFindingsMarkdown(locale string, toolResult map[string]any) string {
	return formatActionableReportMarkdown(locale, toolResult)
}

// formatActionableReportMarkdown renders a deterministic operator-facing report with copy-paste fixes.
func formatActionableReportMarkdown(locale string, toolResult map[string]any) string {
	zh := locale == "zh-CN" || locale == "zh"
	jobDone, _ := toolResult["job_done"].(bool)
	jobStatus, _ := toolResult["job_status"].(string)
	findings := findingsFromToolResult(toolResult)

	if !jobDone || len(findings) == 0 {
		if zh {
			return fmt.Sprintf("深度分析未能产出结果（status=%s）。请稍后重试。", strings.TrimSpace(jobStatus))
		}
		return fmt.Sprintf("Deep analysis produced no findings (status=%s). Please try again later.", strings.TrimSpace(jobStatus))
	}

	top := findings[0]
	conclusion, _ := top["root_cause"].(string)
	if conclusion == "" {
		conclusion, _ = top["title"].(string)
	}

	var b strings.Builder
	if zh {
		b.WriteString("## 结论\n\n")
		b.WriteString(strings.TrimSpace(conclusion))
		b.WriteString("\n\n## 依据\n\n")
		b.WriteString("| 问题 | 根因 | 置信度 |\n| --- | --- | --- |\n")
	} else {
		b.WriteString("## Conclusion\n\n")
		b.WriteString(strings.TrimSpace(conclusion))
		b.WriteString("\n\n## Evidence\n\n")
		b.WriteString("| Issue | Root cause | Confidence |\n| --- | --- | --- |\n")
	}
	for _, item := range findings {
		title, _ := item["title"].(string)
		if title == "" {
			continue
		}
		rc, _ := item["root_cause"].(string)
		if rc == "" {
			rc, _ = item["strategy_summary"].(string)
		}
		conf, _ := item["confidence"].(float64)
		fmt.Fprintf(&b, "| %s | %s | %.0f%% |\n", title, strings.TrimSpace(rc), conf*100)
	}
	b.WriteString("\n")

	if zh {
		b.WriteString("## 建议\n\n")
	} else {
		b.WriteString("## Recommendations\n\n")
	}
	b.WriteString(renderRecommendationSection(findings, zh))
	if plan := buildOverallActionPlan(findings, zh); plan != "" {
		b.WriteString("\n\n")
		b.WriteString(formatActionPlanBlock(plan, actionPlanCategories(findings)))
	}
	return strings.TrimSpace(b.String())
}

// findingHasAgentExecutableFix reports whether a finding includes copy-paste agent-side config/prompt patches.
func findingHasAgentExecutableFix(item map[string]any) bool {
	_, patch := bestFixFromFinding(item)
	return strings.TrimSpace(patch) != ""
}

// isHootrixObservabilityActionPlan detects Hootrix/Sage trace analytics instructions unsuitable for OpenClaw/Hermes.
func isHootrixObservabilityActionPlan(content string) bool {
	content = strings.TrimSpace(content)
	if content == "" {
		return true
	}
	for _, re := range hootrixObservabilityPlanRes {
		if re.MatchString(content) {
			return true
		}
	}
	return false
}

// stripInvalidActionPlanBlocks removes ActionPlan blocks that contain Hootrix observability instructions.
func stripInvalidActionPlanBlocks(text string) string {
	if text == "" || !strings.Contains(strings.ToLower(text), "actionplan") {
		return text
	}
	cleaned := actionPlanBlockRE.ReplaceAllStringFunc(text, func(match string) string {
		sub := actionPlanBlockRE.FindStringSubmatch(match)
		if len(sub) < 3 {
			return ""
		}
		if isHootrixObservabilityActionPlan(sub[2]) {
			return ""
		}
		return match
	})
	return strings.TrimSpace(cleaned)
}

// buildOverallActionPlan renders one natural-language instruction block that can be pasted into OpenClaw/Hermes.
func buildOverallActionPlan(findings []map[string]any, zh bool) string {
	var items []string
	for _, item := range findings {
		title, _ := item["title"].(string)
		if strings.TrimSpace(title) == "" {
			continue
		}
		desc, patch := bestFixFromFinding(item)
		if strings.TrimSpace(patch) == "" {
			continue
		}
		conf, _ := item["confidence"].(float64)
		priority := priorityLabel(conf, zh)
		lever, _ := item["primary_lever"].(string)
		if lever == "" {
			lever = leverFromFinding(item)
		}
		category := actionPlanCategoryLabel(lever, zh)
		root, _ := item["root_cause"].(string)
		if root == "" {
			root, _ = item["strategy_summary"].(string)
		}
		target := targetFileFromFinding(item)
		if desc == "" {
			desc, _ = item["strategy_summary"].(string)
		}
		if desc == "" {
			desc = title
		}

		var step strings.Builder
		if zh {
			fmt.Fprintf(&step, "%d. [%s · %s] %s\n", len(items)+1, category, priority, title)
			if strings.TrimSpace(root) != "" {
				fmt.Fprintf(&step, "   根因：%s\n", strings.TrimSpace(root))
			}
			if target != "" {
				fmt.Fprintf(&step, "   目标：%s\n", target)
			}
			fmt.Fprintf(&step, "   操作：%s\n", strings.TrimSpace(desc))
			fmt.Fprintf(&step, "   配置/补丁：\n%s\n", indentBlock(patch, "   "))
			fmt.Fprintf(&step, "   验证：完成后重新运行相同任务，确认输出正常\n")
		} else {
			fmt.Fprintf(&step, "%d. [%s · %s] %s\n", len(items)+1, category, priority, title)
			if strings.TrimSpace(root) != "" {
				fmt.Fprintf(&step, "   Root cause: %s\n", strings.TrimSpace(root))
			}
			if target != "" {
				fmt.Fprintf(&step, "   Target: %s\n", target)
			}
			fmt.Fprintf(&step, "   Action: %s\n", strings.TrimSpace(desc))
			fmt.Fprintf(&step, "   Config/patch:\n%s\n", indentBlock(patch, "   "))
			fmt.Fprintf(&step, "   Verify: re-run the same task afterward and confirm behavior is normal\n")
		}
		items = append(items, strings.TrimSpace(step.String()))
	}
	if len(items) == 0 {
		return ""
	}
	var intro, outro string
	if zh {
		intro = "请按以下步骤优化我的 Agent（OpenClaw / Hermes）。逐项执行，完成后重新运行相同任务确认行为正常：\n\n"
		outro = "\n\n请直接执行以上操作；如需修改文件，先备份再应用配置/补丁。"
	} else {
		intro = "Please optimize my agent (OpenClaw / Hermes) using the steps below. Apply each item, then re-run the same task to confirm behavior:\n\n"
		outro = "\n\nExecute the steps above directly. Back up files before applying config or prompt patches."
	}
	plan := strings.TrimSpace(intro + strings.Join(items, "\n\n") + outro)
	if isHootrixObservabilityActionPlan(plan) {
		return ""
	}
	return plan
}

func bestFixFromFinding(item map[string]any) (desc, patch string) {
	desc, _ = item["best_fix_description"].(string)
	patch, _ = item["best_fix_patch"].(string)
	if strings.TrimSpace(patch) != "" {
		return strings.TrimSpace(desc), strings.TrimSpace(patch)
	}
	if notes, ok := item["step_notes"].([]any); ok {
		for _, n := range notes {
			m, ok := n.(map[string]any)
			if !ok {
				continue
			}
			after, _ := m["after"].(string)
			if strings.TrimSpace(after) == "" {
				continue
			}
			if desc == "" {
				desc, _ = m["description"].(string)
			}
			return strings.TrimSpace(desc), strings.TrimSpace(after)
		}
	}
	return strings.TrimSpace(desc), ""
}

func leverFromFinding(item map[string]any) string {
	if dirs, ok := item["strategy_directions"].([]any); ok && len(dirs) > 0 {
		if s, ok := dirs[0].(string); ok {
			return leverFromDirection(s)
		}
	}
	if dirs, ok := item["strategy_directions"].([]string); ok && len(dirs) > 0 {
		return leverFromDirection(dirs[0])
	}
	if t, _ := item["type"].(string); strings.TrimSpace(t) != "" {
		return strings.ToLower(strings.TrimSpace(t))
	}
	return ""
}

func actionPlanCategoryLabel(lever string, zh bool) string {
	lever = strings.ToLower(strings.TrimSpace(lever))
	switch lever {
	case "config":
		if zh {
			return "配置"
		}
		return "Config"
	case "model":
		if zh {
			return "模型"
		}
		return "Model"
	case "prompt":
		if zh {
			return "Prompt"
		}
		return "Prompt"
	case "context", "memory", "rag", "tool", "session", "skill", "plugin", "security", "cost", "ops":
		return strings.ToUpper(lever[:1]) + lever[1:]
	default:
		if zh {
			return "优化"
		}
		return "Optimization"
	}
}

func actionPlanCategories(findings []map[string]any) string {
	seen := map[string]struct{}{}
	var cats []string
	for _, item := range findings {
		if !findingHasAgentExecutableFix(item) {
			continue
		}
		lever, _ := item["primary_lever"].(string)
		if lever == "" {
			lever = leverFromFinding(item)
		}
		label := actionPlanCategoryLabel(lever, false)
		if label == "" || label == "Optimization" {
			continue
		}
		if _, ok := seen[label]; ok {
			continue
		}
		seen[label] = struct{}{}
		cats = append(cats, label)
	}
	return strings.Join(cats, ",")
}

func formatActionPlanBlock(content, category string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return ""
	}
	category = strings.TrimSpace(category)
	if category == "" {
		return fmt.Sprintf("<ActionPlan>\n%s\n</ActionPlan>", content)
	}
	return fmt.Sprintf("<ActionPlan category=\"%s\">\n%s\n</ActionPlan>", category, content)
}

func indentBlock(text, prefix string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}

func renderRecommendationSection(findings []map[string]any, zh bool) string {
	var b strings.Builder
	recN := 0
	for _, item := range findings {
		title, _ := item["title"].(string)
		if title == "" {
			continue
		}
		recN++
		conf, _ := item["confidence"].(float64)
		priority := priorityLabel(conf, zh)
		if patch, _ := item["best_fix_patch"].(string); strings.TrimSpace(patch) != "" {
			desc, _ := item["best_fix_description"].(string)
			if desc == "" {
				if v, _ := item["strategy_summary"].(string); v != "" {
					desc = v
				}
			}
			lever, _ := item["primary_lever"].(string)
			targetFile := targetFileFromFinding(item)
			if zh {
				b.WriteString(fmt.Sprintf("### 优先级 %d：%s（%s）\n\n", recN, title, priority))
				if targetFile != "" {
					b.WriteString(fmt.Sprintf("**操作**：编辑 `%s`\n\n", targetFile))
				}
				if lever != "" {
					b.WriteString(fmt.Sprintf("**最优修复 [%s]**：%s\n\n", strings.ToUpper(lever[:1])+lever[1:], strings.TrimSpace(desc)))
				} else {
					b.WriteString(fmt.Sprintf("**最优修复**：%s\n\n", strings.TrimSpace(desc)))
				}
			} else {
				b.WriteString(fmt.Sprintf("### Priority %d: %s (%s)\n\n", recN, title, priority))
				if targetFile != "" {
					b.WriteString(fmt.Sprintf("**Action**: edit `%s`\n\n", targetFile))
				}
				if lever != "" {
					b.WriteString(fmt.Sprintf("**Best fix [%s]**: %s\n\n", strings.ToUpper(lever[:1])+lever[1:], strings.TrimSpace(desc)))
				} else {
					b.WriteString(fmt.Sprintf("**Best fix**: %s\n\n", strings.TrimSpace(desc)))
				}
			}
			b.WriteString("```yaml\n")
			b.WriteString(strings.TrimSpace(patch))
			b.WriteString("\n```\n\n")
			if rs, ok := item["recommended_skill"].(map[string]any); ok {
				if install, _ := rs["install"].(string); install != "" {
					if zh {
						b.WriteString(fmt.Sprintf("或安装 Skill：`%s`\n\n", install))
					} else {
						b.WriteString(fmt.Sprintf("Or install skill: `%s`\n\n", install))
					}
				}
			}
			continue
		}
		if dirs, ok := item["strategy_directions"].([]any); ok && len(dirs) > 0 {
			for _, d := range dirs {
				if s, ok := d.(string); ok && strings.TrimSpace(s) != "" {
					b.WriteString(fmt.Sprintf("%d. %s\n", recN, strings.TrimSpace(s)))
					break
				}
			}
			continue
		}
		if dirs, ok := item["strategy_directions"].([]string); ok && len(dirs) > 0 {
			b.WriteString(fmt.Sprintf("%d. %s\n", recN, strings.TrimSpace(dirs[0])))
			continue
		}
		action := title
		if v, _ := item["strategy_summary"].(string); strings.TrimSpace(v) != "" {
			action = strings.TrimSpace(v)
		}
		b.WriteString(fmt.Sprintf("%d. %s\n", recN, action))
	}
	return b.String()
}

func targetFileFromFinding(item map[string]any) string {
	if notes, ok := item["step_notes"].([]any); ok {
		for _, n := range notes {
			m, ok := n.(map[string]any)
			if !ok {
				continue
			}
			if tf, _ := m["target_file"].(string); strings.TrimSpace(tf) != "" {
				return strings.TrimSpace(tf)
			}
		}
	}
	switch lever, _ := item["primary_lever"].(string); lever {
	case "config":
		return "~/.openclaw/openclaw.json"
	case "prompt":
		return "SOUL.md / Agent system prompt"
	default:
		return ""
	}
}

// FindingsHaveActionableFixes reports whether deep analysis produced copy-paste patches or concrete directions.
func FindingsHaveActionableFixes(toolResult map[string]any) bool {
	if toolResult == nil {
		return false
	}
	jobDone, _ := toolResult["job_done"].(bool)
	if !jobDone {
		return false
	}
	for _, item := range findingsFromToolResult(toolResult) {
		if patch, _ := item["best_fix_patch"].(string); strings.TrimSpace(patch) != "" {
			return true
		}
		if dirs, ok := item["strategy_directions"].([]any); ok && len(dirs) > 0 {
			return true
		}
		if dirs, ok := item["strategy_directions"].([]string); ok && len(dirs) > 0 {
			return true
		}
	}
	return false
}

// AnswerHasActionableFixes reports whether the LLM answer includes copy-paste content.
func AnswerHasActionableFixes(answer string) bool {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return false
	}
	if strings.Contains(strings.ToLower(answer), "<actionplan") {
		for _, sub := range actionPlanBlockRE.FindAllStringSubmatch(answer, -1) {
			if len(sub) >= 3 && !isHootrixObservabilityActionPlan(sub[2]) {
				return true
			}
		}
	}
	if strings.Contains(answer, "```") {
		return true
	}
	if strings.Contains(answer, "openclaw skills install") || strings.Contains(answer, "openclaw plugins install") {
		return true
	}
	return false
}

// AnswerIsTooConceptual reports vague advice without concrete steps.
func AnswerIsTooConceptual(answer string) bool {
	if AnswerHasActionableFixes(answer) {
		return false
	}
	lower := strings.ToLower(answer)
	phrases := []string{
		"建议检查", "可以考虑", "自行排查", "建议优化", "建议调整", "可能需要",
		"check your", "consider ", "you may want", "you should check", "look into",
	}
	for _, p := range phrases {
		if strings.Contains(lower, strings.ToLower(p)) {
			return true
		}
	}
	return false
}

func priorityLabel(conf float64, zh bool) string {
	switch {
	case conf >= 0.75:
		if zh {
			return "高"
		}
		return "high"
	case conf >= 0.6:
		if zh {
			return "中"
		}
		return "medium"
	default:
		if zh {
			return "低"
		}
		return "low"
	}
}

func findingsFromToolResult(toolResult map[string]any) []map[string]any {
	raw, ok := toolResult["findings"]
	if !ok || raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case []map[string]any:
		return v
	case []any:
		out := make([]map[string]any, 0, len(v))
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	default:
		return nil
	}
}

func deepAnalysisSummarizeInstruction(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "深度分析工具已执行完毕。请仅根据 run_deep_analysis 返回的 findings、recommended_skills 与 job_status，用 Markdown 写出完整总结（## 结论、## 依据、## 建议）。findings 中含 recommended_skill 时，## 依据 表格的「技能安装」行必须替换为该 Skill 具体名称（如「安装 xxx Skill」），根因列写 recommended_skill.reason 或 trace_problem，预期节省列写 expected_effect，并在行末或 ## 相关 Skill 推荐 附 [ClawHub](url) Citation；安装命令列须用反引号包裹（如 `openclaw skills install ...`）。## 建议：按 confidence 从高到低，每个已定位问题给出一条最优修复（不要对同一根因列多个等价方案）。格式：### 优先级 N：{问题标题}（高/中/低）+ **最优修复 [操作类别]**：一句话说明 + 可复制配置/Prompt 代码块（优先用 best_fix_patch / step_notes.after）；仅当存在多个独立问题时才写多条。Hootrix 侧排查（如对比 workspace trace、查 prompt_tokens 分布、在 Hootrix 里看指标）写在 ## 建议 正文，不要放进 ActionPlan。## 建议末尾：仅当存在 best_fix_patch / step_notes.after 等 Agent 侧可执行修复时，追加 <ActionPlan category=\"...\">...</ActionPlan>，内容为可粘贴到 OpenClaw/Hermes 的自然语言任务（改配置/Prompt/装 Skill 等）；禁止写入 trace 分析、workspace 指标对比等 Hootrix 观测指令。根因不确定时标注「待验证」并给出最小验证步骤，不要编造补丁，可省略 ActionPlan。不要调用更多工具。"
	}
	return "Deep analysis has finished. Using run_deep_analysis findings, recommended_skills, and job_status, write ## Conclusion, ## Evidence, ## Recommendations. When a finding has recommended_skill, replace generic skill-install rows with the concrete skill title, use recommended_skill.reason as root cause and expected_effect for savings, and add [ClawHub](url) pills. ## Recommendations: ordered by confidence; one best fix per pinpointed issue (no multiple equivalent options for the same root cause). Format: ### Priority N: {title} (high/medium/low) + **Best fix [Category]**: one-line explanation + copy-paste config/prompt code block (prefer best_fix_patch / step_notes.after); multiple items only for independent issues. Put Hootrix-side investigation (workspace trace comparisons, prompt_tokens distributions, Hootrix metrics) in ## Recommendations body—not inside ActionPlan. End ## Recommendations with <ActionPlan category=\"...\">...</ActionPlan> only when best_fix_patch / step_notes.after exists: a pasteable natural-language plan for OpenClaw/Hermes (config/prompt/skill changes). Never put trace analytics or workspace metric checks in ActionPlan. Mark uncertain root causes as needs verification with minimal check steps—do not invent patches; omit ActionPlan when uncertain. Do not call more tools."
}
