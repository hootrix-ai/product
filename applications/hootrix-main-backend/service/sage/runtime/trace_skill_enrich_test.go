package runtime

import (
	"testing"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

func TestFindingNeedsSkillEnrichment(t *testing.T) {
	if !findingNeedsSkillEnrichment(map[string]any{"type": "install_skill", "title": "x"}) {
		t.Fatal("install_skill should need enrichment")
	}
	if findingNeedsSkillEnrichment(map[string]any{"recommended_skill": map[string]any{"title": "x"}}) {
		t.Fatal("already enriched should skip")
	}
	if !findingNeedsSkillEnrichment(map[string]any{"title": "技能安装"}) {
		t.Fatal("技能安装 title should need enrichment")
	}
}

func TestBuildTraceSkillSearchQuery_agentHint(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Scope.ThreadKey = "agent:xiaohongshu_ai:subagent:abc"
	bundle.Spans = []collector.SpanRow{{InputSummary: "organize my email inbox", Name: "user"}}
	ov := &scopeOverview{Bundle: bundle, Card: feature.TraceCard{ToolCallCount: 5}}
	q := buildTraceSkillSearchQuery(ov, ChatContext{ThreadKey: "agent:xiaohongshu_ai:subagent:abc"})
	if q == "" {
		t.Fatal("expected query")
	}
	if !containsAll(q, "organize", "xiaohongshu") {
		t.Fatalf("query missing context: %q", q)
	}
}

func TestTraceHasSkillGap(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Spans = []collector.SpanRow{{InputSummary: "task", Name: "user"}}
	ov := &scopeOverview{
		Bundle: bundle,
		Card:   feature.TraceCard{ToolCallCount: 4},
	}
	if !traceHasSkillGap(ov) {
		t.Fatal("expected skill gap")
	}
	bundle.Aggregates.SkillCallHist = map[string]int{"notion": 2}
	ov2 := &scopeOverview{Bundle: bundle, Card: feature.TraceCard{ToolCallCount: 4}}
	if traceHasSkillGap(ov2) {
		t.Fatal("skill hist should clear gap")
	}
}

func TestApplySkillToFinding(t *testing.T) {
	f := map[string]any{"title": "技能安装", "type": "install_skill"}
	hit := &skillHitPublic{
		Title:          "Email Assistant",
		Slug:           "email",
		URL:            "https://clawhub.ai/openclaw/skills/email",
		Install:        "openclaw skills install clawhub:@openclaw/email",
		Reason:         "matches email task",
		ExpectedEffect: "fewer tool round-trips",
	}
	applySkillToFinding(f, hit, "zh-CN")
	if f["recommended_skill"] == nil {
		t.Fatal("expected recommended_skill")
	}
	if title, _ := f["title"].(string); title == "技能安装" {
		t.Fatalf("title should be updated, got %q", title)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !containsFoldTest(s, p) {
			return false
		}
	}
	return true
}

func containsFoldTest(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		(len(s) > 0 && len(sub) > 0 && indexFoldTest(s, sub) >= 0))
}

func indexFoldTest(s, sub string) int {
	ls, lsub := len(s), len(sub)
	for i := 0; i <= ls-lsub; i++ {
		match := true
		for j := 0; j < lsub; j++ {
			ca, cb := s[i+j], sub[j]
			if ca >= 'A' && ca <= 'Z' {
				ca += 'a' - 'A'
			}
			if cb >= 'A' && cb <= 'Z' {
				cb += 'a' - 'A'
			}
			if ca != cb {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
