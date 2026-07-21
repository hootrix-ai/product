package playbook

import (
	"strings"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/rules"
)

// Generator builds three-part optimization reports from rule output.
type Generator struct{}

func NewGenerator() *Generator { return &Generator{} }

// BuildFromPre creates a complete AgentOptimizationReport for one pre-recommendation.
func BuildFromPre(pre rules.PreRecommendation, snap feature.Snapshot, card feature.TraceCard, bundle *collector.FeatureBundle, locale string, hints catalog.Hints) AgentOptimizationReport {
	ev := Extract(bundle, snap, card, hints)
	if locale == "" {
		locale = "zh-CN"
	}
	applyBusinessEvidence(&ev, pre.RuleID, locale)
	problem := buildProblem(pre, snap, ev, card, locale)
	strategy := buildStrategy(pre, ev, card, snap, locale)
	if pre.Rationale != "" {
		strategy.Rationale = pre.Rationale
		if strategy.Summary == "" || strategy.Summary == pre.Title {
			strategy.Summary = pre.Rationale
		}
	}
	steps := buildSteps(pre, snap, ev, card, locale)
	ApplyStepLevers(steps)

	source := "template"
	if ev.BusinessPattern != "" {
		source = "business"
	} else if usesRegistryPlaybook(pre.RuleID, steps) {
		source = "registry"
	}

	return AgentOptimizationReport{
		SchemaVersion:   SchemaVersion,
		RuleID:          pre.RuleID,
		Pillar:          pre.Pillar,
		Confidence:      pre.Confidence,
		AnalysisScope:   card.ScopeType,
		Problem:         problem,
		Strategy:        strategy,
		Steps:           steps,
		Source:          source,
		BusinessPattern: ev.BusinessPattern,
	}
}

func usesRegistryPlaybook(ruleID string, steps []OptimizationStep) bool {
	switch ruleID {
	case "RuleSkillRecommended", "RulePluginRecommended", "RuleSkillOveruse", "RuleContextBloat", "RuleSkillLoopEmptyTurn",
		"RuleThreadCostDrift", "RuleCrossTraceToolRepeat", "RuleThreadHighVolume",
		"RuleAgentCostHotspot", "RuleAgentReliability":
		return len(steps) > 0
	}
	for _, st := range steps {
		if strings.Contains(st.Title, "skill") || strings.Contains(st.Operation.CopyPayload, "openclaw skills install") {
			return true
		}
		if strings.Contains(st.Operation.CopyPayload, "Context 压缩") || strings.Contains(st.Operation.CopyPayload, "Context trim") {
			return true
		}
	}
	return false
}

// BuildAll generates reports for each pre-recommendation, keyed by rule_id.
func BuildAll(pre []rules.PreRecommendation, snap feature.Snapshot, card feature.TraceCard, bundle *collector.FeatureBundle, locale string, hints catalog.Hints) map[string]AgentOptimizationReport {
	out := make(map[string]AgentOptimizationReport, len(pre))
	for _, p := range pre {
		out[p.RuleID] = BuildFromPre(p, snap, card, bundle, locale, hints)
	}
	return out
}

// MatchPre finds the best matching PreRecommendation for an enriched recommendation.
func MatchPre(pre []rules.PreRecommendation, recType, title string) (rules.PreRecommendation, bool) {
	for _, p := range pre {
		if p.Type == recType {
			return p, true
		}
	}
	for _, p := range pre {
		if p.Title == title {
			return p, true
		}
	}
	if len(pre) > 0 {
		return pre[0], true
	}
	return rules.PreRecommendation{}, false
}
