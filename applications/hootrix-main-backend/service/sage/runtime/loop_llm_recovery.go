package runtime

import (
	"context"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/synthesizer"
	"hootrix-main-backend/service/sage/turn"
)

// recoverLoopLLMFailure degrades gracefully when agent-loop LLM calls fail on message format.
// Returns true when the turn was completed without surfacing a hard error to the user.
func (a *Agent) recoverLoopLLMFailure(
	ctx context.Context,
	plan turn.ExecutionPlan,
	chatCtx ChatContext,
	meta *StreamMeta,
	history []map[string]string,
	userMsg string,
	msgs []llm.ChatMessage,
	state *loopState,
	roundState *streamRoundState,
	onEvent func(string, any) error,
	onUsage func(llm.UsageMeta),
	llmErr error,
) (bool, error) {
	if llmErr == nil || !llm.IsRecoverableMessageFormatError(llmErr) {
		return false, nil
	}

	memory := sageloop.WorkingMemory{}
	if state != nil {
		memory = state.workingMemory()
	}
	if answer := synthesizeLoopRecoveryAnswer(chatCtx, userMsg, meta, memory); answer != "" {
		_ = emitStep(onEvent, meta, "plan", stepLabel(chatCtx.Locale, "plan"), "done", "agent")
		hints := LoopFinalizeHints{Content: answer, FinalRoundToolCalls: false}
		return true, a.finalizeAfterStream(ctx, plan, chatCtx, meta, history, userMsg, msgs, answer, onEvent, onUsage, roundState, memory, state, hints)
	}

	compact := llm.NormalizeChatMessages(llm.CompactToolTranscript(msgs))
	if len(compact) >= len(msgs) {
		return false, nil
	}
	turnResult, usage, err := a.llm.ChatWithTools(ctx, chatCtx.ModelProfileID, compact, nil, "none")
	if usage.Billable() && onUsage != nil {
		onUsage(usage)
	}
	if err != nil {
		return false, nil
	}
	content := strings.TrimSpace(sanitizeAssistantAnswer(turnResult.Content))
	if content == "" {
		return false, nil
	}
	_ = emitStep(onEvent, meta, "plan", stepLabel(chatCtx.Locale, "plan"), "done", "agent")
	hints := LoopFinalizeHints{Content: content, FinalRoundToolCalls: false}
	return true, a.finalizeAfterStream(ctx, plan, chatCtx, meta, history, userMsg, compact, content, onEvent, onUsage, roundState, memory, state, hints)
}

func synthesizeLoopRecoveryAnswer(chatCtx ChatContext, userMsg string, meta *StreamMeta, memory sageloop.WorkingMemory) string {
	if meta == nil && memory.IsEmpty() {
		return ""
	}
	if countRuntimeToolSteps(meta) == 0 && memory.IsEmpty() {
		return ""
	}
	artifacts := buildAgentArtifacts(meta, memory, chatCtx.Locale)
	in := synthesizer.SynthesizeInput{
		Locale:      chatCtx.Locale,
		UserMessage: userMsg,
		Memory:      artifacts.Findings.Memory,
		Meta:        artifacts.Findings.Meta,
	}
	return strings.TrimSpace(synthesizer.SynthesizeFromToolData(in))
}

func loopRecoveryUserNotice(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "若无法直接生成回答，请基于已有工具结果给出简洁结论，不要暴露内部错误细节。"
	}
	return "If you cannot answer directly, summarize from any tool observations already collected without exposing internal errors."
}
