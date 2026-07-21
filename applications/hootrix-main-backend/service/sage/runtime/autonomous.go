package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/prompt"
	sagecitations "hootrix-main-backend/service/sage/citations"
	"hootrix-main-backend/service/sage/stream"
	"hootrix-main-backend/service/sage/turn"
)

type streamRoundState struct {
	cotID                string
	cotStarted           bool
	generateReplyStarted bool
	answerLiveOnClient   bool
	answerStartedAt      time.Time
	answerBuffer         strings.Builder
	answerTracker        answerStreamTracker
}

func (s *streamRoundState) streamCoTDelta(onEvent func(string, any) error, meta *StreamMeta, locale string, round int, delta string) error {
	if delta == "" {
		return nil
	}
	if !s.cotStarted {
		s.cotStarted = true
		return emitCoT(onEvent, meta, s.cotID, cotStepTitle(locale, round), delta, "markdown")
	}
	return emitCoTDelta(onEvent, meta, s.cotID, delta)
}

func (s *streamRoundState) streamAnswerDelta(onEvent func(string, any) error, meta *StreamMeta, locale string, delta string, suppressClient bool) error {
	if delta == "" {
		return nil
	}
	s.answerBuffer.WriteString(delta)
	s.answerTracker.appendRaw(delta)
	if suppressClient {
		return nil
	}
	if !s.generateReplyStarted {
		s.generateReplyStarted = true
		s.answerStartedAt = time.Now()
		if err := emitStep(onEvent, meta, "generate_reply", stepLabel(locale, "generate_reply"), "running", "llm"); err != nil {
			return err
		}
	}
	s.answerLiveOnClient = true
	return s.answerTracker.emitDiff(onEvent)
}

func (s *streamRoundState) discardAnswerBuffer(onEvent func(string, any) error, meta *StreamMeta) error {
	s.answerBuffer.Reset()
	s.answerTracker.reset()
	s.answerLiveOnClient = false
	if !s.generateReplyStarted {
		return nil
	}
	s.generateReplyStarted = false
	s.answerStartedAt = time.Time{}
	meta.CancelRunningStep("generate_reply")
	if onEvent == nil {
		return nil
	}
	if err := onEvent("text_reset", map[string]any{}); err != nil {
		return err
	}
	return onEvent("step_cancel", map[string]any{"id": "generate_reply"})
}

func (s *streamRoundState) sealGenerateReplyDuration(meta *StreamMeta) {
	if !s.generateReplyStarted {
		return
	}
	start := s.answerStartedAt
	if start.IsZero() && meta.StepStartedAt != nil {
		start = meta.StepStartedAt["generate_reply"]
	}
	meta.SealStepDuration("generate_reply", start)
}

func (s *streamRoundState) flushAnswer(onEvent func(string, any) error, meta *StreamMeta, locale string) error {
	raw := s.answerBuffer.String()
	content := sanitizeAssistantAnswer(raw)
	s.answerBuffer.Reset()
	if content == "" {
		return nil
	}
	if isIntentOnlyAnswer(content) && !strings.Contains(content, "## ") {
		return nil
	}
	if containsPseudoToolCallText(raw) && isIntentOnlyAnswer(content) {
		return nil
	}
	if s.generateReplyStarted {
		return nil
	}
	s.generateReplyStarted = true
	s.answerStartedAt = time.Now()
	if err := emitStep(onEvent, meta, "generate_reply", stepLabel(locale, "generate_reply"), "running", "llm"); err != nil {
		return err
	}
	s.answerLiveOnClient = true
	return emitAnswerDeltas(onEvent, content)
}

func (s *streamRoundState) finalizeCoT(onEvent func(string, any) error, meta *StreamMeta) error {
	if !s.cotStarted {
		return nil
	}
	meta.FinalizeCoTDuration(s.cotID)
	if step := meta.FindCoT(s.cotID); step != nil {
		return emitCoTStep(onEvent, *step)
	}
	return nil
}

