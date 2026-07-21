package runtime

import (
	"context"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/synthesizer"
	"hootrix-main-backend/service/sage/turn"
)

func (a *Agent) runEvidenceBuilder(
	ctx context.Context,
	plan turn.ExecutionPlan,
	chatCtx ChatContext,
	meta *StreamMeta,
	history []map[string]string,
	userMsg string,
	loopMsgs []llm.ChatMessage,
	artifacts AgentArtifacts,
	onEvent func(string, any) error,
	onUsage func(llm.UsageMeta),
	state *streamRoundState,
	memory sageloop.WorkingMemory,
) error {
	if state != nil {
		_ = state.discardAnswerBuffer(onEvent, meta)
	} else if onEvent != nil {
		_ = onEvent("text_reset", map[string]any{})
	}

	msgs := loopMsgs
	if len(msgs) == 0 {
		pctx := buildPromptContext(chatCtx, userMsg, plan, nil, promptLoopInput{Memory: memory})
		pctx.NeedAnalysisFormat = false
		pctx.NeedSuggestions = true
		msgs = buildAutonomousMessages(chatCtx, history, userMsg, nil, "", pctx)
	}

	scaffold := synthesizer.BuildScaffoldFromFindings(artifacts.Findings)
	toolPayloads := synthesizer.ToolPayloadsSummary(artifacts.Findings.Meta)
	memSnap := memorySnapshot(memory)
	synthUser := synthesizer.BuildEvidenceUserTurn(chatCtx.Locale, userMsg, memSnap, toolPayloads)
	if summary := synthesizer.ScaffoldSummaryForLLM(scaffold, chatCtx.Locale); summary != "" {
		synthUser += "\n" + summary
	}
	msgs = append(msgs, llm.ChatMessage{"role": "user", "content": synthUser})

	synthIn := synthesizer.SynthesizeInput{
		Locale:      chatCtx.Locale,
		UserMessage: userMsg,
		Memory:      memSnap,
		Meta:        artifacts.Findings.Meta,
		Scaffold:    scaffold,
	}

	_ = emitStep(onEvent, meta, "evidence_build", stepLabel(chatCtx.Locale, "evidence_build"), "running", "llm")

	if !a.llmWouldRun(chatCtx.ModelProfileID) {
		text := synthesizer.SynthesizeFromToolData(synthIn)
		attachEvidenceReport(meta, scaffold)
		_ = emitStep(onEvent, meta, "evidence_build", stepLabel(chatCtx.Locale, "evidence_build"), "done", "llm")
		if state != nil {
			if err := syncClientAnswer(onEvent, state, text); err != nil {
				return err
			}
		} else if text != "" {
			if err := emitTextDeltas(onEvent, text); err != nil {
				return err
			}
		}
		return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, text, onUsage)
	}

	pctx := buildPromptContext(chatCtx, userMsg, plan, nil, promptLoopInput{Memory: memory})
	pctx.NeedAnalysisFormat = false
	pctx.NeedSuggestions = false
	msgsForLLM := prependChatSystem(chatCtx, pctx, msgsAsStringMaps(msgs), synthesizer.EvidenceBuilderInstruction(chatCtx.Locale))

	var finalAnswer string
	raw, usage, err := a.llm.Complete(ctx, chatCtx.ModelProfileID, msgsForLLM, 0, 0.35)
	if usage.Billable() && onUsage != nil {
		onUsage(usage)
	}
	if err == nil {
		finalAnswer = synthesizer.MergeLLMOutput(chatCtx.Locale, userMsg, strings.TrimSpace(sanitizeAssistantAnswer(raw)), synthIn)
	}
	if finalAnswer == "" {
		finalAnswer = synthesizer.SynthesizeFromToolData(synthIn)
	}
	attachEvidenceReport(meta, scaffold)
	_ = emitStep(onEvent, meta, "evidence_build", stepLabel(chatCtx.Locale, "evidence_build"), "done", "llm")

	if err := syncStreamedFinalAnswer(onEvent, state, "", finalAnswer); err != nil {
		return err
	}
	return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, finalAnswer, onUsage)
}
