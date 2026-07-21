package runtime

import (
	"context"
	"strings"

	"hootrix-main-backend/service/sage/cfg"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/knowledgeclient"
	"hootrix-main-backend/service/sage/llm"
	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/prompt"
	"hootrix-main-backend/service/sage/turn"

	"gorm.io/gorm"
)

// Agent is the Sage chat runtime — autonomous tool-loop orchestration.
type Agent struct {
	db            *gorm.DB               // 数据库
	cfg           cfg.Config             // 配置
	llm           *llm.Client            // LLM 客户端
	col           *collector.Client      // 收集器客户端
	scopeSessions *ScopeSessionCache     // 作用域会话缓存
	knowClient    knowledgeclient.Client // 知识客户端
	pipeline      *Pipeline              // 管道
}

func NewAgent(db *gorm.DB, cfg cfg.Config, scopeSessions *ScopeSessionCache) *Agent {
	llmClient := llm.NewClient(cfg)
	a := &Agent{
		db: db, cfg: cfg,
		llm: llmClient, col: collector.NewClient(cfg),
		scopeSessions: scopeSessions,
		knowClient:    knowledgeclient.New(cfg),
	}
	a.pipeline = NewPipeline(a)
	return a
}

func (a *Agent) ReplyStream(ctx context.Context, chatCtx ChatContext, history []map[string]string, userMsg string, onEvent func(eventType string, data any) error) (StreamMeta, error) {
	meta, err := a.pipeline.Run(ctx, chatCtx, history, userMsg, onEvent)
	return meta, err
}

func (a *Agent) llmStream(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, msgs []map[string]string, onEvent func(string, any) error, onUsage func(llm.UsageMeta), userMsg string, pctx prompt.Context, extraSystem ...string) (string, error) {
	meta.LLMInvoked = true
	msgs = prependChatSystem(chatCtx, pctx, msgs, extraSystem...)
	const streamCoTID = "cot-stream"
	meta.StartCoT(streamCoTID)
	cotStarted := false
	replyStarted := false
	var answer strings.Builder
	var reasoning strings.Builder
	answerTracker := &answerStreamTracker{}
	startGenerateReply := func() error {
		if replyStarted {
			return nil
		}
		replyStarted = true
		return emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "running", "llm")
	}
	_, usage, err := a.llm.StreamChat(ctx, chatCtx.ModelProfileID, msgs, llm.StreamHandlers{
		OnReasoning: func(delta string) error {
			if delta == "" {
				return nil
			}
			reasoning.WriteString(delta)
			if !cotStarted {
				cotStarted = true
				if err := emitCoT(onEvent, meta, streamCoTID, cotStepTitle(chatCtx.Locale, 0), delta, "markdown"); err != nil {
					return err
				}
				return nil
			}
			return emitCoTDelta(onEvent, meta, streamCoTID, delta)
		},
		OnContent: func(delta string) error {
			if delta == "" {
				return nil
			}
			answer.WriteString(delta)
			answerTracker.appendRaw(delta)
			visible := strings.TrimSpace(sanitizeAssistantAnswer(answer.String()))
			if visible != "" && isIntentOnlyAnswer(visible) && !strings.Contains(visible, "## ") {
				return nil
			}
			if err := startGenerateReply(); err != nil {
				return err
			}
			return answerTracker.emitDiff(onEvent)
		},
	})
	if usage.Billable() && onUsage != nil {
		onUsage(usage)
	}
	if err != nil {
		_ = startGenerateReply()
		_ = emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "failed", "llm")
		failMsg := streamFailureMessage(chatCtx.Locale, err)
		if llm.IsRecoverableMessageFormatError(err) {
			failMsg = genericFallbackAnswer(chatCtx.Locale)
		}
		answer.WriteString(failMsg)
		_ = onEvent("text_delta", map[string]any{"delta": failMsg})
		if !llm.IsRecoverableMessageFormatError(err) {
			_ = onEvent("error", map[string]any{"message": err.Error()})
		}
		return answer.String(), nil
	}
	if cotStarted {
		meta.FinalizeCoTDuration(streamCoTID)
		if step := meta.FindCoT(streamCoTID); step != nil {
			_ = emitCoTStep(onEvent, *step)
		}
	}
	if !replyStarted {
		_ = startGenerateReply()
	}
	rawAnswer := answer.String()
	text := strings.TrimSpace(sanitizeAssistantAnswer(rawAnswer))
	if text != "" && isIntentOnlyAnswer(text) && !strings.Contains(text, "## ") {
		if !cotStarted {
			_ = emitCoT(onEvent, meta, streamCoTID, cotStepTitle(chatCtx.Locale, 0), text, "markdown")
			cotStarted = true
		}
		meta.FinalizeCoTDuration(streamCoTID)
		if step := meta.FindCoT(streamCoTID); step != nil {
			_ = emitCoTStep(onEvent, *step)
		}
		if replyStarted {
			meta.CancelRunningStep("generate_reply")
			_ = onEvent("step_cancel", map[string]any{"id": "generate_reply"})
			replyStarted = false
		}
		_ = onEvent("text_reset", map[string]any{})
		text = ""
	} else if text == "" {
		if fallback := strings.TrimSpace(sanitizeAssistantAnswer(reasoning.String())); fallback != "" && !isIntentOnlyAnswer(fallback) {
			text = fallback
			if err := startGenerateReply(); err != nil {
				return text, err
			}
			if err := emitAnswerDeltas(onEvent, text); err != nil {
				return text, err
			}
		}
	} else if needsAnswerRepublish(rawAnswer, text) {
		if err := republishSanitizedAnswer(onEvent, text); err != nil {
			return text, err
		}
	}
	if replyStarted {
		_ = emitStep(onEvent, meta, "generate_reply", stepLabel(chatCtx.Locale, "generate_reply"), "done", "llm")
	}
	return text, nil
}

