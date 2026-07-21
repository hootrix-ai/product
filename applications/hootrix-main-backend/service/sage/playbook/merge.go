package playbook

import (
	"strings"
)

// LLMEnrichment optional fields from LLM analysis merged into template report.
type LLMEnrichment struct {
	ProblemHeadline    string            `json:"problem_headline,omitempty"`
	RootCause          string            `json:"root_cause,omitempty"`
	Symptoms           []string          `json:"symptoms,omitempty"`
	StrategySummary    string            `json:"strategy_summary,omitempty"`
	StrategyDirections []string          `json:"strategy_directions,omitempty"`
	StepNotes          []StepNote        `json:"step_notes,omitempty"`
}

// StepNote per-step LLM refinement.
type StepNote struct {
	Order       int    `json:"order"`
	Description string `json:"description,omitempty"`
	After       string `json:"after,omitempty"`
}

// MergeFromLLM overlays LLM text onto a template report; steps structure is preserved.
func MergeFromLLM(report AgentOptimizationReport, en LLMEnrichment) AgentOptimizationReport {
	templateHeadline := report.Problem.Headline
	templateSymptoms := append([]string(nil), report.Problem.Symptoms...)
	templateDirections := append([]string(nil), report.Strategy.Directions...)

	if en.ProblemHeadline != "" && !isTechnicalUserText(en.ProblemHeadline) {
		report.Problem.Headline = en.ProblemHeadline
	}
	if en.RootCause != "" && !isTechnicalUserText(en.RootCause) {
		report.Problem.RootCause = en.RootCause
	}
	if len(en.Symptoms) > 0 && !symptomsTechnical(en.Symptoms) {
		report.Problem.Symptoms = en.Symptoms
	}
	if en.StrategySummary != "" && !isTechnicalUserText(en.StrategySummary) {
		report.Strategy.Summary = en.StrategySummary
	}
	if len(en.StrategyDirections) > 0 && !symptomsTechnical(en.StrategyDirections) {
		report.Strategy.Directions = en.StrategyDirections
	}
	if isTechnicalUserText(report.Problem.Headline) {
		report.Problem.Headline = templateHeadline
	}
	if symptomsTechnical(report.Problem.Symptoms) {
		report.Problem.Symptoms = templateSymptoms
	}
	if symptomsTechnical(report.Strategy.Directions) {
		report.Strategy.Directions = templateDirections
	}
	for _, note := range en.StepNotes {
		for i := range report.Steps {
			if report.Steps[i].Order != note.Order {
				continue
			}
			if note.Description != "" {
				report.Steps[i].Description = note.Description
			}
			if note.After != "" {
				report.Steps[i].Operation.After = note.After
				report.Steps[i].Operation.CopyPayload = note.After
			}
		}
	}
	if en.ProblemHeadline != "" || en.StrategySummary != "" || len(en.StepNotes) > 0 {
		report.Source = "llm_enriched"
	}
	return report
}

// EnrichmentFromRecommendation maps llm EnrichedRecommendation optional fields.
func EnrichmentFromMap(r map[string]any) LLMEnrichment {
	var en LLMEnrichment
	if v, ok := r["problem_headline"].(string); ok {
		en.ProblemHeadline = strings.TrimSpace(v)
	}
	if v, ok := r["root_cause"].(string); ok {
		en.RootCause = strings.TrimSpace(v)
	}
	if v, ok := r["strategy_summary"].(string); ok {
		en.StrategySummary = strings.TrimSpace(v)
	}
	if arr, ok := r["symptoms"].([]any); ok {
		for _, x := range arr {
			if s, ok := x.(string); ok && s != "" {
				en.Symptoms = append(en.Symptoms, s)
			}
		}
	}
	if arr, ok := r["strategy_directions"].([]any); ok {
		for _, x := range arr {
			if s, ok := x.(string); ok && s != "" {
				en.StrategyDirections = append(en.StrategyDirections, s)
			}
		}
	}
	if arr, ok := r["step_notes"].([]any); ok {
		for _, x := range arr {
			m, ok := x.(map[string]any)
			if !ok {
				continue
			}
			note := StepNote{}
			if o, ok := m["order"].(float64); ok {
				note.Order = int(o)
			}
			if d, ok := m["description"].(string); ok {
				note.Description = d
			}
			if a, ok := m["after"].(string); ok {
				note.After = a
			}
			if note.Order > 0 {
				en.StepNotes = append(en.StepNotes, note)
			}
		}
	}
	return en
}