func (a *Agent) finishStreamedAnswer(ctx context.Context, onEvent func(string, any) error, meta *StreamMeta, chatCtx ChatContext, userMsg string, content string, state *streamRoundState, onUsage func(llm.UsageMeta)) error {
	if state == nil {
		state = &streamRoundState{}
	}
	text := strings.TrimSpace(sanitizeAssistantAnswer(content))
	if text != "" && isIntentOnlyAnswer(text) && !strings.Contains(text, "## ") {
		text = ""
	}
	if text == "" {
		text = genericFallbackAnswer(chatCtx.Locale)
	}
	if !state.generateReplyStarted {
		state.generateReplyStarted = true
		state.answerStartedAt = time.Now()
		if err := emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "running", "llm"); err != nil {
			return err
		}
	}
	if err := syncClientAnswer(onEvent, state, text); err != nil {
		return err
	}
	state.sealGenerateReplyDuration(meta)
	if err := emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "done", "llm"); err != nil {
		return err
	}
	return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, text, onUsage)
}

func emitTextDeltas(onEvent func(string, any) error, content string) error {
	return emitAnswerDeltas(onEvent, content)
}

const answerStreamChunkRunes = 16

// emitAnswerDeltas streams final answer text as incremental text_delta events (SSE flush per chunk).
func emitAnswerDeltas(onEvent func(string, any) error, content string) error {
	if content == "" || onEvent == nil {
		return nil
	}
	runes := []rune(content)
	for i := 0; i < len(runes); i += answerStreamChunkRunes {
		end := i + answerStreamChunkRunes
		if end > len(runes) {
			end = len(runes)
		}
		if err := onEvent("text_delta", map[string]any{"delta": string(runes[i:end])}); err != nil {
			return err
		}
	}
	return nil
}

func emitTextSet(onEvent func(string, any) error, content string) error {
	if content == "" {
		return nil
	}
	return onEvent("text_set", map[string]any{"text": content})
}

func planPathLabel(plan turn.ExecutionPlan) string {
	if plan.Complexity != "" && plan.Complexity != turn.ComplexityConversational {
		return string(plan.Complexity)
	}
	return string(plan.Mode)
}

