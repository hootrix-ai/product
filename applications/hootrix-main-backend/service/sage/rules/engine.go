package rules

import (
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

// PreRecommendation rule-engine output before LLM enrichment.
type PreRecommendation struct {
	RuleID       string         `json:"rule_id"`
	Type         string         `json:"type"`
	Pillar       string         `json:"pillar"`
	Category     string         `json:"category"`
	Title        string         `json:"title"`
	Rationale    string         `json:"rationale"`
	Confidence   float64        `json:"confidence"`
	MetricsBefore map[string]any `json:"metrics_before"`
	EstAfter     map[string]any `json:"estimated_metrics_after"`
	EvidenceRefs []EvidenceRef  `json:"evidence_refs"`
	Actions      []Action       `json:"actions"`
}

type EvidenceRef struct {
	RefType string `json:"ref_type"`
	RefID   string `json:"ref_id"`
	Label   string `json:"label"`
}

type Action struct {
	ActionID  string         `json:"action_id"`
	Kind      string         `json:"kind"`
	LabelZH   string         `json:"label_zh"`
	LabelEN   string         `json:"label_en"`
	RiskTier  string         `json:"risk_tier"`
	Payload   map[string]any `json:"payload"`
	Preview   string         `json:"preview"`
}

type Engine struct{}

func NewEngine() *Engine { return &Engine{} }

func (e *Engine) Evaluate(snap feature.Snapshot, bundle *collector.FeatureBundle, hints catalog.Hints) []PreRecommendation {
	var out []PreRecommendation
	baseMetrics := snap.MetricsMap()
	tm := feature.ExtractThreadMetrics(bundle)
	am := feature.ExtractAgentMetrics(bundle)
	if tm.TraceCount > 0 {
		baseMetrics["trace_count"] = tm.TraceCount
		baseMetrics["token_growth_ratio"] = tm.TokenGrowthRatio
	}
	if am.AgentID != "" {
		baseMetrics["agent_id"] = am.AgentID
		baseMetrics["agent_thread_count"] = am.ThreadCount
	}

	if snap.DuplicateInputPairs >= 2 || snap.AgentLoopRatio > 0.3 {
		delta := int64(float64(snap.TotalTokens) * 0.15)
		out = append(out, PreRecommendation{
			RuleID: "RuleSkillLoopEmptyTurn", Type: "trim_context", Pillar: "effectiveness", Category: "skill",
			Title: "裁剪重复对话历史，减少空转", Rationale: "检测到重复 history 段或 AGENT_LOOP 占比较高。",
			Confidence: 0.78, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"token_delta": map[string]any{"point": -delta, "low": -delta * 2, "high": -delta / 2}},
			EvidenceRefs: topSpanEvidence(bundle, 2),
			Actions:      defaultOptimizationActions(bundle, "prompt_patch"),
		})
	}
	if snap.ToolCallCount > 15 {
		out = append(out, PreRecommendation{
			RuleID: "RuleToolAbuse", Type: "merge_tools", Pillar: "efficiency", Category: "tool",
			Title: "合并或收敛 Tool 调用", Rationale: fmt.Sprintf("单 trace tool 调用 %d 次，可能存在滥用。", snap.ToolCallCount),
			Confidence: 0.75, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"latency_delta_ms": map[string]any{"point": -500, "low": -1200, "high": -200}},
			EvidenceRefs: toolEvidence(bundle),
			Actions:      defaultOptimizationActions(bundle, "tool_merge_draft"),
		})
	}
	if snap.TaskComplexity < 0.35 && highCostModel(snap) {
		out = append(out, PreRecommendation{
			RuleID: "RuleModelOverkill", Type: "change_routing", Pillar: "cost", Category: "router",
			Title: "简单任务可降级到更小模型", Rationale: "任务复杂度较低但使用了高成本模型分布。",
			Confidence: 0.7, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"token_delta": map[string]any{"point": -int64(float64(snap.TotalTokens) * 0.4), "low": -int64(float64(snap.TotalTokens)*0.5), "high": -int64(float64(snap.TotalTokens)*0.2)}},
			EvidenceRefs: []EvidenceRef{{RefType: "aggregate", RefID: "tokens_by_model", Label: "model mix"}},
			Actions: append(defaultOptimizationActions(bundle, "routing_config"),
				Action{ActionID: "download_file", Kind: "download_file", LabelZH: "下载路由配置草稿", LabelEN: "Download routing draft", RiskTier: "low",
					Payload: map[string]any{"format": "yaml", "filename": "routing-draft.yaml", "content": "# Suggested routing\nsimple_tasks:\n  model: gpt-4o-mini\n"},
					Preview: "需人工审核后应用"}),
		})
	}
	if snap.ErrorSpanCount > 0 {
		out = append(out, PreRecommendation{
			RuleID: "RuleErrors", Type: "reduce_react_steps", Pillar: "effectiveness", Category: "reliability",
			Title: "排查错误 span 并减少无效重试", Rationale: fmt.Sprintf("发现 %d 个错误 span。", snap.ErrorSpanCount),
			Confidence: 0.72, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"error_rate_delta": map[string]any{"point": -0.1}},
			EvidenceRefs: errorEvidence(bundle),
			Actions: []Action{
				{ActionID: "open_evidence", Kind: "navigate", LabelZH: "查看错误 Trace", LabelEN: "View errors", RiskTier: "read_only",
					Payload: map[string]any{"route": "/traces", "trace_id": firstTraceID(bundle)}},
			},
		})
	}
	if snap.TotalTokens >= 10000 {
		delta := int64(float64(snap.TotalTokens) * 0.2)
		rationale := fmt.Sprintf("累计 %d tokens，建议审查 system/history 与 Tool 回传体积。", snap.TotalTokens)
		if feature.IsThreadScope(bundle) {
			rationale = fmt.Sprintf("本会话累计 %d tokens（%d 次 run），建议启用 session compaction。", snap.TotalTokens, tm.TraceCount)
		}
		out = append(out, PreRecommendation{
			RuleID: "RuleHighTokenUsage", Type: "trim_context", Pillar: "cost", Category: "context",
			Title: "压缩高 Token 消耗的上下文", Rationale: rationale,
			Confidence: 0.74, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"token_delta": map[string]any{"point": -delta, "low": -delta * 2, "high": -delta / 2}},
			EvidenceRefs: topSpanEvidence(bundle, 3),
			Actions:      defaultOptimizationActions(bundle, "context_trim"),
		})
	}
	for name, count := range snap.ToolCallHist {
		if count < 4 {
			continue
		}
		out = append(out, PreRecommendation{
			RuleID: "RuleRepeatedToolCalls", Type: "merge_tools", Pillar: "efficiency", Category: "tool",
			Title: fmt.Sprintf("合并重复的 %s 调用", name), Rationale: fmt.Sprintf("工具 %q 被调用 %d 次，可能存在重复读取。", name, count),
			Confidence: 0.76, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"latency_delta_ms": map[string]any{"point": -int64(count) * 80, "low": -int64(count) * 200, "high": -int64(count) * 30}},
			EvidenceRefs: toolEvidence(bundle),
			Actions:      defaultOptimizationActions(bundle, "tool_merge_draft"),
		})
		break
	}
	if bundle != nil && bundle.AuditSummary.LoopAlerts > 0 {
		out = append(out, PreRecommendation{
			RuleID: "RuleExecLoop", Type: "reduce_react_steps", Pillar: "efficiency", Category: "tool",
			Title: "终止 exec/命令循环", Rationale: fmt.Sprintf("检测到 %d 条 loop 告警，Agent 可能在重复执行相同命令。", bundle.AuditSummary.LoopAlerts),
			Confidence: 0.77, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{"latency_delta_ms": map[string]any{"point": -int64(snap.DurationMs) / 3, "low": -int64(snap.DurationMs) / 2, "high": -int64(snap.DurationMs) / 5}},
			EvidenceRefs: execLoopEvidence(bundle),
			Actions:      defaultOptimizationActions(bundle, "exec_loop_guard"),
		})
	}
	out = append(out, evaluateSkillRules(snap, bundle, baseMetrics, hints)...)
	out = append(out, evaluatePluginRules(snap, bundle, baseMetrics, hints)...)
	out = append(out, evaluateThreadRules(snap, tm, bundle, baseMetrics)...)
	out = append(out, evaluateAgentRules(snap, am, bundle, baseMetrics)...)
	if hasSecurityRisk(bundle) {
		out = append(out, PreRecommendation{
			RuleID: "RuleSecurityRisk", Type: "harden_security", Pillar: "security", Category: "security",
			Title: "拦截敏感路径访问", Rationale: "检测到敏感资源访问或安全风险标记，建议添加 denylist 与审计。",
			Confidence: 0.8, MetricsBefore: baseMetrics,
			EstAfter:   map[string]any{"security_posture": map[string]any{"point": 1.0}},
			EvidenceRefs: securityEvidence(bundle),
			Actions: []Action{
				{ActionID: "open_evidence", Kind: "navigate", LabelZH: "查看审计证据", LabelEN: "View audit evidence", RiskTier: "read_only",
					Payload: map[string]any{"route": "/traces", "trace_id": firstTraceID(bundle)}},
			},
		})
	}
	return dedupePreRecommendations(out)
}

