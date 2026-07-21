package playbook

import (
	"fmt"

	"hootrix-main-backend/service/sage/registry"
)

// registrySteps converts catalog recipes into optimization steps.
func registrySteps(ruleID, platform, locale string, ev EvidencePack) []OptimizationStep {
	rendered := registry.Default().StepsFor(ruleID, platform, locale, registryTemplateVars(ev, locale))
	return optimizationStepsFromRendered(rendered)
}

func businessRegistrySteps(locale string, ev EvidencePack) []OptimizationStep {
	if ev.BusinessPattern == "" {
		return nil
	}
	bp := registry.Default().BusinessPlaybookByID(ev.BusinessPattern)
	if bp == nil {
		return nil
	}
	rendered := registry.Default().BusinessStepsFor(bp, locale, registryTemplateVars(ev, locale))
	return optimizationStepsFromRendered(rendered)
}

func optimizationStepsFromRendered(rendered []registry.RenderedStep) []OptimizationStep {
	if len(rendered) == 0 {
		return nil
	}
	out := make([]OptimizationStep, 0, len(rendered))
	for _, rs := range rendered {
		opKind := rs.Kind
		if opKind == "" && rs.Payload != "" {
			opKind = "edit_prompt"
		}
		out = append(out, OptimizationStep{
			StepID:      fmt.Sprintf("reg_step_%d", rs.Order),
			Order:       rs.Order,
			Title:       rs.Title,
			Description: rs.Explanation,
			RiskTier:    rs.RiskTier,
			ActionLabel: rs.Label,
			ActionID:    fmt.Sprintf("reg_step_%d", rs.Order),
			Lever:       LeverFromOperationKind(opKind),
			Operation: OperationSpec{
				Kind:        opKind,
				Target:      rs.Target,
				TargetFile:  rs.TargetFile,
				After:       rs.Payload,
				CopyPayload: rs.Payload,
			},
			ExpectedDelta: StepEffect{Explanation: rs.Explanation},
		})
	}
	return out
}

func registryTemplateVars(ev EvidencePack, locale string) registry.TemplateVars {
	zh := locale == "zh-CN" || locale == "zh"
	skillTitle := ev.RecommendedSkillTitle
	skillInstall := ev.RecommendedSkillInstall
	if ev.RecommendedSkillSlug != "" {
		if sk := registry.Default().SkillBySlug(ev.RecommendedSkillSlug); sk != nil {
			if zh && sk.TitleZH != "" {
				skillTitle = sk.TitleZH
			} else if skillTitle == "" {
				skillTitle = sk.TitleEN
			}
			if skillInstall == "" {
				skillInstall = sk.Install
			}
		} else if skillInstall == "" && ev.RecommendedSkillSlug != "" {
			skillInstall = "openclaw skills install clawhub:@openclaw/" + ev.RecommendedSkillSlug
		}
	}
	pluginTitle := ev.RecommendedPluginTitle
	pluginInstall := ev.RecommendedPluginInstall
	return registry.TemplateVars{
		SkillName:         ev.TopSkill,
		SkillCount:        ev.TopSkillCount,
		SkillTitle:        skillTitle,
		SkillInstall:      skillInstall,
		PluginTitle:       pluginTitle,
		PluginInstall:     pluginInstall,
		BloatSpanName:     ev.BloatSpanName,
		BloatSpanKind:     ev.BloatSpanKind,
		BloatSpanTokens:   ev.BloatSpanTokens,
		BloatSpanSharePct: ev.BloatSpanSharePct,
		TopRepeatedTool:   ev.TopRepeatedTool,
		AgentID:           ev.AgentID,
	}
}

// mergeRegistrySteps prepends/appends catalog steps into the built step list.
func mergeRegistrySteps(base []OptimizationStep, ruleID, platform, locale string, ev EvidencePack) []OptimizationStep {
	if bizSteps := businessRegistrySteps(locale, ev); len(bizSteps) > 0 {
		steps := reorderRegistrySteps(bizSteps)
		steps = prependEvidenceStep(steps, ev.TraceID, locale)
		return steps
	}

	regSteps := registrySteps(ruleID, platform, locale, ev)
	if len(regSteps) == 0 {
		return base
	}
	// For registry-first rules, replace generic copy steps with catalog recipes.
	switch ruleID {
	case "RuleSkillRecommended", "RulePluginRecommended", "RuleSkillOveruse", "RuleContextBloat", "RuleRepeatedToolCalls", "RuleExecLoop":
		steps := reorderRegistrySteps(regSteps)
		steps = prependEvidenceStep(steps, ev.TraceID, locale)
		return steps
	case "RuleSkillLoopEmptyTurn", "RuleThreadCostDrift", "RuleCrossTraceToolRepeat", "RuleThreadHighVolume", "RuleAgentCostHotspot", "RuleAgentReliability":
		if len(regSteps) > 0 {
			steps := reorderRegistrySteps(regSteps)
			steps = prependEvidenceStep(steps, ev.TraceID, locale)
			return steps
		}
	}
	// Augment token rules with targeted compression step from catalog.
	if ruleID == "RuleHighTokenUsage" && len(regSteps) > 0 && ev.BloatSpanName != "" {
		return insertAfterEvidence(base, regSteps[0])
	}
	return base
}

func reorderRegistrySteps(steps []OptimizationStep) []OptimizationStep {
	for i := range steps {
		steps[i].Order = i + 1
		steps[i].StepID = fmt.Sprintf("step_%d", i+1)
		steps[i].ActionID = fmt.Sprintf("step_%d_action", i+1)
	}
	return steps
}

func insertAfterEvidence(base []OptimizationStep, extra OptimizationStep) []OptimizationStep {
	if len(base) == 0 {
		return []OptimizationStep{extra}
	}
	out := make([]OptimizationStep, 0, len(base)+1)
	inserted := false
	nextOrder := 1
	for _, st := range base {
		if !inserted && st.Operation.Kind == "navigate" {
			out = append(out, st)
			extra.Order = nextOrder + 1
			extra.StepID = fmt.Sprintf("step_%d", extra.Order)
			extra.ActionID = fmt.Sprintf("step_%d_bloat", extra.Order)
			out = append(out, extra)
			inserted = true
			nextOrder = extra.Order
			continue
		}
		nextOrder++
		st.Order = nextOrder
		st.StepID = fmt.Sprintf("step_%d", st.Order)
		out = append(out, st)
	}
	if !inserted {
		extra.Order = len(out) + 1
		out = append(out, extra)
	}
	return out
}

func prependEvidenceStep(steps []OptimizationStep, traceID, locale string) []OptimizationStep {
	zh := locale == "zh-CN" || locale == "zh"
	label, title, desc := "View evidence", "Review evidence spans", "Inspect spans that triggered this recommendation"
	if zh {
		label, title, desc = "查看证据", "查看证据 Span", "查看触发此建议的 span 证据"
	}
	evidence := OptimizationStep{
		StepID: "step_0", Order: 0, Title: title, Description: desc,
		RiskTier: "read_only", ActionLabel: label, ActionID: "step_0_open_evidence",
		Operation: OperationSpec{
			Kind: "navigate", Target: "trace span",
			NavigateRoute: "/traces", NavigateParams: map[string]any{"trace_id": traceID},
		},
	}
	out := append([]OptimizationStep{evidence}, steps...)
	for i := range out {
		out[i].Order = i + 1
		out[i].StepID = fmt.Sprintf("step_%d", i+1)
		out[i].ActionID = fmt.Sprintf("step_%d_action", i+1)
	}
	return out
}

