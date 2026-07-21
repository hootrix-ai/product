package runtime

import (
	"context"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/knowledgeclient"
	"hootrix-main-backend/service/sage/registry"
)

const maxTraceSkillRecommendations = 5

type traceIssue struct {
	Category       string
	Summary        string
	SearchQuery    string
	Reason         string
	ExpectedEffect string
}

type traceSkillRecommendation struct {
	Hit            skillHitPublic
	TraceProblem   string
	Reason         string
	ExpectedEffect string
}

func traceHasActionableIssues(ov *scopeOverview) bool {
	if ov == nil {
		return false
	}
	card := ov.Card
	if len(card.FailedSteps) > 0 || card.ErrorSpanCount > 0 {
		return true
	}
	if len(card.RedundantTools) > 0 {
		return true
	}
	if auditErrorEvents(card.AuditSummary) > 0 {
		return true
	}
	if auditLoopAlerts(card.AuditSummary) > 0 {
		return true
	}
	return traceHasSkillGap(ov)
}

func traceHasSkillGap(ov *scopeOverview) bool {
	if ov == nil || ov.Bundle == nil {
		return false
	}
	if len(skillHistFromOverview(ov)) > 0 {
		return false
	}
	traceText := strings.TrimSpace(feature.TraceUserText(ov.Bundle))
	if traceText == "" {
		return false
	}
	return ov.Card.ToolCallCount >= 2
}

func auditErrorEvents(summary map[string]any) int {
	if summary == nil {
		return 0
	}
	switch v := summary["error_events"].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	default:
		return 0
	}
}

func auditLoopAlerts(summary map[string]any) int {
	if summary == nil {
		return 0
	}
	switch v := summary["loop_alerts"].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	default:
		return 0
	}
}

