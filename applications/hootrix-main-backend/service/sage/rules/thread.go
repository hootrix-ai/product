package rules

import (
	"fmt"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

func evaluateThreadRules(snap feature.Snapshot, tm feature.ThreadMetrics, bundle *collector.FeatureBundle, baseMetrics map[string]any) []PreRecommendation {
	if !feature.IsThreadScope(bundle) || tm.TraceCount < 2 {
		return nil
	}
	ref := scopeRef(bundle)
	var out []PreRecommendation

	if tm.TokenGrowthRatio >= 1.4 && tm.TraceCount >= 3 {
		delta := int64(float64(snap.TotalTokens) * 0.2)
		out = append(out, PreRecommendation{
			RuleID: "RuleThreadCostDrift", Type: "trim_context", Pillar: "cost", Category: "thread",
			Title: "会话后期 token 暴涨，建议压缩 history", Rationale: fmt.Sprintf(
				"本会话 %d 次 run，后期 token 约为前期的 %.1f 倍，history 可能在多轮对话中膨胀。",
				tm.TraceCount, tm.TokenGrowthRatio,
			),
			Confidence: 0.76, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"token_delta": map[string]any{"point": -delta, "low": -delta * 2, "high": -delta / 2}},
			EvidenceRefs: threadTraceEvidence(bundle, 3),
			Actions:      defaultOptimizationActions(bundle, "history_trim"),
		})
	}

	if tm.CrossTraceToolRepeats > 0 && tm.TopCrossTraceTool != "" {
		tool := tm.TopCrossTraceTool
		out = append(out, PreRecommendation{
			RuleID: "RuleCrossTraceToolRepeat", Type: "merge_tools", Pillar: "efficiency", Category: "thread",
			Title: fmt.Sprintf("跨 run 重复调用 %s", tool), Rationale: fmt.Sprintf(
				"工具 %q 在本会话多个 run 中共调用 %d 次，应启用会话级缓存或合并读取。",
				tool, tm.TopCrossTraceToolCount,
			),
			Confidence: 0.78, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"latency_delta_ms": map[string]any{"point": -int64(tm.TopCrossTraceToolCount) * 60, "low": -int64(tm.TopCrossTraceToolCount) * 150, "high": -int64(tm.TopCrossTraceToolCount) * 20}},
			EvidenceRefs: threadTraceEvidence(bundle, 3),
			Actions:      defaultOptimizationActions(bundle, "thread_tool_cache"),
		})
	}

	if tm.TraceCount >= 5 && snap.TotalTokens >= 50000 {
		out = append(out, PreRecommendation{
			RuleID: "RuleThreadHighVolume", Type: "trim_context", Pillar: "cost", Category: "thread",
			Title: "高活跃会话，建议会话级 compaction", Rationale: fmt.Sprintf(
				"本会话已有 %d 次 run、累计 %s tokens，应启用 session compaction 或 turn 上限。",
				tm.TraceCount, formatInt(snap.TotalTokens),
			),
			Confidence: 0.73, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"token_delta": map[string]any{"point": -int64(float64(snap.TotalTokens) * 0.25)}},
			EvidenceRefs: threadTraceEvidence(bundle, 2),
			Actions:      defaultOptimizationActions(bundle, "session_compaction"),
		})
	}

	if tm.ErrorTraceCount >= 2 {
		out = append(out, PreRecommendation{
			RuleID: "RuleThreadErrorStreak", Type: "reduce_react_steps", Pillar: "effectiveness", Category: "thread",
			Title: "会话内多次 run 失败", Rationale: fmt.Sprintf(
				"本会话 %d/%d 次 run 含错误，任务可能在同一会话中反复失败。",
				tm.ErrorTraceCount, tm.TraceCount,
			),
			Confidence: 0.74, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"error_rate_delta": map[string]any{"point": -0.15}},
			EvidenceRefs: threadTraceEvidence(bundle, 3),
			Actions:      defaultOptimizationActions(bundle, "thread_retry_guard"),
		})
	}

	_ = ref
	return out
}

func evaluateAgentRules(snap feature.Snapshot, am feature.AgentMetrics, bundle *collector.FeatureBundle, baseMetrics map[string]any) []PreRecommendation {
	if feature.AnalysisScope(bundle) != "agent" || am.TraceCount < 3 {
		return nil
	}
	agent := am.AgentID
	if agent == "" {
		agent = "agent"
	}
	var out []PreRecommendation

	if snap.TotalTokens >= 80000 || am.TraceCount >= 10 {
		out = append(out, PreRecommendation{
			RuleID: "RuleAgentCostHotspot", Type: "change_routing", Pillar: "cost", Category: "agent",
			Title: fmt.Sprintf("Agent %q 近期消耗偏高", agent), Rationale: fmt.Sprintf(
				"近窗内 %d 个 thread、%d 次 run，累计 %s tokens，建议检查 routing/thinking 默认值。",
				am.ThreadCount, am.TraceCount, formatInt(snap.TotalTokens),
			),
			Confidence: 0.72, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"token_delta": map[string]any{"point": -int64(float64(snap.TotalTokens) * 0.3)}},
			EvidenceRefs: threadTraceEvidence(bundle, 3),
			Actions:      defaultOptimizationActions(bundle, "agent_routing"),
		})
	}

	if am.ErrorTraceCount >= 2 && float64(am.ErrorTraceCount)/float64(am.TraceCount) >= 0.2 {
		out = append(out, PreRecommendation{
			RuleID: "RuleAgentReliability", Type: "reduce_react_steps", Pillar: "effectiveness", Category: "agent",
			Title: fmt.Sprintf("Agent %q 错误率偏高", agent), Rationale: fmt.Sprintf(
				"%d/%d run 含错误，建议统一 retry 策略与 tool 超时。",
				am.ErrorTraceCount, am.TraceCount,
			),
			Confidence: 0.71, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"error_rate_delta": map[string]any{"point": -0.12}},
			EvidenceRefs: threadTraceEvidence(bundle, 3),
			Actions:      defaultOptimizationActions(bundle, "agent_retry_policy"),
		})
	}
	return out
}

func threadTraceEvidence(b *collector.FeatureBundle, n int) []EvidenceRef {
	if b == nil {
		return nil
	}
	var refs []EvidenceRef
	for i, tr := range b.Traces {
		if i >= n {
			break
		}
		refs = append(refs, EvidenceRef{RefType: "trace", RefID: tr.TraceID, Label: tr.TraceID})
	}
	return refs
}

func formatInt(n int64) string {
	return fmt.Sprintf("%d", n)
}
