package runtime

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

type scopeOverview struct {
	JSON            string
	Tier            string
	Truncated       bool
	IOCharLimit     int
	EstimatedTokens int
	Bundle          *collector.FeatureBundle
	Card            feature.TraceCard
}

func (a *Agent) loadScopeOverview(ctx context.Context, chatCtx ChatContext) (*scopeOverview, error) {
	key := scopeSessionKey(chatCtx)
	if a.scopeSessions != nil && key != "" {
		if ov, ok := a.scopeSessions.GetOverview(key); ok {
			return ov, nil
		}
	}
	ov, err := a.loadScopeOverviewFresh(ctx, chatCtx)
	if err != nil || ov == nil {
		return ov, err
	}
	if a.scopeSessions != nil && key != "" {
		a.scopeSessions.SetOverview(key, ov)
	}
	return ov, nil
}

func (a *Agent) loadScopeOverviewFresh(ctx context.Context, chatCtx ChatContext) (*scopeOverview, error) {
	agentID := scopedAgentID(chatCtx)
	if a.col == nil || (chatCtx.TraceID == "" && chatCtx.ThreadKey == "" && agentID == "") {
		return nil, nil
	}
	q := url.Values{}
	if chatCtx.TraceID != "" {
		q.Set("trace_id", chatCtx.TraceID)
	}
	if chatCtx.ThreadKey != "" {
		q.Set("thread_key", chatCtx.ThreadKey)
	}
	if agentID != "" {
		q.Set("agent_id", agentID)
	}
	bundle, err := a.col.FeatureBundle(ctx, chatCtx.OwnerUserID, q)
	if err != nil {
		return nil, err
	}
	snap := feature.Extract(bundle)
	card := feature.BuildTraceCard(bundle, snap)

	profile := a.resolveProfile(chatCtx)
	budgetTokens := feature.ComputeOverviewBudgetTokens(profile.EffectiveContextTokens())
	sized := feature.BuildBudgetAwareOverview(bundle, card, budgetTokens, chatCtx.Locale)

	return &scopeOverview{
		JSON:            marshalOverviewCard(sized.Overview),
		Tier:            card.CompressionTier,
		Truncated:       sized.HasTruncations,
		IOCharLimit:     sized.Limit,
		EstimatedTokens: sized.EstimatedTokens,
		Bundle:          bundle,
		Card:            card,
	}, nil
}

func formatUserMessageWithOverview(locale, userMsg string, ov *scopeOverview) string {
	if ov == nil || strings.TrimSpace(ov.JSON) == "" {
		return userMsg
	}
	zh := locale == "zh-CN" || locale == "zh"
	var header string
	if zh {
		header = "## 当前范围 Trace 摘要（overview）\n\n"
		if ov.Truncated {
			header += fmt.Sprintf("摘要含截断（trace_card tier=%s，span_tree io_limit=%d）。字段含 [TRUNCATED] 或 drill_down_hint 时用 read_span、scan 或 search 展开后再下结论。\n\n", ov.Tier, ov.IOCharLimit)
		} else {
			header += "摘要为完整 tier（trace_card FULL + span_tree 无截断），可优先据此回答，不必重复 get_trace_card。\n"
			header += "token 字段语义：tokens=总 token（input+output）；input/prompt token 排名用 trace_card.top_input_token_spans 或 span_tree 的 prompt_tokens；勿将 tokens 当作 input token。\n\n"
		}
	} else {
		header = "## Scoped trace overview\n\n"
		if ov.Truncated {
			header += fmt.Sprintf("Overview has truncations (trace_card tier=%s, span_tree io_limit=%d). Use read_span, scan, or search when fields have [TRUNCATED] or drill_down_hint.\n\n", ov.Tier, ov.IOCharLimit)
		} else {
			header += "Overview is complete (FULL trace_card + untruncated span_tree) — answer from it when possible; skip redundant get_trace_card.\n"
			header += "Token semantics: tokens = total (input+output); for input/prompt token ranking use trace_card.top_input_token_spans or span_tree prompt_tokens — never treat tokens as input-only.\n\n"
		}
	}
	return header + "---BEGIN OVERVIEW---\n" + ov.JSON + "\n---END OVERVIEW---\n\n" + userMsg
}

func overviewSectionForSystem(locale string, ov *scopeOverview) string {
	if ov == nil {
		return ""
	}
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return fmt.Sprintf("首条用户消息已内嵌 scoped overview（trace_card tier=%s，span_tree io_limit=%d，truncated=%v，~%d tokens）。",
			ov.Tier, ov.IOCharLimit, ov.Truncated, ov.EstimatedTokens)
	}
	return fmt.Sprintf("First user message includes scoped overview (trace_card tier=%s, span_tree io_limit=%d, truncated=%v, ~%d tokens).",
		ov.Tier, ov.IOCharLimit, ov.Truncated, ov.EstimatedTokens)
}