func detectTraceIssues(ov *scopeOverview, locale string) []traceIssue {
	if ov == nil {
		return nil
	}
	zh := locale == "zh-CN" || locale == "zh"
	var issues []traceIssue
	card := ov.Card

	for _, step := range card.FailedSteps {
		q := skillQueryFromError(step.Name, step.Error)
		if q == "" {
			q = strings.TrimSpace(step.Name)
		}
		summary := step.Name
		if step.Error != "" {
			summary = fmt.Sprintf("%s: %s", step.Name, step.Error)
		}
		issues = append(issues, traceIssue{
			Category:       "error",
			Summary:        summary,
			SearchQuery:    q,
			Reason:         traceIssueReason(zh, "error", step.Name, step.Error),
			ExpectedEffect: traceIssueEffect(zh, "error"),
		})
	}

	for _, rt := range card.RedundantTools {
		q := skillQueryFromToolName(rt.ToolName)
		if q == "" {
			continue
		}
		summary := rt.ToolName
		if zh {
			summary = fmt.Sprintf("工具 %q 重复调用 %d 次", rt.ToolName, rt.Count)
		} else {
			summary = fmt.Sprintf("Tool %q called redundantly (%d times)", rt.ToolName, rt.Count)
		}
		issues = append(issues, traceIssue{
			Category:       "redundancy",
			Summary:        summary,
			SearchQuery:    q,
			Reason:         traceIssueReason(zh, "redundancy", rt.ToolName, ""),
			ExpectedEffect: traceIssueEffect(zh, "redundancy"),
		})
	}

	if auditLoopAlerts(card.AuditSummary) > 0 {
		if zh {
			issues = append(issues, traceIssue{
				Category:       "loop",
				Summary:        "检测到工具/Skill 循环调用",
				SearchQuery:    "agent loop guard workflow",
				Reason:         "Trace 出现循环告警，专用 workflow skill 可收敛重复步骤。",
				ExpectedEffect: "减少无效往返与 token 浪费，缩短 trace 耗时。",
			})
		} else {
			issues = append(issues, traceIssue{
				Category:       "loop",
				Summary:        "Tool/skill loop alerts detected",
				SearchQuery:    "agent loop guard workflow",
				Reason:         "Loop alerts suggest repeated steps; a workflow skill can consolidate them.",
				ExpectedEffect: "Fewer redundant round-trips and lower token/latency cost.",
			})
		}
	}

	if traceHasSkillGap(ov) {
		query := buildTraceSkillSearchQueryFromOverview(ov)
		if query != "" {
			summary := "通用 Agent 缺乏专用 Skill，导致不必要 tool 调用"
			reason := "任务语义与 ClawHub 目录中的专用 Skill 匹配，但 trace 未安装/未调用。"
			effect := "安装后收敛多步 tool 为结构化 Skill，减少往返与失败率。"
			if !zh {
				summary = "Generic agent lacks a dedicated skill, causing unnecessary tool calls"
				reason = "Task semantics match a ClawHub skill that was not installed or invoked."
				effect = "A dedicated skill consolidates tool steps and reduces round-trips."
			}
			issues = append(issues, traceIssue{
				Category:       "capability",
				Summary:        summary,
				SearchQuery:    query,
				Reason:         reason,
				ExpectedEffect: effect,
			})
		}
	}

	if len(card.TopCostSpans) > 0 && card.TotalTokens > 0 {
		top := card.TopCostSpans[0]
		share := float64(top.Tokens) / float64(card.TotalTokens) * 100
		if share >= 35 && strings.EqualFold(strings.TrimSpace(top.Kind), "LLM") {
			if zh {
				issues = append(issues, traceIssue{
					Category:       "cost",
					Summary:        fmt.Sprintf("Span %q 占 trace token 约 %.0f%%", top.Name, share),
					SearchQuery:    "context memory compression reme",
					Reason:         "高 token 集中在 LLM span，说明上下文可能膨胀。",
					ExpectedEffect: "通过 memory/context skill 裁剪历史，降低 input token。",
				})
				issues = append(issues, traceIssue{
					Category:       "cost",
					Summary:        "简单任务可用 ultra-compress 模式降低 token",
					SearchQuery:    "caveman ultracompress token",
					Reason:         "Caveman 等压缩类 Skill 可在简单任务场景显著降低 token。",
					ExpectedEffect: "减少 LLM input token，保持任务完成质量。",
				})
			} else {
				issues = append(issues, traceIssue{
					Category:       "cost",
					Summary:        fmt.Sprintf("Span %q accounts for ~%.0f%% of trace tokens", top.Name, share),
					SearchQuery:    "context memory compression reme",
					Reason:         "Token spend is concentrated in an LLM span — context may be bloated.",
					ExpectedEffect: "Memory/context skills can trim history and cut input tokens.",
				})
				issues = append(issues, traceIssue{
					Category:       "cost",
					Summary:        "Ultra-compress mode for simple tasks",
					SearchQuery:    "caveman ultracompress token",
					Reason:         "Compression skills like Caveman cut tokens on simple tasks.",
					ExpectedEffect: "Lower LLM input tokens while preserving task quality.",
				})
			}
		}
	}

	traceText := feature.TraceUserText(ov.Bundle)
	if traceText != "" {
		for _, m := range registry.Default().MatchSkills(traceText, skillHistFromOverview(ov)) {
			sk := m.Entry
			title := sk.TitleEN
			rationale := sk.RationaleEN
			if zh && sk.TitleZH != "" {
				title = sk.TitleZH
			}
			if zh && sk.RationaleZH != "" {
				rationale = sk.RationaleZH
			}
			install := sk.Install
			if install == "" {
				install = skillInstallCmd("openclaw", sk.Slug)
			}
			issues = append(issues, traceIssue{
				Category:       "capability",
				Summary:        title,
				SearchQuery:    sk.Slug,
				Reason:         rationale,
				ExpectedEffect: traceIssueEffect(zh, "capability"),
			})
			_ = install
			if len(issues) >= 6 {
				break
			}
		}
	}

	return dedupeTraceIssues(issues)
}

func dedupeTraceIssues(issues []traceIssue) []traceIssue {
	seen := make(map[string]struct{}, len(issues))
	out := make([]traceIssue, 0, len(issues))
	for _, iss := range issues {
		key := strings.ToLower(strings.TrimSpace(iss.SearchQuery))
		if key == "" {
			key = strings.ToLower(strings.TrimSpace(iss.Summary))
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, iss)
	}
	return out
}

