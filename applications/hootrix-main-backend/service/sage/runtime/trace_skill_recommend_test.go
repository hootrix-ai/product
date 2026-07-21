package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

func TestTraceHasActionableIssues(t *testing.T) {
	if traceHasActionableIssues(nil) {
		t.Fatal("nil overview should not have issues")
	}
	ov := &scopeOverview{
		Card: feature.TraceCard{
			FailedSteps: []feature.FailedStep{{Name: "tool_exec", Error: "timeout"}},
		},
	}
	if !traceHasActionableIssues(ov) {
		t.Fatal("failed steps should be actionable")
	}
	clean := &scopeOverview{Card: feature.TraceCard{TotalTokens: 100}}
	if traceHasActionableIssues(clean) {
		t.Fatal("clean trace should not have issues")
	}
}

func TestDetectTraceIssues_failedStep(t *testing.T) {
	ov := &scopeOverview{
		Card: feature.TraceCard{
			FailedSteps: []feature.FailedStep{
				{Name: "fetch_email", Error: "connection timeout"},
			},
		},
	}
	issues := detectTraceIssues(ov, "zh-CN")
	if len(issues) == 0 {
		t.Fatal("expected issues")
	}
	if issues[0].SearchQuery == "" {
		t.Fatalf("expected search query, got %+v", issues[0])
	}
}

func TestDetectTraceIssues_redundantTool(t *testing.T) {
	ov := &scopeOverview{
		Card: feature.TraceCard{
			RedundantTools: []feature.RedundantTool{{ToolName: "exec", Count: 4}},
		},
	}
	issues := detectTraceIssues(ov, "en")
	found := false
	for _, iss := range issues {
		if iss.Category == "redundancy" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected redundancy issue, got %+v", issues)
	}
}

func TestDetectTraceIssues_registryMatch(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Spans = []collector.SpanRow{{
		Name:         "user",
		InputSummary: "please review this pull request diff",
	}}
	ov := &scopeOverview{Bundle: bundle}
	issues := detectTraceIssues(ov, "en")
	found := false
	for _, iss := range issues {
		if iss.Category == "capability" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected capability issue from registry match, got %+v", issues)
	}
}

func TestFormatTraceSkillRecommendBlock(t *testing.T) {
	block := formatTraceSkillRecommendBlock("zh-CN", []traceSkillRecommendation{{
		Hit: skillHitPublic{
			Title:   "Web Search",
			URL:     "https://clawhub.ai/openclaw/skills/web-search",
			Install: "openclaw skills install clawhub:@openclaw/web-search",
		},
		TraceProblem:   "tool exec 重复调用",
		Reason:         "检索类任务",
		ExpectedEffect: "减少往返",
	}})
	if !strings.Contains(block, "<trace_skill_recommendations>") {
		t.Fatalf("missing wrapper: %s", block)
	}
	if !strings.Contains(block, "Web Search") || !strings.Contains(block, "关联问题") {
		t.Fatalf("unexpected block: %s", block)
	}
}

func TestSkillQueryFromError(t *testing.T) {
	if got := skillQueryFromError("span", "rate limit exceeded"); got != "rate limit backoff" {
		t.Fatalf("got %q", got)
	}
}

func TestSkillQueryFromToolName(t *testing.T) {
	if got := skillQueryFromToolName("browser_fetch"); got != "web search browser" {
		t.Fatalf("got %q", got)
	}
}