func dedupePreRecommendations(in []PreRecommendation) []PreRecommendation {
	seen := map[string]struct{}{}
	out := make([]PreRecommendation, 0, len(in))
	for _, rec := range in {
		if _, ok := seen[rec.RuleID]; ok {
			continue
		}
		seen[rec.RuleID] = struct{}{}
		out = append(out, rec)
	}
	return out
}

func highCostModel(s feature.Snapshot) bool {
	for model := range s.TokensByModel {
		m := model
		if containsHighCost(m) {
			return true
		}
	}
	return s.TotalTokens > 10000
}

func containsHighCost(model string) bool {
	m := strings.ToLower(model)
	for _, h := range []string{"gpt-4", "claude-3-opus", "o1", "o3"} {
		if strings.Contains(m, h) {
			return true
		}
	}
	return false
}

func firstTraceID(b *collector.FeatureBundle) string {
	if b == nil || len(b.Traces) == 0 {
		return ""
	}
	return b.Traces[0].TraceID
}

func topSpanEvidence(b *collector.FeatureBundle, n int) []EvidenceRef {
	if b == nil {
		return nil
	}
	var refs []EvidenceRef
	for i, sp := range b.Spans {
		if i >= n {
			break
		}
		refs = append(refs, EvidenceRef{RefType: "span", RefID: sp.SpanID, Label: sp.Name})
	}
	return refs
}