func skillQueryFromError(spanName, errMsg string) string {
	combined := strings.ToLower(spanName + " " + errMsg)
	switch {
	case strings.Contains(combined, "timeout"), strings.Contains(combined, "timed out"):
		return "retry resilience timeout"
	case strings.Contains(combined, "rate limit"), strings.Contains(combined, "429"):
		return "rate limit backoff"
	case strings.Contains(combined, "auth"), strings.Contains(combined, "401"), strings.Contains(combined, "403"), strings.Contains(combined, "unauthorized"):
		return "oauth authentication"
	case strings.Contains(combined, "notion"):
		return "notion"
	case strings.Contains(combined, "email"), strings.Contains(combined, "mail"):
		return "email"
	case strings.Contains(combined, "browser"), strings.Contains(combined, "scrape"):
		return "browser automation"
	case strings.Contains(combined, "docker"), strings.Contains(combined, "container"):
		return "docker"
	case strings.Contains(combined, "search"), strings.Contains(combined, "google"):
		return "web search"
	}
	name := strings.TrimSpace(spanName)
	if name != "" {
		return name
	}
	return ""
}

func skillQueryFromToolName(toolName string) string {
	lower := strings.ToLower(strings.TrimSpace(toolName))
	switch {
	case strings.Contains(lower, "exec"), strings.Contains(lower, "bash"), strings.Contains(lower, "shell"):
		return "automation workflow"
	case strings.Contains(lower, "read"), strings.Contains(lower, "write"), strings.Contains(lower, "file"):
		return "file management"
	case strings.Contains(lower, "browser"), strings.Contains(lower, "fetch"), strings.Contains(lower, "http"), strings.Contains(lower, "web"):
		return "web search browser"
	case strings.Contains(lower, "email"):
		return "email"
	case strings.Contains(lower, "calendar"):
		return "calendar"
	case strings.Contains(lower, "notion"):
		return "notion"
	case strings.Contains(lower, "git"), strings.Contains(lower, "github"):
		return "github git"
	}
	return toolName
}

func traceIssueReason(zh bool, category, name, detail string) string {
	switch category {
	case "error":
		if zh {
			return fmt.Sprintf("Span %q 失败（%s），安装匹配能力的 Skill 可替代脆弱的手写 tool 链。", name, strings.TrimSpace(detail))
		}
		return fmt.Sprintf("Span %q failed (%s); a matching Skill can replace fragile ad-hoc tool chains.", name, strings.TrimSpace(detail))
	case "redundancy":
		if zh {
			return fmt.Sprintf("工具 %q 被重复调用，专用 Skill 可合并多步操作。", name)
		}
		return fmt.Sprintf("Tool %q is called repeatedly; a dedicated Skill can merge steps.", name)
	case "capability":
		if detail != "" {
			return detail
		}
		if zh {
			return "任务语义与现有 Skill 目录匹配，但 trace 中未使用该 Skill。"
		}
		return "Task semantics match a catalog skill that was not used in this trace."
	default:
		if zh {
			return "当前 trace 存在可优化点，以下 Skill 可能改善稳定性或成本。"
		}
		return "This trace has room to improve; the skills below may help stability or cost."
	}
}

func traceIssueEffect(zh bool, category string) string {
	switch category {
	case "error":
		if zh {
			return "降低同类失败重试，缩短失败 span 的恢复路径。"
		}
		return "Reduce repeated failures and shorten recovery for failing spans."
	case "redundancy":
		if zh {
			return "减少重复 tool 往返，降低 latency 与 token。"
		}
		return "Cut redundant tool round-trips and lower latency/tokens."
	case "capability":
		if zh {
			return "用结构化 Skill 替代泛化 tool 调用，提高成功率。"
		}
		return "Replace generic tool calls with a structured skill for higher success rate."
	case "cost":
		if zh {
			return "压缩上下文输入，降低 LLM input token 占比。"
		}
		return "Trim context input to reduce LLM input token share."
	case "loop":
		if zh {
			return "打断循环调用，避免 token 与 latency 失控。"
		}
		return "Break tool loops before token and latency costs spiral."
	default:
		if zh {
			return "改善 trace 稳定性与执行效率。"
		}
		return "Improve trace stability and execution efficiency."
	}
}

