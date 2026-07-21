package prompt

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/turn"
)

func TestCompose_excludesChartByDefault(t *testing.T) {
	out := Compose(Context{
		Locale:    "en",
		ScopeKind: "general",
		UserMsg:   "why is this trace slow?",
	})
	if strings.Contains(out, "<Chart>") {
		t.Fatalf("chart prompt should not be included by default")
	}
	if !strings.Contains(out, "Decision principles") {
		t.Fatalf("missing decision principles: %s", out)
	}
	if !strings.Contains(out, "Internal identifiers") {
		t.Fatalf("missing internal identifier guidance: %s", out)
	}
}

func TestCompose_includesChartWhenRequested(t *testing.T) {
	out := Compose(Context{
		Locale:    "en",
		ScopeKind: "general",
		UserMsg:   "show a chart of token distribution",
		NeedChart: true,
	})
	if !strings.Contains(out, "Chart output") {
		t.Fatalf("expected chart prompt, got: %s", out)
	}
}

func TestNeedsAnalysisFormat_informational(t *testing.T) {
	if NeedsAnalysisFormat("chat", "什么是 Span？", true) {
		t.Fatal("informational question should not need analysis format")
	}
	if NeedsAnalysisFormat("chat", "你是谁？", false) {
		t.Fatal("identity question should not need analysis format")
	}
	if NeedsAnalysisFormat("chat", "openclaw 安装步骤？", true) {
		t.Fatal("install guide should not need analysis format")
	}
}

func TestNeedsAnalysisFormat_traceQuestion(t *testing.T) {
	if !NeedsAnalysisFormat("chat", "why is this trace slow?", true) {
		t.Fatal("scoped analysis question should need analysis format")
	}
}

func TestNeedsProductExplainer_openClaw(t *testing.T) {
	if !NeedsProductExplainer("OpenClaw 是做什么的？", false) {
		t.Fatal("expected product explainer for openclaw overview")
	}
	if !NeedsProductExplainer("OpenClaw 是做什么的？", true) {
		t.Fatal("scoped product overview should still use product explainer")
	}
	if NeedsProductExplainer("为什么 token 暴涨？", true) {
		t.Fatal("scoped trace investigation should not use product explainer")
	}
}

func TestCompose_includesProductExplainer(t *testing.T) {
	out := Compose(Context{
		Locale:               "zh-CN",
		ScopeKind:            "general",
		UserMsg:              "OpenClaw 是做什么的？",
		NeedProductExplainer: true,
	})
	if !strings.Contains(out, "Product explainer mode") {
		t.Fatalf("expected product explainer prompt, got: %s", out)
	}
}

func TestCompose_agenticIncludesTask(t *testing.T) {
	out := Compose(Context{
		Locale:     "en",
		Mode:       turn.ModeAgentic,
		Agentic:    true,
		MaxRounds:  8,
		ToolBudget: 6,
		UserMsg:    "why is this trace slow?",
		ScopeKind:  "general",
	})
	if !strings.Contains(out, "Agent loop guidance") {
		t.Fatalf("expected agentic task prompt")
	}
	if !strings.Contains(out, "User question:") {
		t.Fatalf("expected user question in task layer")
	}
	if !strings.Contains(out, "Workspace") {
		t.Fatalf("expected workspace runtime block")
	}
	if !strings.Contains(out, "Available tools") {
		t.Fatalf("expected tool catalog in runtime layer")
	}
}

func TestCompose_loopStateInTask(t *testing.T) {
	out := Compose(Context{
		Locale:     "en",
		Agentic:    true,
		MaxRounds:  10,
		ToolBudget: 50000,
		UserMsg:    "summarize findings",
		ScopeKind:  "general",
		Loop: LoopState{
			Iteration:       4,
			MaxIterations:   10,
			RemainingBudget: 12000,
			MaxBudget:       50000,
			FailureCount:    1,
			CompletedSteps:  []string{"search complete", "download PDF"},
			PendingSteps:    []string{"summarize PDF"},
		},
	})
	if !strings.Contains(out, "Loop state") {
		t.Fatalf("expected loop state inside task layer")
	}
	if !strings.Contains(out, "Iteration: 4 / 10") && !strings.Contains(out, "Iteration:") {
		t.Fatalf("missing iteration in loop block: %s", out)
	}
	idxTask := strings.Index(out, "Current task")
	idxLoop := strings.Index(out, "Loop state")
	if idxTask < 0 || idxLoop < 0 || idxLoop <= idxTask {
		t.Fatalf("loop state should follow task goal: task=%d loop=%d", idxTask, idxLoop)
	}
}

func TestCompose_knownObservationsInRuntime(t *testing.T) {
	out := Compose(Context{
		Locale:            "en",
		ScopeKind:         "general",
		UserMsg:           "continue analysis",
		KnownObservations: []string{"p95 latency: 3200ms"},
	})
	if !strings.Contains(out, "Known observations") {
		t.Fatalf("expected known observations in runtime")
	}
	if !strings.Contains(out, "p95 latency") {
		t.Fatalf("missing observation content")
	}
}

func TestCompose_stepContextLayer(t *testing.T) {
	out := Compose(Context{
		Locale:   "en",
		UserMsg:  "analyze",
		ScopeKind: "general",
		Step: StepContext{
			RetrievedDocs: "<knowledge>doc snippet</knowledge>",
			PlanBlock:     "1. [pending] Search traces\n2. [pending] Summarize",
			NextObjective: "Search traces",
		},
	})
	if !strings.Contains(out, "Step context") {
		t.Fatalf("expected step context layer")
	}
	if !strings.Contains(out, "doc snippet") {
		t.Fatalf("missing retrieved docs")
	}
	if !strings.Contains(out, "Next objective") {
		t.Fatalf("missing next objective")
	}
}

func TestCompose_layerOrder(t *testing.T) {
	out := Compose(Context{
		Locale:    "en",
		Agentic:   true,
		MaxRounds: 5,
		UserMsg:   "analyze trace",
		ScopeKind: "general",
		Loop:      LoopState{Iteration: 2, MaxIterations: 5, MaxBudget: 1000, RemainingBudget: 800},
		Step:      StepContext{PlanBlock: "step 1"},
	})
	idxSystem := strings.Index(out, "Decision principles")
	idxRuntime := strings.Index(out, "Workspace boundary")
	idxTask := strings.Index(out, "Current task")
	idxLoop := strings.Index(out, "Loop state")
	idxStep := strings.Index(out, "Step context")
	idxFormat := strings.Index(out, "User output contract (highest priority)")
	if idxFormat < 0 {
		idxFormat = strings.LastIndex(out, "Formatting\n")
	}
	if idxSystem < 0 || idxRuntime < 0 || idxTask < 0 || idxLoop < 0 || idxStep < 0 || idxFormat < 0 {
		t.Fatalf("missing layers: %s", out)
	}
	if !(idxSystem < idxRuntime && idxRuntime < idxTask && idxTask < idxLoop && idxLoop < idxStep && idxStep < idxFormat) {
		t.Fatalf("wrong layer order: system=%d runtime=%d task=%d loop=%d step=%d format=%d",
			idxSystem, idxRuntime, idxTask, idxLoop, idxStep, idxFormat)
	}
}