func (a *Agent) llmStreamComplete(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, msgs []map[string]string, onEvent func(string, any) error, onUsage func(llm.UsageMeta), userMsg string, history []map[string]string, loopMsgs []llm.ChatMessage, plan turn.ExecutionPlan, pctx prompt.Context, productKnowledgeContext string, extraSystem ...string) error {
	answer, err := a.llmStream(ctx, chatCtx, meta, msgs, onEvent, onUsage, userMsg, pctx, extraSystem...)
	if err != nil {
		return err
	}
	rawAnswer := answer
	answer = strings.TrimSpace(sanitizeAssistantAnswer(rawAnswer))

	if strings.TrimSpace(answer) == "" || (isIntentOnlyAnswer(answer) && !strings.Contains(answer, "## ")) {
		if ok, err := a.tryWorkspaceAuditRecovery(ctx, chatCtx, meta, history, userMsg, onEvent, onUsage); ok {
			return err
		}
		if isIntentOnlyAnswer(answer) && !strings.Contains(answer, "## ") {
			_ = onEvent("text_reset", map[string]any{})
			answer = ""
			rawAnswer = ""
		}
	}

	hints := LoopFinalizeHints{Content: rawAnswer, FinalRoundToolCalls: false}
	outcome := buildTurnOutcome(plan, meta, sageloop.WorkingMemory{}, hints)
	action := turn.DecideFinalizeAction(plan, outcome)
	artifacts := buildAgentArtifacts(meta, sageloop.WorkingMemory{}, chatCtx.Locale)

	if answer == "" && strings.TrimSpace(productKnowledgeContext) != "" &&
		(turn.IsCreateSkillIntent(chatCtx.Intent) || turn.IsSkillCreationQuestion(userMsg)) {
		if retry := a.retryProductKnowledgeAnswer(ctx, chatCtx, userMsg, productKnowledgeContext, onUsage); retry != "" {
			answer = retry
			rawAnswer = retry
			if err := emitAnswerDeltas(onEvent, retry); err != nil {
				return err
			}
		}
	}

	if answer == "" {
		switch action {
		case turn.FinalizeEvidence:
			if a.llmWouldRun(chatCtx.ModelProfileID) {
				return a.runEvidenceBuilder(ctx, plan, chatCtx, meta, history, userMsg, loopMsgs, artifacts, onEvent, onUsage, nil, sageloop.WorkingMemory{})
			}
		case turn.FinalizeReport:
			return a.ensureReportFinalAnswer(ctx, chatCtx, meta, history, userMsg, loopMsgs, answer, onEvent, onUsage, nil, nil)
		}
		if fb := productCitationFallbackAnswer(chatCtx, meta); fb != "" {
			answer = fb
		} else {
			answer = contextualFallbackAnswer(chatCtx, userMsg, meta)
		}
	} else if action == turn.FinalizeEvidence {
		if a.llmWouldRun(chatCtx.ModelProfileID) {
			return a.runEvidenceBuilder(ctx, plan, chatCtx, meta, history, userMsg, loopMsgs, artifacts, onEvent, onUsage, nil, sageloop.WorkingMemory{})
		}
	} else if action == turn.FinalizeReport {
		return a.ensureReportFinalAnswer(ctx, chatCtx, meta, history, userMsg, loopMsgs, answer, onEvent, onUsage, nil, nil)
	}

	if needsAnswerRepublish(rawAnswer, answer) {
		if err := republishSanitizedAnswer(onEvent, answer); err != nil {
			return err
		}
	} else {
		visible := strings.TrimSpace(sanitizeAssistantAnswer(rawAnswer))
		if answer != visible {
			if err := publishAnswerToClient(onEvent, visible, answer); err != nil {
				return err
			}
		}
	}
	if answer != "" && isIntentOnlyAnswer(answer) && !strings.Contains(answer, "## ") {
		if ok, err := a.tryWorkspaceAuditRecovery(ctx, chatCtx, meta, history, userMsg, onEvent, onUsage); ok {
			return err
		}
		_ = onEvent("text_reset", map[string]any{})
		fallback := contextualFallbackAnswer(chatCtx, userMsg, meta)
		if err := republishSanitizedAnswer(onEvent, fallback); err != nil {
			return err
		}
		answer = fallback
	}
	return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, answer, onUsage)
}