func (a *Agent) autoSuggestSkillsForTrace(ctx context.Context, chatCtx ChatContext, ov *scopeOverview, state *loopState) (string, []skillHitPublic) {
	if a == nil || ov == nil || !traceHasActionableIssues(ov) {
		return "", nil
	}
	if !a.knowClient.Enabled() && registry.Default() == nil {
		return "", nil
	}

	issues := detectTraceIssues(ov, chatCtx.Locale)
	if len(issues) == 0 {
		return "", nil
	}

	skillHist := skillHistFromOverview(ov)
	recs := make([]traceSkillRecommendation, 0, maxTraceSkillRecommendations)
	seen := make(map[string]struct{})

	for _, iss := range issues {
		if len(recs) >= maxTraceSkillRecommendations {
			break
		}
		query := strings.TrimSpace(iss.SearchQuery)
		if query == "" {
			continue
		}

		if a.knowClient.Enabled() {
			result, err := a.knowClient.SearchSkills(ctx, chatCtx.ModelProfileID, query, 3)
			if err == nil {
				if state != nil && state.citations != nil && len(result.Citations) > 0 {
					state.citations.AddCitations(result.Citations)
				}
				for _, row := range result.Results {
					hit := a.normalizeSkillHit(ctx, skillRowFromKnowledge(row))
					key := skillHitKey(hit)
					if key == "" {
						continue
					}
					if _, ok := seen[key]; ok {
						continue
					}
					if skillHist != nil && skillHist[hit.Slug] > 0 {
						continue
					}
					seen[key] = struct{}{}
					recs = append(recs, traceSkillRecommendation{
						Hit:            hit,
						TraceProblem:   iss.Summary,
						Reason:         coalesceNonEmpty(hit.Summary, iss.Reason),
						ExpectedEffect: iss.ExpectedEffect,
					})
					if len(recs) >= maxTraceSkillRecommendations {
						break
					}
				}
			}
		}

		if hit := a.skillHitFromClawHubSearch(ctx, query, skillHist, state, seen, iss); hit != nil {
			recs = append(recs, traceSkillRecommendation{
				Hit:            *hit,
				TraceProblem:   iss.Summary,
				Reason:         coalesceNonEmpty(hit.Reason, iss.Reason),
				ExpectedEffect: iss.ExpectedEffect,
			})
			if len(recs) >= maxTraceSkillRecommendations {
				break
			}
			continue
		}

		if sk := registry.Default().BestSkillMatch(query, skillHist); sk != nil {
			title := sk.TitleEN
			rationale := sk.RationaleEN
			if chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh" {
				if sk.TitleZH != "" {
					title = sk.TitleZH
				}
				if sk.RationaleZH != "" {
					rationale = sk.RationaleZH
				}
			}
			hit := a.skillHitFromRegistryEntry(ctx, *sk, title, rationale)
			key := skillHitKey(hit)
			if key == "" {
				continue
			}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			if state != nil && state.citations != nil {
				state.citations.AddCitation(a.normalizeSkillCitation(ctx, knowledgeclient.Citation{
					URL:     hit.URL,
					Title:   hit.Title,
					Snippet: rationale,
					Brand:   "clawhub",
					Source:  knowledgeclient.SourceClawHubSkills,
					Owner:   hit.Owner,
					Slug:    hit.Slug,
				}))
			}
			recs = append(recs, traceSkillRecommendation{
				Hit:            hit,
				TraceProblem:   iss.Summary,
				Reason:         rationale,
				ExpectedEffect: iss.ExpectedEffect,
			})
		}
	}

	if len(recs) == 0 {
		return "", nil
	}

	hits := make([]skillHitPublic, 0, len(recs))
	for _, r := range recs {
		h := r.Hit
		h.TraceProblem = r.TraceProblem
		h.Reason = r.Reason
		h.ExpectedEffect = r.ExpectedEffect
		hits = append(hits, h)
	}
	return formatTraceSkillRecommendBlock(chatCtx.Locale, recs), hits
}

func skillHistFromOverview(ov *scopeOverview) map[string]int {
	if ov == nil || ov.Bundle == nil {
		return nil
	}
	return copySkillHist(ov.Bundle)
}

func copySkillHist(bundle *collector.FeatureBundle) map[string]int {
	if bundle == nil || bundle.Aggregates.SkillCallHist == nil {
		return nil
	}
	out := make(map[string]int, len(bundle.Aggregates.SkillCallHist))
	for k, v := range bundle.Aggregates.SkillCallHist {
		out[k] = v
	}
	return out
}

func coalesceNonEmpty(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return strings.TrimSpace(primary)
	}
	return strings.TrimSpace(fallback)
}