// runTurn drives the turn pipeline from ROUTER through AGENT_LOOP / SYNTHESIZER / FOLLOWUPS.
func (a *Agent) runTurn(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, history []map[string]string, userMsg string, onEvent func(string, any) error, onUsage func(llm.UsageMeta)) error {
	chatCtx = a.resolveChatScopeFromMessage(ctx, chatCtx, userMsg)
	chipTurn := isChipTurn(chatCtx, userMsg)
	resolvedIntent := a.resolveTurnIntentHybrid(ctx, chatCtx, userMsg, onUsage, onEvent, meta)
	chatCtx.Intent = resolvedIntent

	routeIn := turn.RouteInput{
		LLMEnabled:             a.llmWouldRun(chatCtx.ModelProfileID),
		HistoryLen:             len(history),
		AgenticThresholdTokens: a.cfg.AgenticToolsThresholdTokens,
	}

	plan := turn.Plan(chatCtx, userMsg, routeIn)
	meta.Path = planPathLabel(plan)
	meta.TurnStartedAt = time.Now()
	if meta.TurnMetrics == nil {
		meta.TurnMetrics = &stream.TurnMetrics{Path: string(plan.Mode), Confidence: plan.Confidence}
	}

	if plan.Mode == turn.ModeFastChat {
		pctx := buildPromptContext(chatCtx, userMsg, plan, nil, promptLoopInput{})
		msgs := buildAutonomousMessages(chatCtx, history, userMsg, nil, "", pctx)
		return a.llmStreamComplete(ctx, chatCtx, meta, msgsAsStringMaps(msgs), onEvent, onUsage, userMsg, history, nil, plan, pctx, "")
	}

	var loopCache *scopeEntityCache
	if a.scopeSessions != nil {
		loopCache = a.scopeSessions.GetOrCreate(scopeSessionKey(chatCtx))
	}
	state := newLoopState(loopCache, 0)
	_ = emitStep(onEvent, meta, "plan", stepLabel(chatCtx.Locale, "plan"), "running", "agent")
	prefetch := a.prefetchAutonomous(ctx, chatCtx, userMsg, state, onUsage, prefetchOptions{
		onEvent: onEvent, meta: meta, skipTraceSkills: len(history) > 0, plan: plan,
	})
	ov := prefetch.overview
	if ov != nil && ov.Bundle != nil {
		chatCtx = enrichChatScopeFromBundle(chatCtx, ov.Bundle)
		if ov.Card.ScopeRef == "" && len(ov.Bundle.Traces) == 1 {
			ov.Card = feature.BuildTraceCard(ov.Bundle, feature.Extract(ov.Bundle))
		}
	}

	intent := resolveTurnIntent(chatCtx, userMsg)
	if shouldUseSpanAnalysisAnswer(userMsg, intent) {
		spanID := spanRefFromContext(chatCtx, userMsg)
		if spanID != "" && isScopedChat(chatCtx) {
			outcome := a.toolExecReadSpan(ctx, chatCtx, meta, onEvent, nil, spanID)
			if outcome.Err == nil {
				if detail, ok := outcome.Result.(*feature.SpanDetail); ok {
					if answer, ok := buildSpanAnalysisAnswer(detail, chatCtx); ok {
						_ = emitStep(onEvent, meta, "plan", stepLabel(chatCtx.Locale, "plan"), "done", "agent")
						_ = emitStep(onEvent, meta, "read_span", stepLabelScoped(chatCtx, "read_span"), "done", "tool")
						_ = emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "running", "llm")
						if err := emitAnswerDeltas(onEvent, answer); err != nil {
							return err
						}
						_ = emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "done", "llm")
						return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, answer, onUsage)
					}
				}
			}
		}
		if spanID != "" {
			answer := buildSpanNotFoundAnswer(spanID, chatCtx)
			_ = emitStep(onEvent, meta, "plan", stepLabel(chatCtx.Locale, "plan"), "done", "agent")
			_ = emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "running", "llm")
			if err := emitAnswerDeltas(onEvent, answer); err != nil {
				return err
			}
			_ = emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "done", "llm")
			return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, answer, onUsage)
		}
	}

	if shouldUseTraceOverviewAnswer(userMsg, intent) {
		msgTraceID := extractTraceIDFromMessage(userMsg)
		if ov != nil {
			if answer, ok := buildTraceAnalysisAnswer(ov.Card, chatCtx); ok {
				_ = emitStep(onEvent, meta, "plan", stepLabel(chatCtx.Locale, "plan"), "done", "agent")
				_ = emitStep(onEvent, meta, "fetch_scope_card", stepLabelScoped(chatCtx, "fetch_scope_card"), "done", "tool")
				_ = emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "running", "llm")
				if err := emitAnswerDeltas(onEvent, answer); err != nil {
					return err
				}
				_ = emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "done", "llm")
				return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, answer, onUsage)
			}
		}
		if msgTraceID != "" {
			answer := buildTraceNotFoundAnswer(msgTraceID, chatCtx)
			_ = emitStep(onEvent, meta, "plan", stepLabel(chatCtx.Locale, "plan"), "done", "agent")
			_ = emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "running", "llm")
			if err := emitAnswerDeltas(onEvent, answer); err != nil {
				return err
			}
			_ = emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "done", "llm")
			return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, answer, onUsage)
		}
	}

	if intent == "input_tokens" && ov != nil {
		if answer, ok := buildInputTokenRankingAnswer(ov.Card, chatCtx); ok {
			_ = emitStep(onEvent, meta, "plan", stepLabel(chatCtx.Locale, "plan"), "done", "agent")
			_ = emitStep(onEvent, meta, "fetch_scope_card", stepLabelScoped(chatCtx, "fetch_scope_card"), "done", "tool")
			_ = emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "running", "llm")
			if err := emitAnswerDeltas(onEvent, answer); err != nil {
				return err
			}
			_ = emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "done", "llm")
			return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, answer, onUsage)
		}
	}

	knowledgeBlock := mergeKnowledgeBlocks(prefetch.knowledgeBlock, prefetch.traceSkillBlock)
	if meta != nil && len(prefetch.traceSkillHits) > 0 {
		meta.SkillHits = mergeSkillHits(meta.SkillHits, prefetch.traceSkillHits, maxTraceSkillRecommendations)
	}

	plan = turn.RefinePlan(chatCtx, userMsg, routeIn, scopeSignalsFromOverview(ov))
	meta.Path = planPathLabel(plan)
	state.setToolBudget(plan.ToolBudget)

	pctx := buildPromptContext(chatCtx, userMsg, plan, ov, promptLoopInput{RetrievedDocs: knowledgeBlock})
	msgs := buildAutonomousMessages(chatCtx, history, userMsg, ov, knowledgeBlock, pctx)

	if plan.Mode == turn.ModeStructured {
		if plan.Execution.Tool != "" && routeIn.LLMEnabled {
			return a.runStructuredTurn(ctx, chatCtx, meta, state, history, userMsg, intent, plan, onEvent, onUsage)
		}
	}

	if plan.Complexity == turn.ComplexityWorkspaceAudit && routeIn.LLMEnabled {
		return a.runWorkspaceAuditTurn(ctx, chatCtx, meta, state, history, userMsg, plan, onEvent, onUsage)
	}

	if plan.Mode == turn.ModeInline || !routeIn.LLMEnabled {
		if plan.Mode == turn.ModeInline {
			meta.InlinePath = true
			attachCitationsFromState(ctx, a, meta, state)
			_ = emitStreamMeta(onEvent, meta)
		}
		return a.llmStreamComplete(ctx, chatCtx, meta, msgsAsStringMaps(msgs), onEvent, onUsage, userMsg, history, msgs, plan, pctx, knowledgeBlock)
	}

	retrieveIn := buildRetrieveInput(chatCtx, plan, userMsg)
	alwaysAllow := []string{}
	if plan.Execution.Tool != "" {
		alwaysAllow = append(alwaysAllow, plan.Execution.Tool)
	}
	state.initToolPolicy(retrieveIn, alwaysAllow...)
	state.seedOverview(chatCtx, ov)
	toolSpecs := state.toolsForRound(0)
	meta.LLMInvoked = true

	return loopRun(ctx, a, loopRunInput{
		chatCtx:           chatCtx,
		meta:              meta,
		msgs:              msgs,
		tools:             toolSpecs,
		state:             state,
		history:           history,
		userMsg:           userMsg,
		chipTurn:          chipTurn,
		overviewTruncated: ov != nil && ov.Truncated,
		plan:              plan,
	}, onEvent, onUsage)
}

