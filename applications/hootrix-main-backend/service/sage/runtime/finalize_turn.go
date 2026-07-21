package runtime

import (
	"context"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/turn"
)

// finalizeAfterStream runs Finalize using only ExecutionPlan + TurnOutcome (no question/answer heuristics).
func (a *Agent) finalizeAfterStream(
	ctx context.Context,
	plan turn.ExecutionPlan,
	chatCtx ChatContext,
	meta *StreamMeta,
	history []map[string]string,
	userMsg string,
	loopMsgs []llm.ChatMessage,
	content string,
	onEvent func(string, any) error,
	onUsage func(llm.UsageMeta),
	roundState *streamRoundState,
	memory sageloop.WorkingMemory,
	loopState *loopState,
	hints LoopFinalizeHints,
) error {
	outcome := buildTurnOutcome(plan, meta, memory, hints)
	action := turn.DecideFinalizeAction(plan, outcome)
	if loopState != nil && loopState.deepAnalysisExecuted() {
		action = turn.FinalizeReport
	}
	artifacts := buildAgentArtifacts(meta, memory, chatCtx.Locale)

	cleaned := sanitizeAssistantAnswer(content)
	if cleaned != "" && isIntentOnlyAnswer(cleaned) && !strings.Contains(cleaned, "## ") {
		cleaned = ""
	}
	if cleaned == "" {
		switch action {
		case turn.FinalizeEvidence:
			if a.llmWouldRun(chatCtx.ModelProfileID) {
				return a.runEvidenceBuilder(ctx, plan, chatCtx, meta, history, userMsg, loopMsgs, artifacts, onEvent, onUsage, roundState, memory)
			}
		case turn.FinalizeReport:
			return a.ensureReportFinalAnswer(ctx, chatCtx, meta, history, userMsg, loopMsgs, content, onEvent, onUsage, roundState, loopState)
		}
		fallback := contextualFallbackAnswer(chatCtx, userMsg, meta)
		return a.finishStreamedAnswer(ctx, onEvent, meta, chatCtx, userMsg, fallback, roundState, onUsage)
	}

	switch action {
	case turn.FinalizeEvidence:
		return a.runEvidenceBuilder(ctx, plan, chatCtx, meta, history, userMsg, loopMsgs, artifacts, onEvent, onUsage, roundState, memory)
	case turn.FinalizeReport:
		return a.ensureReportFinalAnswer(ctx, chatCtx, meta, history, userMsg, loopMsgs, content, onEvent, onUsage, roundState, loopState)
	default:
		return a.finishStreamedAnswer(ctx, onEvent, meta, chatCtx, userMsg, content, roundState, onUsage)
	}
}