func formatTraceSkillRecommendBlock(locale string, recs []traceSkillRecommendation) string {
	if len(recs) == 0 {
		return ""
	}
	zh := locale == "zh-CN" || locale == "zh"
	var b strings.Builder
	b.WriteString("<trace_skill_recommendations>\n")
	if zh {
		b.WriteString("针对当前 trace 检测到的问题，以下 ClawHub Skill 可能有所帮助（回答时请引用 [ClawHub](url) Citation pill）：\n\n")
	} else {
		b.WriteString("Skills that may address issues in the current trace (cite with [ClawHub](url) pills in your answer):\n\n")
	}
	for i, r := range recs {
		h := r.Hit
		citeID := fmt.Sprintf("s%d", i+1)
		fmt.Fprintf(&b, "[cite:%s] %s — %s\n", citeID, h.Title, h.URL)
		if zh {
			fmt.Fprintf(&b, "- 关联问题：%s\n", r.TraceProblem)
			fmt.Fprintf(&b, "- 推荐原因：%s\n", r.Reason)
			fmt.Fprintf(&b, "- 预期效果：%s\n", r.ExpectedEffect)
		} else {
			fmt.Fprintf(&b, "- Trace issue: %s\n", r.TraceProblem)
			fmt.Fprintf(&b, "- Why: %s\n", r.Reason)
			fmt.Fprintf(&b, "- Expected effect: %s\n", r.ExpectedEffect)
		}
		if h.Install != "" {
			fmt.Fprintf(&b, "- Install: %s\n", h.Install)
		}
		b.WriteString("\n")
	}
	if zh {
		b.WriteString("请在 ## 相关 Skill 推荐 小节用 GFM 表格输出：Skill | 关联问题 | 推荐原因 | 预期效果 | 安装命令；每行末尾用 [ClawHub](url) 引用。\n")
	} else {
		b.WriteString("Include a ## Related skill recommendations section as a GFM table: Skill | Issue | Why | Expected effect | Install; end each row with [ClawHub](url).\n")
	}
	b.WriteString("</trace_skill_recommendations>")
	return b.String()
}

func traceSkillRecommendInstruction(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "若系统注入了 <trace_skill_recommendations>，必须在回答中增加 ## 相关 Skill 推荐 表格，说明原因与预期效果，并用 [ClawHub](url) 引用官方链接。"
	}
	return "When <trace_skill_recommendations> is present, add a ## Related skill recommendations table with rationale, expected effect, and [ClawHub](url) citation pills."
}

func findingNeedsSkillEnrichment(f map[string]any) bool {
	if f == nil {
		return false
	}
	if _, ok := f["recommended_skill"]; ok {
		return false
	}
	t, _ := f["type"].(string)
	if strings.EqualFold(t, "install_skill") {
		return true
	}
	cat, _ := f["category"].(string)
	if strings.EqualFold(cat, "skill") {
		return true
	}
	title, _ := f["title"].(string)
	lower := strings.ToLower(title)
	if strings.Contains(title, "技能") || strings.Contains(lower, "skill") {
		return true
	}
	return false
}

func buildTraceSkillSearchQuery(ov *scopeOverview, chatCtx ChatContext, extra ...string) string {
	var parts []string
	if ov != nil && ov.Bundle != nil {
		if t := strings.TrimSpace(feature.TraceUserText(ov.Bundle)); t != "" {
			parts = append(parts, t)
		}
		if tk := strings.TrimSpace(ov.Bundle.Scope.ThreadKey); tk != "" {
			if hint := agentHintFromThreadKey(tk); hint != "" {
				parts = append(parts, hint)
			}
		}
	}
	if hint := agentHintFromThreadKey(chatCtx.ThreadKey); hint != "" {
		parts = append(parts, hint)
	}
	parts = append(parts, extra...)
	combined := strings.TrimSpace(strings.Join(parts, " "))
	if len(combined) > 600 {
		return combined[:600]
	}
	return combined
}

func buildTraceSkillSearchQueryFromOverview(ov *scopeOverview, extra ...string) string {
	return buildTraceSkillSearchQuery(ov, ChatContext{}, extra...)
}

func buildFindingSkillSearchQuery(ov *scopeOverview, chatCtx ChatContext, f map[string]any) string {
	var extra []string
	for _, k := range []string{"title", "root_cause", "strategy_summary", "rationale"} {
		if v, ok := f[k].(string); ok && strings.TrimSpace(v) != "" {
			extra = append(extra, v)
		}
	}
	return buildTraceSkillSearchQuery(ov, chatCtx, extra...)
}

