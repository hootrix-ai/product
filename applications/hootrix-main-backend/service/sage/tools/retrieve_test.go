package tools

import (
	"testing"

	"hootrix-main-backend/service/sage/turn"
)

func TestRankTools_timeoutScoped(t *testing.T) {
	in := RetrieveInput{
		Context: turn.Context{TraceID: "t1", Locale: "zh-CN"},
		Plan:    turn.ExecutionPlan{},
		UserMsg: "为什么 timeout？",
	}
	families := RankFamilies(in)
	if !containsFamily(families, FamilyCollector) {
		t.Fatalf("expected collector family, got %v", families)
	}
	if containsFamily(families, FamilyDiscovery) && familyRank(families, FamilyDiscovery) < familyRank(families, FamilyCollector) {
		t.Fatalf("discovery should rank below collector for timeout: %v", families)
	}

	names := RankTools(in)
	if !containsName(names, NameErrorSummary) && !containsName(names, NameLatencyStats) {
		t.Fatalf("expected error/latency tools, got %v", names)
	}
	if containsName(names, NameSearchSkills) || containsName(names, NameSearchKnowledge) {
		t.Fatalf("timeout should not expose skill/knowledge tools, got %v", names)
	}
	if len(names) > maxCandidateTools {
		t.Fatalf("too many candidates: %d", len(names))
	}
}

func TestRankTools_timeoutPrefersErrorOverLatency(t *testing.T) {
	in := RetrieveInput{
		Context: turn.Context{TraceID: "t1"},
		Plan:    turn.ExecutionPlan{},
		UserMsg: "why did this trace timeout?",
	}
	names := RankTools(in)
	if !containsName(names, NameErrorSummary) {
		t.Fatalf("expected error summary, got %v", names)
	}
	if containsName(names, NameLatencyStats) {
		t.Fatalf("latency should be excluded for pure timeout query, got %v", names)
	}
}

func TestRankTools_slowPrefersLatencyOverError(t *testing.T) {
	in := RetrieveInput{
		Context: turn.Context{TraceID: "t1"},
		Plan:    turn.ExecutionPlan{},
		UserMsg: "which span is slowest p95 latency",
	}
	names := RankTools(in)
	if !containsName(names, NameLatencyStats) {
		t.Fatalf("expected latency stats, got %v", names)
	}
	if containsName(names, NameErrorSummary) {
		t.Fatalf("error summary should be excluded for pure latency query, got %v", names)
	}
}

func TestRankTools_scanExcludedWithoutCache(t *testing.T) {
	in := RetrieveInput{
		Context: turn.Context{TraceID: "t1"},
		Plan:    turn.ExecutionPlan{},
		UserMsg: "search for tool errors in trace",
	}
	names := RankToolsWithState(in, RetrieveState{CacheSeeded: false})
	if containsName(names, NameScan) || containsName(names, NameSearch) {
		t.Fatalf("scan/search should need cache, got %v", names)
	}
}

func TestRankTools_scanIncludedAfterTraceCard(t *testing.T) {
	in := RetrieveInput{
		Context: turn.Context{TraceID: "t1"},
		Plan:    turn.ExecutionPlan{},
		UserMsg: "search for tool errors in trace",
	}
	state := RetrieveState{
		CacheSeeded: true,
		CalledTools: map[string]int{NameTraceCard: 1},
	}
	names := RankToolsWithState(in, state)
	if !containsName(names, NameSearch) {
		t.Fatalf("expected search after trace card, got %v", names)
	}
}

func TestRankTools_downweightsRepeatedWorkspaceTool(t *testing.T) {
	in := RetrieveInput{
		Context: turn.Context{Locale: "en"},
		Plan:    turn.ExecutionPlan{},
		UserMsg: "top traces and cost trends",
	}
	first := RankToolsWithState(in, RetrieveState{})
	second := RankToolsWithState(in, RetrieveState{
		CalledTools: map[string]int{NameTopTraces: 2},
	})
	if len(first) == 0 {
		t.Fatal("expected first rank")
	}
	if containsName(second, NameTopTraces) && len(second) > 1 && second[0] == NameTopTraces {
		t.Fatalf("repeated top_traces should not stay top ranked: %v", second)
	}
}

func TestRankTools_planToolHintBoost(t *testing.T) {
	in := RetrieveInput{
		Context: turn.Context{TraceID: "t1"},
		Plan:    turn.ExecutionPlan{},
		UserMsg: "investigate this trace",
	}
	names := RankToolsWithState(in, RetrieveState{
		PlanToolHints: []string{NameReadSpan},
		CacheSeeded:   true,
	})
	if !containsName(names, NameReadSpan) {
		t.Fatalf("expected read_span with hint, got %v", names)
	}
}

func TestRankTools_productInstall(t *testing.T) {
	in := RetrieveInput{
		Context: turn.Context{Locale: "zh-CN"},
		Plan:    turn.ExecutionPlan{},
		UserMsg: "怎么安装 openclaw？",
	}
	names := RankTools(in)
	if !containsName(names, NameSearchKnowledge) {
		t.Fatalf("expected knowledge tool, got %v", names)
	}
}

func TestRankTools_topTraces(t *testing.T) {
	in := RetrieveInput{
		Context: turn.Context{Locale: "en"},
		Plan:    turn.ExecutionPlan{},
		UserMsg: "which traces cost the most tokens",
	}
	names := RankTools(in)
	if !containsName(names, NameTopTraces) {
		t.Fatalf("expected get_top_traces, got %v", names)
	}
}

func TestSpecsForNames_subset(t *testing.T) {
	specs := SpecsForNames(turn.Context{TraceID: "t1"}, turn.ExecutionPlan{}, []string{NameScan, NameSearch})
	if len(specs) != 2 {
		t.Fatalf("got %d specs", len(specs))
	}
}

func containsFamily(list []Family, f Family) bool {
	for _, x := range list {
		if x == f {
			return true
		}
	}
	return false
}

func familyRank(list []Family, f Family) int {
	for i, x := range list {
		if x == f {
			return i
		}
	}
	return len(list)
}

func containsName(list []string, name string) bool {
	for _, x := range list {
		if x == name {
			return true
		}
	}
	return false
}