func scopeSignalsFromOverview(ov *scopeOverview) turn.ScopeSignals {
	if ov == nil {
		return turn.ScopeSignals{}
	}
	estimated := ov.EstimatedTokens
	if estimated <= 0 && ov.Bundle != nil {
		estimated = feature.EstimateBundleTokens(ov.Bundle)
	}
	return turn.ScopeSignals{
		Present:         true,
		Truncated:       ov.Truncated,
		EstimatedTokens: estimated,
	}
}

func attachCitationsFromState(ctx context.Context, a *Agent, meta *StreamMeta, state *loopState) {
	if meta == nil || state == nil || state.citations == nil {
		return
	}
	add := state.citations.List()
	if len(add) == 0 {
		return
	}
	if a != nil {
		for i := range add {
			add[i] = a.normalizeCitationPublic(ctx, add[i])
		}
	}
	meta.Citations = mergeCitationPublic(meta.Citations, add)
}

func mergeCitationPublic(existing, add []citationPublic) []citationPublic {
	return sagecitations.MergePublic(existing, add)
}

func preferSkillOwner(a, b string) bool {
	return sagecitations.PreferSkillOwner(a, b)
}

func buildAutonomousMessages(chatCtx ChatContext, history []map[string]string, userMsg string, ov *scopeOverview, knowledgeBlock string, pctx prompt.Context) []llm.ChatMessage {
	intent := resolveTurnIntent(chatCtx, userMsg)
	if len(history) > 0 && !shouldEmbedOverviewOnFollowUp(intent) {
		// Scoped overview is embedded on the opening turn only; evidence intents re-embed overview on follow-ups.
		ov = nil
	}
	msgs := make([]llm.ChatMessage, 0, len(history)+2)
	sys := composeSystemPrompt(pctx)
	if docs := strings.TrimSpace(pctx.Step.RetrievedDocs); docs != "" {
		if shouldInstructDocCitations(pctx) {
			sys += "\n\n" + citationInstruction(chatCtx.Locale)
		}
		if strings.Contains(docs, "<trace_skill_recommendations>") {
			sys += "\n\n" + traceSkillRecommendInstruction(chatCtx.Locale)
		}
	}
	if hint := intentToolHint(intent, chatCtx.Locale); hint != "" {
		sys += "\n\n" + hint
	}
	msgs = append(msgs, llm.ChatMessage{"role": "system", "content": sys})
	for _, m := range history {
		role := m["role"]
		if role == "" || m["content"] == "" {
			continue
		}
		msgs = append(msgs, llm.ChatMessage{"role": role, "content": m["content"]})
	}
	userContent := formatUserMessageWithOverview(chatCtx.Locale, formatActionableUserMessage(chatCtx.Locale, userMsg), ov)
	msgs = append(msgs, llm.ChatMessage{"role": "user", "content": userContent})
	return msgs
}

