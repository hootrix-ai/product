package runtime

import (
	"strings"
	"time"

	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/prompt"
	"hootrix-main-backend/service/sage/turn"
)

// promptLoopInput carries per-iteration state for Loop and Step Context layers.
type promptLoopInput struct {
	Round           int // 0-based agent loop round; 0 = not in loop
	Memory          sageloop.WorkingMemory
	AgentPlan       sageloop.AgentPlan
	FailureCount    int
	RemainingBudget int
	RetrievedDocs   string
}

func buildPromptContext(
	chatCtx ChatContext,
	userMsg string,
	plan turn.ExecutionPlan,
	ov *scopeOverview,
	loop promptLoopInput,
) prompt.Context {
	scope := pageScope(chatCtx)
	intent := chatCtx.Intent
	if intent == "" {
		intent = classifyIntent(userMsg, "")
	}
	scoped := chatCtx.Scoped()
	needAnalysis := prompt.NeedsAnalysisFormat(intent, userMsg, scoped)
	needProductExplainer := prompt.NeedsProductExplainer(userMsg, scoped)
	pctx := prompt.Context{
		Locale:               chatCtx.Locale,
		WorkspaceName:        workspaceNameFromChatCtx(chatCtx),
		ScopeKind:            scope,
		ScopeSummary:         scopeSummaryLine(chatCtx, scope),
		Mode:                 plan.Mode,
		Intent:               intent,
		UserMsg:              userMsg,
		Scoped:               scoped,
		MaxRounds:            plan.MaxRounds,
		ToolBudget:           plan.ToolBudget,
		Agentic:              plan.Mode == turn.ModeAgentic || plan.Mode == turn.ModeReport,
		NeedChart:            prompt.NeedsChart(userMsg) || prompt.NeedsChartForIntent(intent),
		NeedSuggestions:      prompt.NeedsSuggestions(plan.Mode, needAnalysis),
		NeedAnalysisFormat:   needAnalysis,
		NeedProductExplainer: needProductExplainer,
		ScopeFacts:           buildScopeFacts(chatCtx),
		CurrentTime:          time.Now().Format(time.RFC3339),
	}
	if ov != nil {
		pctx.OverviewTier = ov.Tier
		pctx.OverviewTruncated = ov.Truncated
		pctx.OverviewEstimatedToks = ov.EstimatedTokens
	}
	populateLoopAndStepLayers(&pctx, plan, loop, chatCtx.Locale)
	return pctx
}

func populateLoopAndStepLayers(pctx *prompt.Context, plan turn.ExecutionPlan, loop promptLoopInput, locale string) {
	if loop.Round > 0 {
		pctx.Loop.Iteration = loop.Round + 1
		pctx.Loop.MaxIterations = plan.MaxRounds
		pctx.Loop.MaxBudget = plan.ToolBudget
		if loop.RemainingBudget > 0 {
			pctx.Loop.RemainingBudget = loop.RemainingBudget
		} else if plan.ToolBudget > 0 {
			pctx.Loop.RemainingBudget = plan.ToolBudget
		}
	}
	pctx.Loop.FailureCount = loop.FailureCount

	if !loop.Memory.IsEmpty() {
		pctx.Loop.CompletedSteps = append([]string(nil), loop.Memory.Checked...)
		pctx.Loop.PendingSteps = append([]string(nil), loop.Memory.OpenQuestions...)
		pctx.KnownObservations = memoryObservationLines(loop.Memory)
	}
	if loop.AgentPlan.Goal != "" {
		pctx.Step.PlanBlock = sageloop.FormatPlanBlock(loop.AgentPlan, locale)
		if idx := loop.AgentPlan.ActiveStep(); idx >= 0 && idx < len(loop.AgentPlan.Steps) {
			pctx.Step.NextObjective = loop.AgentPlan.Steps[idx].Description
		}
	}
	if docs := strings.TrimSpace(loop.RetrievedDocs); docs != "" {
		pctx.Step.RetrievedDocs = docs
	}
}

func workspaceNameFromChatCtx(chatCtx ChatContext) string {
	if chatCtx.LocalContext == nil {
		return "OpenClaw"
	}
	if v, ok := chatCtx.LocalContext["workspace_name"].(string); ok {
		return prompt.NormalizeWorkspaceName(v)
	}
	return "OpenClaw"
}

func scopeSummaryLine(chatCtx ChatContext, scope string) string {
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
	switch scope {
	case "trace_detail":
		if zh {
			return "Trace 详情 · trace_id=" + chatCtx.TraceID
		}
		return "Trace detail · trace_id=" + chatCtx.TraceID
	case "thread_detail":
		if zh {
			return "Thread 详情 · thread_key=" + chatCtx.ThreadKey
		}
		return "Thread detail · thread_key=" + chatCtx.ThreadKey
	case "agent_detail":
		id := scopedAgentID(chatCtx)
		if zh {
			return "Agent 详情 · agent_id=" + id
		}
		return "Agent detail · agent_id=" + id
	default:
		if zh {
			return "工作区通用（未选中 trace/thread）"
		}
		return "Workspace-wide (no trace/thread selected)"
	}
}

func memoryObservationLines(mem sageloop.WorkingMemory) []string {
	if mem.IsEmpty() {
		return nil
	}
	var lines []string
	if mem.RootCause != "" {
		lines = append(lines, "root cause: "+mem.RootCause)
	}
	lines = append(lines, mem.Findings...)
	return lines
}