func toolEvidence(b *collector.FeatureBundle) []EvidenceRef {
	return topSpanEvidence(b, 3)
}

func errorEvidence(b *collector.FeatureBundle) []EvidenceRef {
	if b == nil {
		return nil
	}
	var refs []EvidenceRef
	for _, sp := range b.Spans {
		if sp.Error != "" {
			refs = append(refs, EvidenceRef{RefType: "span", RefID: sp.SpanID, Label: sp.Name})
			if len(refs) >= 3 {
				break
			}
		}
	}
	return refs
}

func execLoopEvidence(b *collector.FeatureBundle) []EvidenceRef {
	if b == nil {
		return nil
	}
	var refs []EvidenceRef
	for _, sp := range b.Spans {
		n := strings.ToLower(strings.TrimSpace(sp.Name))
		if n != "exec" && n != "bash" && n != "shell" {
			continue
		}
		refs = append(refs, EvidenceRef{RefType: "span", RefID: sp.SpanID, Label: sp.Name})
		if len(refs) >= 3 {
			break
		}
	}
	return refs
}

func securityEvidence(b *collector.FeatureBundle) []EvidenceRef {
	if b == nil {
		return nil
	}
	var refs []EvidenceRef
	for _, sp := range b.Spans {
		in := strings.ToLower(sp.InputSummary + " " + sp.OutputSummary)
		if strings.Contains(in, ".ssh") || strings.Contains(in, ".env") || strings.Contains(in, "secret") || strings.Contains(in, "credential") {
			refs = append(refs, EvidenceRef{RefType: "span", RefID: sp.SpanID, Label: sp.Name})
			if len(refs) >= 3 {
				break
			}
		}
	}
	if len(refs) > 0 {
		return refs
	}
	for _, f := range b.AuditSummary.TopRiskFlags {
		refs = append(refs, EvidenceRef{RefType: "audit", RefID: f, Label: f})
	}
	return refs
}

func hasSecurityRisk(b *collector.FeatureBundle) bool {
	if b == nil {
		return false
	}
	if len(b.AuditSummary.TopRiskFlags) > 0 {
		for _, f := range b.AuditSummary.TopRiskFlags {
			fl := strings.ToLower(f)
			if strings.Contains(fl, "secret") || strings.Contains(fl, "exfil") || strings.Contains(fl, "risk") {
				return true
			}
		}
	}
	for _, sp := range b.Spans {
		in := strings.ToLower(sp.InputSummary + " " + sp.OutputSummary)
		for _, p := range []string{".ssh", "id_rsa", ".env", "credentials"} {
			if strings.Contains(in, p) {
				return true
			}
		}
	}
	return false
}
