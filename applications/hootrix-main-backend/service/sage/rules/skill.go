package rules

import (
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/registry"
)

func evaluateSkillRules(snap feature.Snapshot, bundle *collector.FeatureBundle, baseMetrics map[string]any, hints catalog.Hints) []PreRecommendation {
	var out []PreRecommendation
	skillHist := skillCallHist(bundle)
	if skillHist == nil {
		skillHist = map[string]int{}
	}

	for name, count := range skillHist {
		if count < 3 {
			continue
		}
		out = append(out, PreRecommendation{
			RuleID: "RuleSkillOveruse", Type: "trim_context", Pillar: "efficiency", Category: "skill",
			Title: fmt.Sprintf("收敛重复 skill %q 调用", name),
			Rationale: fmt.Sprintf("Skill %q 被调用 %d 次，可能存在空转或重复输入。", name, count),
			Confidence: 0.74, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{
				"token_delta":      map[string]any{"point": -int64(float64(snap.TotalTokens) * 0.1)},
				"latency_delta_ms": map[string]any{"point": -int64(count) * 100},
			},
			EvidenceRefs: skillEvidence(bundle, name),
			Actions:      defaultOptimizationActions(bundle, "skill_loop_guard"),
		})
		break
	}

	traceText := feature.TraceUserText(bundle)
	if topSkill, topCount := feature.TopSkillFromHist(skillHist); topCount >= 3 {
		_ = topSkill
	} else if res := resolveSkillRecommendation(hints, traceText, skillHist); res != nil {
		out = append(out, PreRecommendation{
			RuleID: "RuleSkillRecommended", Type: "install_skill", Pillar: "effectiveness", Category: "skill",
			Title: fmt.Sprintf("推荐安装 skill：%s", res.Title),
			Rationale: catalogRationale(res),
			Confidence: res.Confidence, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{
				"latency_delta_ms": map[string]any{"point": -400, "low": -900, "high": -150},
			},
			EvidenceRefs: topSpanEvidence(bundle, 1),
			Actions:      defaultOptimizationActions(bundle, "skill_install"),
		})
	}

	diag := feature.AnalyzeCompression(bundle, snap)
	if diag.NeedsContextTrim {
		b := diag.TopBloat[0]
		out = append(out, PreRecommendation{
			RuleID: "RuleContextBloat", Type: "trim_context", Pillar: "cost", Category: "context",
			Title: fmt.Sprintf("压缩 %q 上下文膨胀", b.Name),
			Rationale: fmt.Sprintf("Span %q（%s）占 trace token 约 %.0f%%，建议针对性压缩。",
				b.Name, b.Kind, b.SharePct),
			Confidence: 0.79, MetricsBefore: baseMetrics,
			EstAfter: map[string]any{
				"token_delta": map[string]any{
					"point": -int64(float64(snap.TotalTokens) * b.SharePct / 100 * 0.6),
				},
			},
			EvidenceRefs: []EvidenceRef{{RefType: "span", RefID: b.SpanID, Label: b.Name}},
			Actions:      defaultOptimizationActions(bundle, "context_trim_targeted"),
		})
	}

	return out
}

func evaluatePluginRules(snap feature.Snapshot, bundle *collector.FeatureBundle, baseMetrics map[string]any, hints catalog.Hints) []PreRecommendation {
	if hints.Plugin == nil || !hints.Plugin.OK(0.5) {
		return nil
	}
	res := hints.Plugin
	return []PreRecommendation{{
		RuleID: "RulePluginRecommended", Type: "install_plugin", Pillar: "effectiveness", Category: "plugin",
		Title: fmt.Sprintf("推荐安装 plugin：%s", res.Title),
		Rationale: catalogRationale(res),
		Confidence: res.Confidence, MetricsBefore: baseMetrics,
		EstAfter: map[string]any{
			"latency_delta_ms": map[string]any{"point": -300, "low": -700, "high": -100},
		},
		EvidenceRefs: topSpanEvidence(bundle, 1),
		Actions:      defaultOptimizationActions(bundle, "plugin_install"),
	}}
}

func resolveSkillRecommendation(hints catalog.Hints, traceText string, skillHist map[string]int) *catalog.ResolveResult {
	if hints.Skill != nil && hints.Skill.OK(0.5) {
		return hints.Skill
	}
	if sk := registry.Default().BestSkillMatch(traceText, skillHist); sk != nil {
		title := sk.TitleZH
		if title == "" {
			title = sk.TitleEN
		}
		install := sk.Install
		if install == "" {
			install = catalog.SkillInstallCmd("openclaw", sk.Slug)
		}
		return &catalog.ResolveResult{
			Kind: catalog.KindSkill, Source: catalog.SourceFallback,
			Slug: sk.Slug, Owner: "openclaw", Title: title,
			Rationale: skillRationale(sk, traceText), Install: install, Confidence: 0.68,
		}
	}
	return nil
}

func catalogRationale(res *catalog.ResolveResult) string {
	if res == nil {
		return ""
	}
	if res.Rationale != "" {
		return res.Rationale
	}
	if res.Kind == catalog.KindPlugin {
		return fmt.Sprintf("任务语义匹配 plugin %q，建议安装扩展。", res.Name)
	}
	return fmt.Sprintf("任务语义匹配 skill %q，但 trace 中未检测到该 skill 调用。", res.Slug)
}

func skillRationale(sk *registry.SkillEntry, _ string) string {
	if sk.RationaleZH != "" {
		return sk.RationaleZH
	}
	if sk.RationaleEN != "" {
		return sk.RationaleEN
	}
	return fmt.Sprintf("任务语义匹配 skill %q，但 trace 中未检测到该 skill 调用。", sk.Slug)
}

func skillCallHist(bundle *collector.FeatureBundle) map[string]int {
	if bundle == nil {
		return nil
	}
	return copyIntMap(bundle.Aggregates.SkillCallHist)
}

func copyIntMap(m map[string]int) map[string]int {
	out := map[string]int{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

func skillEvidence(bundle *collector.FeatureBundle, skillName string) []EvidenceRef {
	if bundle == nil {
		return nil
	}
	var refs []EvidenceRef
	for _, sp := range bundle.Spans {
		if !strings.EqualFold(sp.Name, skillName) && !strings.Contains(strings.ToLower(sp.Name), strings.ToLower(skillName)) {
			continue
		}
		refs = append(refs, EvidenceRef{RefType: "span", RefID: sp.SpanID, Label: sp.Name})
		if len(refs) >= 3 {
			break
		}
	}
	return refs
}
