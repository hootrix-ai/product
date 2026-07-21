package preview

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/rules"
)

// IssueBrief is a lightweight pre-analysis signal for the ROI hint UI.
type IssueBrief struct {
	RuleID   string `json:"rule_id"`
	Pillar   string `json:"pillar"`
	Title    string `json:"title"`
	Severity string `json:"severity"`
}

// Result is a fast rules-only scan (no LLM, no credits).
type Result struct {
	IssueCount      int          `json:"issue_count"`
	Issues          []IssueBrief `json:"issues"`
	CreditsRequired float64      `json:"credits_required"`
	HasSignals      bool         `json:"has_signals"`
	Hint            string       `json:"hint,omitempty"`
	Scope           string       `json:"scope,omitempty"`
	TotalTokens     int64        `json:"total_tokens,omitempty"`
	ToolCallCount   int          `json:"tool_call_count,omitempty"`
	TraceCount      int          `json:"trace_count,omitempty"`
}

// Analyze runs feature extraction + rules engine for pre-analysis preview.
func Analyze(ctx context.Context, col *collector.Client, ownerUserID, traceID, threadKey, agentID, locale string) (*Result, error) {
	if col == nil {
		return &Result{CreditsRequired: 1}, nil
	}
	q := url.Values{}
	if traceID != "" {
		q.Set("trace_id", traceID)
	}
	if threadKey != "" {
		q.Set("thread_key", threadKey)
	}
	if agentID != "" {
		q.Set("agent_id", agentID)
	}
	bundle, err := col.FeatureBundle(ctx, ownerUserID, q)
	if err != nil {
		return nil, err
	}
	snap := feature.Extract(bundle)
	hints := catalog.FallbackHints(bundle, snap)
	pre := rules.NewEngine().Evaluate(snap, bundle, hints)
	tm := feature.ExtractThreadMetrics(bundle)

	res := &Result{
		IssueCount:      len(pre),
		CreditsRequired: 1,
		HasSignals:      len(pre) > 0,
		Scope:           feature.AnalysisScope(bundle),
		TotalTokens:     snap.TotalTokens,
		ToolCallCount:   snap.ToolCallCount,
		TraceCount:      tm.TraceCount,
	}
	for _, p := range pre {
		res.Issues = append(res.Issues, IssueBrief{
			RuleID: p.RuleID, Pillar: p.Pillar, Title: p.Title,
			Severity: severityFor(p.RuleID, snap),
		})
	}
	res.Hint = buildHint(res, locale)
	return res, nil
}

func severityFor(ruleID string, snap feature.Snapshot) string {
	switch ruleID {
	case "RuleSecurityRisk":
		return "critical"
	case "RuleHighTokenUsage":
		if snap.TotalTokens >= 100000 {
			return "critical"
		}
		return "high"
	case "RuleExecLoop", "RuleErrors", "RuleThreadErrorStreak":
		return "high"
	case "RuleThreadCostDrift", "RuleCrossTraceToolRepeat", "RuleAgentCostHotspot":
		return "high"
	default:
		return "medium"
	}
}

func buildHint(res *Result, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if !res.HasSignals {
		if zh {
			return "暂未检测到明显异常；深度分析可给出更完整的优化报告。"
		}
		return "No strong signals yet; deep analysis can still produce a full optimization report."
	}
	if zh {
		return "深度分析将运行规则与 LLM 分析，并在对话中以文字总结优化建议。费用按所选模型 token 用量计费。"
	}
	return "Deep analysis delivers a three-part report: problem, strategy, and steps. Billed by model token usage."
}

// ThreadTraceCount returns trace count in thread over the last 7 days.
func ThreadTraceCount(ctx context.Context, col *collector.Client, ownerUserID, threadKey string) int {
	if col == nil || threadKey == "" {
		return 0
	}
	now := time.Now().UTC()
	since := now.Add(-7 * 24 * time.Hour).UnixMilli()
	until := now.UnixMilli()
	q := url.Values{}
	q.Set("thread_key", threadKey)
	q.Set("since_ms", strconv.FormatInt(since, 10))
	q.Set("until_ms", strconv.FormatInt(until, 10))
	bundle, err := col.FeatureBundle(ctx, ownerUserID, q)
	if err != nil || bundle == nil {
		return 0
	}
	return len(bundle.Traces)
}
