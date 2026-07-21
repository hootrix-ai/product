package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/turn"
)

type contextNeedLLMResponse struct {
	NeedKnowledge bool   `json:"need_knowledge"`
	NeedSkills    bool   `json:"need_skills"`
	Reason        string `json:"reason"`
}

func buildContextObservation(chatCtx ChatContext, userMsg string, ov *scopeOverview) turn.ContextObservation {
	obs := turn.ContextObservation{
		Scoped:          isScopedChat(chatCtx),
		OverviewPresent: ov != nil,
		Intent:          turn.ResolveIntent(chatCtx, userMsg),
	}
	if ov != nil {
		obs.OverviewTruncated = ov.Truncated
		obs.HasActionableIssues = traceHasActionableIssues(ov)
	}
	return obs
}

func (a *Agent) resolveContextNeed(
	ctx context.Context,
	chatCtx ChatContext,
	userMsg string,
	ov *scopeOverview,
	onUsage func(llm.UsageMeta),
	onEvent func(string, any) error,
	meta *StreamMeta,
) turn.ContextNeed {
	obs := buildContextObservation(chatCtx, userMsg, ov)
	need := turn.JudgeContextNeed(chatCtx, userMsg, obs)

	if need.NeedsLLMJudge(a.llmWouldRun(chatCtx.ModelProfileID)) {
		if onEvent != nil && meta != nil {
			_ = emitStep(onEvent, meta, "context_judge", stepLabel(chatCtx.Locale, "context_judge"), "running", "llm")
		}
		if judged, ok := a.llmJudgeContextNeed(ctx, chatCtx, userMsg, obs, ov, onUsage); ok {
			need = judged
		}
		if onEvent != nil && meta != nil {
			_ = emitStep(onEvent, meta, "context_judge", stepLabel(chatCtx.Locale, "context_judge"), "done", "llm")
		}
	}
	return need
}

func (a *Agent) llmJudgeContextNeed(
	ctx context.Context,
	chatCtx ChatContext,
	userMsg string,
	obs turn.ContextObservation,
	ov *scopeOverview,
	onUsage func(llm.UsageMeta),
) (turn.ContextNeed, bool) {
	if a == nil || a.llm == nil {
		return turn.ContextNeed{}, false
	}
	sys := contextJudgeSystemPrompt(chatCtx.Locale)
	user := contextJudgeUserPayload(chatCtx, userMsg, obs, ov)
	msgs := []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": user},
	}
	raw, usage, err := a.llm.Complete(ctx, chatCtx.ModelProfileID, msgs, 128, 0)
	if onUsage != nil && usage.Billable() {
		onUsage(usage)
	}
	if err != nil || strings.TrimSpace(raw) == "" {
		return turn.ContextNeed{}, false
	}
	var out contextNeedLLMResponse
	if err := json.Unmarshal([]byte(extractJSONObject(raw)), &out); err != nil {
		return turn.ContextNeed{}, false
	}
	return turn.ContextNeed{
		Knowledge:     out.NeedKnowledge,
		Skills:        out.NeedSkills,
		KnowledgeConf: 0.85,
		SkillsConf:    0.85,
	}, true
}

func contextJudgeSystemPrompt(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return `你是 Sage 的上下文编排器。根据用户问题与已加载的 trace 摘要，判断是否需要额外预取：
- need_knowledge：OpenClaw/ClawHub 产品文档、安装配置、技能目录类问题才为 true；纯 trace 调试（超时、慢、报错）为 false。
- need_skills：仅当用户明确要 skill/插件推荐或优化安装，且 trace 有问题可修复时为 true；纯「为什么 timeout/慢/失败」为 false。
只输出 JSON：{"need_knowledge":bool,"need_skills":bool,"reason":"..."}`
	}
	return `You are Sage's context orchestrator. Given the user question and loaded trace summary, decide prefetch needs:
- need_knowledge: true only for OpenClaw/ClawHub product docs, install/setup, skill catalog questions; false for pure trace debugging (timeout, slow, errors).
- need_skills: true only when the user wants skill/plugin recommendations or optimization installs AND the trace has fixable issues; false for pure "why timeout/slow/failed" questions.
Reply with JSON only: {"need_knowledge":bool,"need_skills":bool,"reason":"..."}`
}

func contextJudgeUserPayload(chatCtx ChatContext, userMsg string, obs turn.ContextObservation, ov *scopeOverview) string {
	payload := map[string]any{
		"user_message":          userMsg,
		"intent":                obs.Intent,
		"scoped":                obs.Scoped,
		"overview_present":      obs.OverviewPresent,
		"overview_truncated":    obs.OverviewTruncated,
		"has_actionable_issues": obs.HasActionableIssues,
		"overview_summary":      overviewSummaryForJudge(ov),
	}
	b, _ := json.Marshal(payload)
	return string(b)
}

func overviewSummaryForJudge(ov *scopeOverview) string {
	if ov == nil {
		return ""
	}
	card := ov.Card
	parts := []string{
		fmt.Sprintf("tier=%s truncated=%v", card.CompressionTier, ov.Truncated),
		fmt.Sprintf("tool_calls=%d error_spans=%d", card.ToolCallCount, card.ErrorSpanCount),
	}
	if len(card.FailedSteps) > 0 {
		parts = append(parts, fmt.Sprintf("failed_steps=%d", len(card.FailedSteps)))
	}
	if len(card.RedundantTools) > 0 {
		parts = append(parts, fmt.Sprintf("redundant_tools=%d", len(card.RedundantTools)))
	}
	return strings.Join(parts, "; ")
}

func extractJSONObject(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") {
		raw = strings.TrimPrefix(raw, "```json")
		raw = strings.TrimPrefix(raw, "```")
		raw = strings.TrimSuffix(raw, "```")
		raw = strings.TrimSpace(raw)
	}
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start >= 0 && end > start {
		return raw[start : end+1]
	}
	return raw
}