func (a *Agent) tryWorkspaceAuditRecovery(
	ctx context.Context,
	chatCtx ChatContext,
	meta *StreamMeta,
	history []map[string]string,
	userMsg string,
	onEvent func(string, any) error,
	onUsage func(llm.UsageMeta),
) (bool, error) {
	if !turn.LooksLikeWorkspaceOperationalStatus(chatCtx, userMsg) {
		return false, nil
	}
	var loopCache *scopeEntityCache
	if a.scopeSessions != nil {
		loopCache = a.scopeSessions.GetOrCreate(scopeSessionKey(chatCtx))
	}
	state := newLoopState(loopCache, 0)
	routeIn := turn.RouteInput{LLMEnabled: a.llmWouldRun(chatCtx.ModelProfileID)}
	auditPlan := turn.RefinePlan(chatCtx, userMsg, routeIn, turn.ScopeSignals{})
	if auditPlan.Complexity != turn.ComplexityWorkspaceAudit {
		return false, nil
	}
	_ = emitStep(onEvent, meta, "plan", stepLabel(chatCtx.Locale, "plan"), "done", "agent")
	err := a.runWorkspaceAuditTurn(ctx, chatCtx, meta, state, history, userMsg, auditPlan, onEvent, onUsage)
	return true, err
}

func (a *Agent) llmWouldRun(profileID string) bool {
	if chain, err := a.cfg.ProfileChain(profileID); err == nil {
		for _, p := range chain {
			if p.Enabled() {
				return true
			}
		}
		return false
	}
	return a.cfg.LLMEnabled()
}
