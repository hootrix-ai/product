package rules_test

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/rules"
)

func TestEvaluate_skillAndContextRules(t *testing.T) {
	bundle := &collector.FeatureBundle{
		Traces: []collector.TraceRow{{TraceID: "tr-1"}},
		Spans: []collector.SpanRow{
			{SpanID: "s1", Name: "user", SemanticKind: "LLM", Tokens: 100, InputSummary: "please review this pull request"},
			{SpanID: "s2", Name: "read", SemanticKind: "TOOL", Tokens: 90000},
			{SpanID: "s3", Name: "code-review", SemanticKind: "SKILL", Tokens: 5000},
			{SpanID: "s4", Name: "code-review", SemanticKind: "SKILL", Tokens: 5000},
			{SpanID: "s5", Name: "code-review", SemanticKind: "SKILL", Tokens: 5000},
		},
		Aggregates: struct {
			TokensByModel    map[string]int64 `json:"tokens_by_model"`
			ToolCallHist     map[string]int   `json:"tool_call_hist"`
			SkillCallHist    map[string]int   `json:"skill_call_hist"`
			SemanticKindHist map[string]int   `json:"semantic_kind_hist"`
		}{
			SkillCallHist: map[string]int{"code-review": 3},
			ToolCallHist:  map[string]int{"read": 1},
		},
	}
	snap := feature.Extract(bundle)
	hints := catalog.FallbackHints(bundle, snap)
	out := rules.NewEngine().Evaluate(snap, bundle, hints)
	seen := map[string]bool{}
	for _, rec := range out {
		seen[rec.RuleID] = true
	}
	if !seen["RuleContextBloat"] {
		t.Fatalf("missing RuleContextBloat: %+v", ruleIDs(out))
	}
	if !seen["RuleSkillOveruse"] {
		t.Fatalf("missing RuleSkillOveruse: %+v", ruleIDs(out))
	}
}

func TestEvaluate_skillRecommended(t *testing.T) {
	bundle := &collector.FeatureBundle{
		Traces: []collector.TraceRow{{TraceID: "tr-1"}},
		Spans: []collector.SpanRow{
			{SpanID: "s1", Name: "llm", SemanticKind: "LLM", Tokens: 500, InputSummary: "search the web for latest news"},
		},
	}
	snap := feature.Extract(bundle)
	hints := catalog.FallbackHints(bundle, snap)
	out := rules.NewEngine().Evaluate(snap, bundle, hints)
	found := false
	for _, rec := range out {
		if rec.RuleID == "RuleSkillRecommended" {
			found = true
			if !strings.Contains(rec.Title, "web-search") && !strings.Contains(rec.Title, "web") {
				t.Logf("title: %s", rec.Title)
			}
		}
	}
	if !found {
		t.Fatalf("expected RuleSkillRecommended among %v", ruleIDs(out))
	}
}

func ruleIDs(in []rules.PreRecommendation) []string {
	var ids []string
	for _, r := range in {
		ids = append(ids, r.RuleID)
	}
	return ids
}
