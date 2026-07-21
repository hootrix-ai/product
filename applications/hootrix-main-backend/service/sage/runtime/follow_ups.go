package runtime

import (
	"context"
	"time"

	"hootrix-main-backend/service/sage/followups"
	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/stream"
	"hootrix-main-backend/service/sage/turn"
)

const nextStepLLMBudget = 5 * time.Second

// completeTurnAfterReply finalizes a turn: reply_complete → next-step chips → citations/metrics/done.
func (a *Agent) completeTurnAfterReply(ctx context.Context, onEvent func(string, any) error, meta *StreamMeta, chatCtx ChatContext, userMsg, answerText string, onUsage func(llm.UsageMeta)) error {
	if meta == nil {
		return onEvent("done", map[string]any{})
	}
	if enriched, changed := a.enrichAnswerSkillCitations(ctx, chatCtx, answerText, meta); changed {
		prev := answerText
		answerText = enriched
		if err := publishAnswerToClient(onEvent, prev, enriched); err != nil {
			return err
		}
	}
	if enriched, changed := a.enrichAnswerKnowledgeCitations(chatCtx, answerText, meta); changed {
		prev := answerText
		answerText = enriched
		if err := publishAnswerToClient(onEvent, prev, enriched); err != nil {
			return err
		}
	}
	if err := onEvent("reply_complete", map[string]any{}); err != nil {
		return err
	}
	if err := a.emitNextStep(ctx, onEvent, meta, chatCtx, userMsg, answerText, onUsage); err != nil {
		return err
	}
	return a.emitTurnFinalize(ctx, onEvent, meta, onUsage)
}

func (a *Agent) emitTurnFinalize(_ context.Context, onEvent func(string, any) error, meta *StreamMeta, _ func(llm.UsageMeta)) error {
	if meta == nil {
		return onEvent("done", map[string]any{})
	}
	if len(meta.Citations) > 0 {
		if err := onEvent("citations", map[string]any{"items": meta.Citations}); err != nil {
			return err
		}
	}
	refreshTurnMetrics(meta)
	if meta.TurnMetrics != nil {
		if err := emitTurnMetrics(onEvent, meta.TurnMetrics); err != nil {
			return err
		}
	}
	payload := map[string]any{}
	if meta.CreditsCharged > 0 {
		payload["credits_charged"] = meta.CreditsCharged
	}
	if meta.TurnMetrics != nil {
		payload["turn_metrics"] = meta.TurnMetrics
	}
	return onEvent("done", payload)
}

func (a *Agent) emitNextStep(ctx context.Context, onEvent func(string, any) error, meta *StreamMeta, chatCtx ChatContext, userMsg, answerText string, onUsage func(llm.UsageMeta)) error {
	if followups.ShouldSkipNextStep(userMsg, answerText) {
		return nil
	}
	if !a.llmWouldRun(chatCtx.ModelProfileID) {
		return nil
	}
	if err := emitStep(onEvent, meta, "next_step", stepLabel(chatCtx.Locale, "next_step"), "running", "llm"); err != nil {
		return err
	}
	stepCtx, cancel := context.WithTimeout(ctx, nextStepLLMBudget)
	ups, err := a.generateNextStepChips(stepCtx, chatCtx, userMsg, answerText, onUsage)
	cancel()
	if err != nil {
		_ = emitStep(onEvent, meta, "next_step", stepLabel(chatCtx.Locale, "next_step"), "done", "llm")
		return nil
	}
	if len(ups) > 0 {
		meta.FollowUps = ups
		if err := onEvent("follow_ups", map[string]any{"items": ups}); err != nil {
			_ = emitStep(onEvent, meta, "next_step", stepLabel(chatCtx.Locale, "next_step"), "done", "llm")
			return err
		}
	}
	return emitStep(onEvent, meta, "next_step", stepLabel(chatCtx.Locale, "next_step"), "done", "llm")
}

func (a *Agent) generateNextStepChips(ctx context.Context, chatCtx ChatContext, userMsg, answerText string, onUsage func(llm.UsageMeta)) ([]followUpPublic, error) {
	prompt := followups.BuildNextStepPrompt(chatCtx.Locale, buildContextPrefix(chatCtx), userMsg, answerText)
	msgs := []map[string]string{{"role": "user", "content": prompt}}
	resp, usage, err := a.llm.Complete(ctx, chatCtx.ModelProfileID, msgs, 768, 0.2)
	if usage.Billable() && onUsage != nil {
		onUsage(usage)
	}
	if err != nil {
		return nil, err
	}
	items := followups.ParseNextStepItems(resp, chatCtx.Locale)
	if len(items) == 0 {
		return nil, nil
	}
	out := make([]followUpPublic, len(items))
	for i := range items {
		out[i] = followUpPublic(items[i])
	}
	return out, nil
}

func formatActionableUserMessage(_ string, userMsg string) string {
	return followups.FormatActionableUserMessage("", userMsg)
}

func isFollowUpQuestion(msg string) bool {
	return followups.IsFollowUpQuestion(msg)
}

func isValidFollowUpQuestion(text string) bool {
	return followups.IsValidQuestion(text)
}

func isChipTurn(chatCtx ChatContext, userMsg string) bool {
	if chatCtx.FollowUp {
		return true
	}
	return turn.IsFollowUpContinuation(userMsg)
}

func truncateRunes(s string, max int) string {
	return followups.TruncateRunes(s, max)
}

// emitTurnComplete is deprecated; use completeTurnAfterReply.
func (a *Agent) emitTurnComplete(ctx context.Context, onEvent func(string, any) error, meta *StreamMeta, chatCtx ChatContext, userMsg, answerText string, onUsage func(llm.UsageMeta)) error {
	return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, answerText, onUsage)
}

func refreshTurnMetrics(meta *StreamMeta) {
	if meta == nil || meta.TurnMetrics == nil {
		return
	}
	if !meta.TurnStartedAt.IsZero() {
		meta.TurnMetrics.TurnLatencyMs = timeSince(meta.TurnStartedAt)
	}
	meta.TurnMetrics.SynthesisLatencyMs = stream.SynthesisStepLatencyMs(meta)
	if meta.AgentLoop != nil && meta.AgentLoop.Evidence != nil && meta.AgentLoop.Evidence.Confidence > 0 {
		meta.TurnMetrics.Confidence = meta.AgentLoop.Evidence.Confidence
	}
	if meta.AgentLoop != nil && len(meta.AgentLoop.LoopMetrics) > 0 {
		meta.TurnMetrics.Loops = meta.AgentLoop.LoopMetrics
		meta.TurnMetrics.Rounds = len(meta.AgentLoop.LoopMetrics)
	}
}