func assistantToolMessage(turn llm.ChatTurn) llm.ChatMessage {
	turn.ToolCalls = llm.EnsureToolCallIDs(turn.ToolCalls)
	rawCalls := make([]map[string]any, 0, len(turn.ToolCalls))
	for _, tc := range turn.ToolCalls {
		rawCalls = append(rawCalls, map[string]any{
			"id":   tc.ID,
			"type": "function",
			"function": map[string]any{
				"name":      tc.Name,
				"arguments": tc.Arguments,
			},
		})
	}
	msg := llm.ChatMessage{
		"role":       "assistant",
		"tool_calls": rawCalls,
	}
	if strings.TrimSpace(turn.Content) != "" {
		msg["content"] = turn.Content
	} else {
		msg["content"] = nil
	}
	return msg
}

func msgsAsStringMaps(msgs []llm.ChatMessage) []map[string]string {
	out := make([]map[string]string, 0, len(msgs))
	for _, m := range msgs {
		role, _ := m["role"].(string)
		if role == "system" {
			continue
		}
		content, _ := m["content"].(string)
		if content == "" {
			if b, err := json.Marshal(m); err == nil {
				content = string(b)
			}
		}
		if role != "" && content != "" {
			out = append(out, map[string]string{"role": role, "content": content})
		}
	}
	return out
}

func fallbackAnswer(locale string) string {
	return genericFallbackAnswer(locale)
}

func wrapUpAfterMaxTools(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "工具调用次数已达上限。请根据已获取的工具结果，用简体中文给出最终回答，不要继续调用工具。"
	}
	return "Tool call limit reached. Using the tool results already collected, provide your final answer now without calling more tools."
}

func emitTurnCoT(onEvent func(string, any) error, meta *StreamMeta, locale string, round int, turn llm.ChatTurn, beforeTools bool) error {
	cotText := strings.TrimSpace(turn.ReasoningContent)
	if cotText == "" && beforeTools {
		cotText = strings.TrimSpace(sanitizeAssistantAnswer(turn.Content))
	}
	if cotText == "" {
		return nil
	}
	id := fmt.Sprintf("cot-round-%d", round)
	meta.UpsertCoT(id, cotStepTitle(locale, round), cotText, "markdown")
	meta.FinalizeCoTDuration(id)
	if step := meta.FindCoT(id); step != nil {
		return emitCoTStep(onEvent, *step)
	}
	return nil
}