func agentHintFromThreadKey(threadKey string) string {
	threadKey = strings.TrimSpace(threadKey)
	if threadKey == "" {
		return ""
	}
	parts := strings.Split(threadKey, ":")
	if len(parts) >= 2 && strings.EqualFold(parts[0], "agent") {
		return strings.ReplaceAll(parts[1], "_", " ")
	}
	return ""
}

func skillIssueFromFinding(locale string, f map[string]any) traceIssue {
	zh := locale == "zh-CN" || locale == "zh"
	title, _ := f["title"].(string)
	root, _ := f["root_cause"].(string)
	strategy, _ := f["strategy_summary"].(string)
	summary := title
	if root != "" {
		summary = root
	} else if strategy != "" {
		summary = strategy
	}
	reason := coalesceNonEmpty(strategy, root)
	if reason == "" {
		if zh {
			reason = "专用 Skill 可替代通用 tool 链，减少无效往返。"
		} else {
			reason = "A dedicated skill can replace generic tool chains and cut round-trips."
		}
	}
	effect := traceIssueEffect(zh, "capability")
	if v, ok := f["expected_effect"].(string); ok && strings.TrimSpace(v) != "" {
		effect = v
	}
	return traceIssue{
		Category:       "capability",
		Summary:        summary,
		Reason:         reason,
		ExpectedEffect: effect,
	}
}

func (a *Agent) searchBestSkillForQuery(
	ctx context.Context,
	chatCtx ChatContext,
	query string,
	skillHist map[string]int,
	state *loopState,
	seen map[string]struct{},
	issue traceIssue,
) *skillHitPublic {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	if seen == nil {
		seen = make(map[string]struct{})
	}

	if a.knowClient.Enabled() {
		result, err := a.knowClient.SearchSkills(ctx, chatCtx.ModelProfileID, query, 5)
		if err == nil {
			if state != nil && state.citations != nil && len(result.Citations) > 0 {
				state.citations.AddCitations(result.Citations)
			}
			for _, row := range result.Results {
				hit := a.normalizeSkillHit(ctx, skillRowFromKnowledge(row))
				key := skillHitKey(hit)
				if key == "" {
					continue
				}
				if _, ok := seen[key]; ok {
					continue
				}
				if skillHist != nil && skillHist[hit.Slug] > 0 {
					continue
				}
				seen[key] = struct{}{}
				hit.TraceProblem = issue.Summary
				hit.Reason = coalesceNonEmpty(hit.Summary, issue.Reason)
				hit.ExpectedEffect = issue.ExpectedEffect
				return &hit
			}
		}
	}

	if hit := a.skillHitFromClawHubSearch(ctx, query, skillHist, state, seen, issue); hit != nil {
		return hit
	}

	if sk := registry.Default().BestSkillMatch(query, skillHist); sk != nil {
		title := sk.TitleEN
		rationale := sk.RationaleEN
		if chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh" {
			if sk.TitleZH != "" {
				title = sk.TitleZH
			}
			if sk.RationaleZH != "" {
				rationale = sk.RationaleZH
			}
		}
		hit := a.skillHitFromRegistryEntry(ctx, *sk, title, rationale)
		key := skillHitKey(hit)
		if key == "" {
			return nil
		}
		if _, ok := seen[key]; ok {
			return nil
		}
		seen[key] = struct{}{}
		hit.TraceProblem = issue.Summary
		hit.Reason = coalesceNonEmpty(rationale, issue.Reason)
		hit.ExpectedEffect = issue.ExpectedEffect
		if state != nil && state.citations != nil {
			state.citations.AddCitation(a.normalizeSkillCitation(ctx, knowledgeclient.Citation{
				URL:     hit.URL,
				Title:   hit.Title,
				Snippet: rationale,
				Brand:   "clawhub",
				Source:  knowledgeclient.SourceClawHubSkills,
				Owner:   hit.Owner,
				Slug:    hit.Slug,
			}))
		}
		return &hit
	}
	return nil
}

