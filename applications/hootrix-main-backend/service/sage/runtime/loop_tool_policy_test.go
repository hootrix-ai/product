package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/llm"
	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/tools"
	"hootrix-main-backend/service/sage/turn"
)

func TestLoopState_toolPolicyInitAndWhitelist(t *testing.T) {
	state := newLoopState(nil, 0)
	in := buildRetrieveInput(
		ChatContext{TraceID: "t1", Locale: "en"},
		turn.ExecutionPlan{},
		"why timeout?",
	)
	state.initToolPolicy(in)
	if !state.isToolAllowed(tools.NameErrorSummary) && !state.isToolAllowed(tools.NameLatencyStats) {
		t.Fatalf("allowed: %v", state.allowedTools.Names())
	}
	if state.isToolAllowed(tools.NameSearchSkills) {
		t.Fatalf("search_skills should not be allowed for timeout: %v", state.allowedTools.Names())
	}
}

func TestLoopState_toolsForRound_excludesScanWithoutCache(t *testing.T) {
	state := newLoopState(nil, 0)
	in := buildRetrieveInput(
		ChatContext{TraceID: "t1", Locale: "en"},
		turn.ExecutionPlan{},
		"find errors in trace",
	)
	state.initToolPolicy(in)
	specs := state.toolsForRound(0)
	for _, spec := range specs {
		name, _ := spec["function"].(map[string]any)["name"].(string)
		if name == tools.NameScan || name == tools.NameSearch {
			t.Fatalf("scan/search should not appear without cache: %s in %d specs", name, len(specs))
		}
	}
}

func TestLoopState_toolsForRound_includesScanAfterCache(t *testing.T) {
	state := newLoopState(newScopeEntityCache(), 0)
	state.overviewSeeded = true
	state.cache.put("trace", "t1", map[string]any{"ok": true})
	in := buildRetrieveInput(
		ChatContext{TraceID: "t1", Locale: "en"},
		turn.ExecutionPlan{},
		"search tool output in trace",
	)
	state.initToolPolicy(in)
	specs := state.toolsForRound(1)
	found := false
	for _, spec := range specs {
		fn, _ := spec["function"].(map[string]any)
		if fn["name"] == tools.NameSearch {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected search in round tools")
	}
}

func TestLoopState_alwaysAllowExecutionTool(t *testing.T) {
	state := newLoopState(nil, 0)
	in := buildRetrieveInput(
		ChatContext{Locale: "en"},
		turn.ExecutionPlan{},
		"hello",
	)
	state.initToolPolicy(in, tools.NameDailyCost)
	if !state.isToolAllowed(tools.NameDailyCost) {
		t.Fatal("execution tool should always be allowed")
	}
}

func TestFilterAllowedToolCalls(t *testing.T) {
	allowed := tools.NewAllowedSet("search", "read_span")
	calls := []llm.ToolCall{
		{Name: "search", Arguments: `{}`},
		{Name: "search_skills", Arguments: `{}`},
	}
	var rejected []string
	out := filterAllowedToolCalls(calls, allowed, func(name string) { rejected = append(rejected, name) })
	if len(out) != 1 || out[0].Name != "search" {
		t.Fatalf("got %+v", out)
	}
	if len(rejected) != 1 || rejected[0] != "search_skills" {
		t.Fatalf("rejected: %v", rejected)
	}
}

func TestLoopState_recordRejectedAndAttachMeta(t *testing.T) {
	state := newLoopState(nil, 0)
	state.initToolPolicy(buildRetrieveInput(
		ChatContext{TraceID: "t1", Locale: "en"},
		turn.ExecutionPlan{},
		"why timeout?",
	))
	state.recordRejected("search_skills")
	state.recordRejected("search_skills")

	meta := &StreamMeta{}
	state.attachMeta(meta, false, sageloop.AgentPlan{})
	if meta.AgentLoop == nil {
		t.Fatal("expected agent loop meta")
	}
	if meta.AgentLoop.RejectedCalls != 2 {
		t.Fatalf("rejected_calls=%d", meta.AgentLoop.RejectedCalls)
	}
	if meta.AgentLoop.RejectedCallsByName["search_skills"] != 2 {
		t.Fatalf("by_name=%v", meta.AgentLoop.RejectedCallsByName)
	}
	if len(meta.AgentLoop.ToolCandidates) == 0 {
		t.Fatal("expected tool_candidates")
	}
}

func TestLoopState_planToolHints(t *testing.T) {
	state := newLoopState(nil, 0)
	state.agentPlan = sageloop.AgentPlan{
		Steps: []sageloop.StrategyStep{
			{ToolHint: tools.NameReadSpan, Status: sageloop.StepPending},
			{ToolHint: tools.NameErrorSummary, Status: sageloop.StepDone},
		},
	}
	hints := state.planToolHints()
	if len(hints) != 1 || hints[0] != tools.NameReadSpan {
		t.Fatalf("hints: %v", hints)
	}
}

func TestNotAllowedViaExecuteToolInLoop(t *testing.T) {
	state := newLoopState(nil, 0)
	state.setAllowedTools([]string{tools.NameTopTraces})
	if state.isToolAllowed(tools.NameSearchSkills) {
		t.Fatal("should be blocked")
	}
	msg := tools.NotAllowedJSON("en", tools.NameSearchSkills, state.allowedTools.Names())
	if !strings.Contains(msg, "tool_not_allowed") {
		t.Fatalf("msg: %s", msg)
	}
}
