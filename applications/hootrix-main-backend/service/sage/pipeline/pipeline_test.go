package pipeline

import (
	"testing"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/rules"
)

func TestNormalizeAnalysis_fallsBackToPreRules(t *testing.T) {
	pre := []rules.PreRecommendation{{
		RuleID: "RuleHighTokenUsage", Type: "trim_context", Pillar: "cost", Title: "压缩上下文",
		Confidence: 0.7, Actions: []rules.Action{{ActionID: "open_evidence", Kind: "navigate"}},
	}}
	analysis := &llm.AnalysisOutput{
		SafetyFlags:     []string{"llm_parse_failed"},
		Recommendations: nil,
	}
	out := normalizeAnalysis(analysis, pre)
	if len(out.Recommendations) != 1 {
		t.Fatalf("expected 1 recommendation, got %+v", out.Recommendations)
	}
	if out.Recommendations[0].Title != "压缩上下文" {
		t.Fatalf("unexpected title: %q", out.Recommendations[0].Title)
	}
}

func TestValidateAnalysis_clampsAndDropsEmpty(t *testing.T) {
	analysis := &llm.AnalysisOutput{
		Recommendations: []llm.EnrichedRecommendation{
			{Title: "  ok  ", Confidence: 1.5},
			{Title: "   ", Confidence: 0.5},
		},
		SafetyFlags: []string{"a", "a"},
	}
	out := validateAnalysis(analysis)
	if len(out.Recommendations) != 1 {
		t.Fatalf("expected 1 rec, got %d", len(out.Recommendations))
	}
	if out.Recommendations[0].Confidence != 1 {
		t.Fatalf("confidence clamped: %v", out.Recommendations[0].Confidence)
	}
	if len(out.SafetyFlags) != 1 {
		t.Fatalf("deduped flags: %v", out.SafetyFlags)
	}
}