func applySkillToFinding(f map[string]any, hit *skillHitPublic, locale string) {
	if f == nil || hit == nil {
		return
	}
	zh := locale == "zh-CN" || locale == "zh"
	f["recommended_skill"] = skillHitToMap(*hit)
	display := displaySkillTitle(*hit)
	if zh {
		f["title"] = fmt.Sprintf("安装 %s Skill", display)
	} else {
		f["title"] = fmt.Sprintf("Install %s skill", display)
	}
	if hit.Reason != "" {
		f["strategy_summary"] = hit.Reason
	}
	if hit.ExpectedEffect != "" {
		f["expected_effect"] = hit.ExpectedEffect
	}
	if hit.TraceProblem != "" {
		f["trace_problem"] = hit.TraceProblem
	}
}

func displaySkillTitle(hit skillHitPublic) string {
	if t := strings.TrimSpace(hit.Title); t != "" {
		return t
	}
	if hit.Slug != "" {
		return hit.Slug
	}
	return "ClawHub"
}

func skillHitToMap(hit skillHitPublic) map[string]any {
	return map[string]any{
		"title":           hit.Title,
		"slug":            hit.Slug,
		"owner":           hit.Owner,
		"url":             hit.URL,
		"summary":         hit.Summary,
		"install":         hit.Install,
		"reason":          hit.Reason,
		"expected_effect": hit.ExpectedEffect,
		"trace_problem":   hit.TraceProblem,
		"source":          hit.Source,
		"score":           hit.Score,
	}
}

func cloneFinding(f map[string]any) map[string]any {
	out := make(map[string]any, len(f))
	for k, v := range f {
		out[k] = v
	}
	return out
}

// enrichFindingsWithSkills searches the skills index and attaches concrete recommendations to analysis findings.
func (a *Agent) enrichFindingsWithSkills(
	ctx context.Context,
	chatCtx ChatContext,
	ov *scopeOverview,
	state *loopState,
	findings []map[string]any,
) ([]map[string]any, []skillHitPublic) {
	if a == nil || len(findings) == 0 {
		return findings, nil
	}
	skillHist := skillHistFromOverview(ov)
	seen := make(map[string]struct{})
	var hits []skillHitPublic
	out := make([]map[string]any, 0, len(findings))

	for _, f := range findings {
		item := cloneFinding(f)
		if findingNeedsSkillEnrichment(item) {
			query := buildFindingSkillSearchQuery(ov, chatCtx, item)
			issue := skillIssueFromFinding(chatCtx.Locale, item)
			if hit := a.searchBestSkillForQuery(ctx, chatCtx, query, skillHist, state, seen, issue); hit != nil {
				applySkillToFinding(item, hit, chatCtx.Locale)
				hits = append(hits, *hit)
			}
		}
		out = append(out, item)
	}

	if len(hits) == 0 && traceHasSkillGap(ov) {
		query := buildTraceSkillSearchQuery(ov, chatCtx)
		issue := traceIssue{
			Category:       "capability",
			Summary:        skillGapSummary(chatCtx.Locale),
			Reason:         skillGapReason(chatCtx.Locale),
			ExpectedEffect: traceIssueEffect(chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh", "capability"),
		}
		if hit := a.searchBestSkillForQuery(ctx, chatCtx, query, skillHist, state, seen, issue); hit != nil {
			hits = append(hits, *hit)
			for i := range out {
				if findingNeedsSkillEnrichment(out[i]) || findingMentionsGenericSkill(out[i]) {
					applySkillToFinding(out[i], hit, chatCtx.Locale)
					break
				}
			}
		}
	}
	return out, hits
}

func findingMentionsGenericSkill(f map[string]any) bool {
	if f == nil {
		return false
	}
	if _, ok := f["recommended_skill"]; ok {
		return false
	}
	for _, k := range []string{"title", "root_cause", "strategy_summary", "rationale"} {
		v, _ := f[k].(string)
		lower := strings.ToLower(v)
		if strings.Contains(v, "技能") || strings.Contains(lower, "skill") ||
			strings.Contains(v, "专用") || strings.Contains(lower, "generic agent") {
			return true
		}
	}
	return false
}

func skillGapSummary(locale string) string {
	if locale == "zh-CN" || locale == "zh" {
		return "通用 Agent 缺乏专用 Skill，导致不必要 tool 调用"
	}
	return "Generic agent lacks a dedicated skill, causing unnecessary tool calls"
}

func skillGapReason(locale string) string {
	if locale == "zh-CN" || locale == "zh" {
		return "任务语义与 ClawHub 专用 Skill 匹配，但当前 Agent 未安装或未调用。"
	}
	return "Task semantics match a ClawHub skill that is not installed or invoked."
}
