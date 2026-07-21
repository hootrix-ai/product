package playbook

import (
	"sort"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/rules"
)

// EnrichRecommendations merges template playbooks into LLM recommendations so validated
// output carries pinpointed optimal fixes (copy-paste patches, levers, directions).
func EnrichRecommendations(
	recs []llm.EnrichedRecommendation,
	reports map[string]AgentOptimizationReport,
	pre []rules.PreRecommendation,
	targetRef, locale string,
) []llm.EnrichedRecommendation {
	if len(recs) == 0 {
		return recs
	}
	_ = targetRef
	_ = locale
	out := make([]llm.EnrichedRecommendation, 0, len(recs))
	for _, rec := range recs {
		matched, ok := MatchPre(pre, rec.Type, rec.Title)
		if !ok {
			out = append(out, rec)
			continue
		}
		report := reports[matched.RuleID]
		report = MergeFromLLM(report, llmEnrichmentFromRec(rec))
		rec = fillRecFromReport(rec, report)
		out = append(out, rec)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Confidence > out[j].Confidence
	})
	return out
}

func llmEnrichmentFromRec(rec llm.EnrichedRecommendation) LLMEnrichment {
	return LLMEnrichment{
		ProblemHeadline:    rec.ProblemHeadline,
		RootCause:          rec.RootCause,
		Symptoms:           rec.Symptoms,
		StrategySummary:    rec.StrategySummary,
		StrategyDirections: rec.StrategyDirections,
		StepNotes:          stepNotesFromLLMRec(rec.StepNotes),
	}
}

func stepNotesFromLLMRec(notes []llm.StepNote) []StepNote {
	out := make([]StepNote, 0, len(notes))
	for _, n := range notes {
		if n.Order <= 0 {
			continue
		}
		out = append(out, StepNote{Order: n.Order, Description: n.Description, After: n.After})
	}
	return out
}

func fillRecFromReport(rec llm.EnrichedRecommendation, report AgentOptimizationReport) llm.EnrichedRecommendation {
	if rec.ProblemHeadline == "" && report.Problem.Headline != "" {
		rec.ProblemHeadline = report.Problem.Headline
	}
	if rec.Title == "" && report.Problem.Headline != "" {
		rec.Title = report.Problem.Headline
	}
	if rec.RootCause == "" && report.Problem.RootCause != "" {
		rec.RootCause = report.Problem.RootCause
	}
	if len(rec.Symptoms) == 0 && len(report.Problem.Symptoms) > 0 {
		rec.Symptoms = append([]string(nil), report.Problem.Symptoms...)
	}
	if rec.StrategySummary == "" && report.Strategy.Summary != "" {
		rec.StrategySummary = report.Strategy.Summary
	}
	if len(rec.StrategyDirections) == 0 && len(report.Strategy.Directions) > 0 {
		rec.StrategyDirections = append([]string(nil), report.Strategy.Directions...)
	}
	if rec.Rationale == "" && report.Strategy.Summary != "" {
		rec.Rationale = report.Strategy.Summary
	}

	if len(rec.StepNotes) == 0 {
		rec.StepNotes = stepNotesFromReportSteps(report.Steps)
	} else {
		rec.StepNotes = mergeStepNotes(rec.StepNotes, report.Steps)
	}

	if rec.Category == "" && report.Pillar != "" {
		rec.Category = report.Pillar
	}
	return rec
}

func stepNotesFromReportSteps(steps []OptimizationStep) []llm.StepNote {
	out := make([]llm.StepNote, 0, len(steps))
	for _, st := range steps {
		if st.Operation.Kind == "navigate" {
			continue
		}
		payload := strings.TrimSpace(st.Operation.CopyPayload)
		if payload == "" {
			payload = strings.TrimSpace(st.Operation.After)
		}
		if payload == "" && strings.TrimSpace(st.Description) == "" {
			continue
		}
		out = append(out, llm.StepNote{
			Order:       st.Order,
			Description: firstNonEmpty(st.Title, st.Description),
			After:       payload,
		})
	}
	return out
}

func mergeStepNotes(existing []llm.StepNote, steps []OptimizationStep) []llm.StepNote {
	byOrder := make(map[int]llm.StepNote, len(existing))
	for _, n := range existing {
		if n.Order > 0 {
			byOrder[n.Order] = n
		}
	}
	for _, st := range steps {
		if st.Operation.Kind == "navigate" {
			continue
		}
		payload := strings.TrimSpace(st.Operation.CopyPayload)
		if payload == "" {
			payload = strings.TrimSpace(st.Operation.After)
		}
		n, ok := byOrder[st.Order]
		if !ok {
			if payload != "" || st.Description != "" {
				byOrder[st.Order] = llm.StepNote{
					Order:       st.Order,
					Description: firstNonEmpty(st.Title, st.Description),
					After:       payload,
				}
			}
			continue
		}
		if strings.TrimSpace(n.After) == "" && payload != "" {
			n.After = payload
		}
		if strings.TrimSpace(n.Description) == "" {
			n.Description = firstNonEmpty(st.Title, st.Description)
		}
		byOrder[st.Order] = n
	}
	out := make([]llm.StepNote, 0, len(byOrder))
	for _, n := range byOrder {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

// BestFixPatch returns the first copy-paste patch from enriched step notes.
func BestFixPatch(notes []llm.StepNote) (description, patch string) {
	for _, n := range notes {
		if p := strings.TrimSpace(n.After); p != "" {
			return strings.TrimSpace(n.Description), p
		}
	}
	return "", ""
}
