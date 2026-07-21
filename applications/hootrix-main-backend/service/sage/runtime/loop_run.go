package runtime

import (
	"context"
	"fmt"
	"time"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/turn"
)

type loopRunInput struct {
	chatCtx           turn.Context
	meta              *StreamMeta
	msgs              []llm.ChatMessage
	tools             []map[string]any
	state             *loopState
	history           []map[string]string
	userMsg           string
	chipTurn          bool
	overviewTruncated bool
	plan              turn.ExecutionPlan
}

func loopRun(ctx context.Context, a *Agent, in loopRunInput, onEvent func(string, any) error, onUsage func(llm.UsageMeta)) error {
	emit := loop.Emitter(onEvent)
	var roundState *streamRoundState

	recordUsage := func(u llm.UsageMeta) {
		if in.meta != nil {
			in.meta.RecordUsage(u)
		}
		if onUsage != nil && u.Billable() {
			onUsage(u)
		}
	}

	endRoundMetrics := func() {
		in.state.metrics.endRound(onEvent, in.state.roundConfidence())
	}

	deps := loop.Deps{
		Think: func(ctx context.Context, msgs []llm.ChatMessage, _ []map[string]any, toolChoice string, round int, emit loop.Emitter) (llm.ChatTurn, llm.UsageMeta, error) {
			if round > 0 && in.state.metrics.active != nil {
				endRoundMetrics()
			}
			in.state.metrics.beginRound(round)
			roundTools := in.state.toolsForRound(round)
			roundState = &streamRoundState{cotID: fmt.Sprintf("cot-round-%d", round+1)}
			in.meta.StartCoT(roundState.cotID)
			thinkStart := time.Now()
			turnResult, usage, err := a.llm.ChatWithToolsStream(ctx, in.chatCtx.ModelProfileID, msgs, roundTools, llm.StreamToolHandlers{
				OnReasoning: func(delta string) error {
					return roundState.streamCoTDelta(onEvent, in.meta, in.chatCtx.Locale, round+1, delta)
				},
				OnContent: func(delta string) error {
					// Buffer think-phase drafts; only FinalizeAnswer emits user-visible text.
					return roundState.streamAnswerDelta(onEvent, in.meta, in.chatCtx.Locale, delta, true)
				},
			}, toolChoice)
			in.state.metrics.recordThinkUsage(usage, time.Since(thinkStart).Milliseconds())
			return turnResult, usage, err
		},
		Evaluate: func(ctx context.Context, msgs []llm.ChatMessage, plan loop.AgentPlan, turnResult llm.ChatTurn, round int, afterTools bool, emit loop.Emitter) (loop.AgentPlan, loop.PlanEvaluation) {
			_ = emitStep(onEvent, in.meta, "agent_evaluate", stepLabel(in.chatCtx.Locale, "agent_evaluate"), "running", "agent")
			updated, eval := in.state.evaluateAgentPlan(turnResult, afterTools, in.chatCtx.Locale)
			status := "done"
			if eval.NeedReplan {
				status = "running"
			}
			_ = emitStep(onEvent, in.meta, "agent_evaluate", stepLabel(in.chatCtx.Locale, "agent_evaluate"), status, "agent")
			return updated, eval
		},
		Replan: func(ctx context.Context, msgs []llm.ChatMessage, plan loop.AgentPlan, eval loop.PlanEvaluation, emit loop.Emitter) (loop.AgentPlan, llm.UsageMeta, error) {
			in.state.metrics.recordReplan()
			revised, err := a.replanAgentPlan(ctx, in.chatCtx, in.userMsg, plan, eval, recordUsage)
			if err != nil {
				return plan, llm.UsageMeta{}, err
			}
			in.state.setAgentPlan(revised)
			_ = emitReasoning(onEvent, in.meta, "agent-strategy", stepLabel(in.chatCtx.Locale, "agent_strategy"), loop.FormatPlanBlock(revised, in.chatCtx.Locale), "markdown")
			return revised, llm.UsageMeta{}, nil
		},
		ToolCall: func(ctx context.Context, call llm.ToolCall, emit loop.Emitter) string {
			start := time.Now()
			out := a.executeToolInLoop(ctx, in.chatCtx, in.meta, onEvent, call, in.state)
			in.state.metrics.recordTool(time.Since(start).Milliseconds())
			return out
		},
		BeforeToolCalls: func(turnResult llm.ChatTurn, round int, emit loop.Emitter) error {
			if roundState == nil {
				in.state.recordRound()
				return nil
			}
			if err := roundState.discardAnswerBuffer(onEvent, in.meta); err != nil {
				return err
			}
			if !roundState.cotStarted {
				_ = emitTurnCoT(onEvent, in.meta, in.chatCtx.Locale, round+1, turnResult, true)
			} else {
				_ = roundState.finalizeCoT(onEvent, in.meta)
			}
			captureReasoningLatency(in.meta, in.state, roundState.cotID)
			in.state.recordRound()
			return nil
		},
		BeforeReplanNudge: func(emit loop.Emitter) error {
			if roundState != nil {
				_ = roundState.discardAnswerBuffer(onEvent, in.meta)
				if roundState.cotStarted {
					_ = roundState.finalizeCoT(onEvent, in.meta)
					captureReasoningLatency(in.meta, in.state, roundState.cotID)
				}
			}
			endRoundMetrics()
			in.state.recordRound()
			return nil
		},
		FinalizeAnswer: func(ctx context.Context, msgs []llm.ChatMessage, content string, round int, emit loop.Emitter, chipTurn bool) error {
			if roundState != nil {
				_ = roundState.finalizeCoT(onEvent, in.meta)
				captureReasoningLatency(in.meta, in.state, roundState.cotID)
				if in.plan.ResponseKind != turn.ResponseEvidence {
					if err := roundState.flushAnswer(onEvent, in.meta, in.chatCtx.Locale); err != nil {
						return err
					}
				}
			}
			endRoundMetrics()
			hints := LoopFinalizeHints{Content: content, FinalRoundToolCalls: false}
			return a.finalizeAfterStream(ctx, in.plan, in.chatCtx, in.meta, in.history, in.userMsg, msgs, content, onEvent, onUsage, roundState, in.state.workingMemory(), in.state, hints)
		},
		ReplanAfterError: func(ctx context.Context, msgs []llm.ChatMessage, err error, emit loop.Emitter) error {
			endRoundMetrics()
			if ok, recoverErr := a.recoverLoopLLMFailure(ctx, in.plan, in.chatCtx, in.meta, in.history, in.userMsg, msgs, in.state, roundState, onEvent, onUsage, err); ok || recoverErr != nil {
				return recoverErr
			}
			pctx := buildPromptContext(in.chatCtx, in.userMsg, in.plan, nil, in.state.promptLoopInput())
			return a.llmStreamComplete(ctx, in.chatCtx, in.meta, msgsAsStringMaps(msgs), onEvent, onUsage, in.userMsg, in.history, msgs, in.plan, pctx, "", loopRecoveryUserNotice(in.chatCtx.Locale))
		},
		ReplanMaxRounds: func(ctx context.Context, msgs []llm.ChatMessage, emit loop.Emitter, chipTurn bool) error {
			endRoundMetrics()
			hints := LoopFinalizeHints{Content: "", FinalRoundToolCalls: false}
			return a.finalizeAfterStream(ctx, in.plan, in.chatCtx, in.meta, in.history, in.userMsg, msgs, "", onEvent, onUsage, nil, in.state.workingMemory(), in.state, hints)
		},
		PseudoToolCalls: func(round int, content string) []llm.ToolCall {
			calls := parsePseudoToolCalls(round, content)
			return filterAllowedToolCalls(calls, in.state.allowedTools, in.state.recordRejected)
		},
		ShouldReplanNudge: func(content string, round, maxRounds int, requiresTools bool) bool {
			if round+1 >= maxRounds || !requiresTools {
				return false
			}
			return isIntentOnlyAnswer(content) || containsPseudoToolCallText(content)
		},
		NudgeMessage: func() string {
			return toolExecutionNudge(in.chatCtx.Locale, in.userMsg)
		},
		WrapUpMessage: func() string {
			return wrapUpAfterMaxTools(in.chatCtx.Locale)
		},
		AttachLoopMeta: func(agentPlan loop.AgentPlan, overviewTruncated bool, emit loop.Emitter) {
			in.state.attachMeta(in.meta, overviewTruncated, agentPlan)
			finalizeTurnMetrics(in.meta, in.state.metrics.loops(), in.state.metrics.replanCount,
				in.state.metrics.planPromptTokens, in.state.metrics.planCompletionTokens,
				in.plan.Confidence, in.state)
			_ = emitStreamMeta(onEvent, in.meta)
		},
		StrategyStep: func(status string, emit loop.Emitter) {
			_ = emitStep(onEvent, in.meta, "agent_strategy", stepLabel(in.chatCtx.Locale, "agent_strategy"), status, "agent")
		},
		EvaluateStep: func(status string, emit loop.Emitter) {
			_ = emitStep(onEvent, in.meta, "agent_evaluate", stepLabel(in.chatCtx.Locale, "agent_evaluate"), status, "agent")
		},
		ReplanStep: func(status string, emit loop.Emitter) {
			_ = emitStep(onEvent, in.meta, "agent_replan", stepLabel(in.chatCtx.Locale, "agent_replan"), status, "agent")
		},
		PlanStep: func(status string, emit loop.Emitter) {
			_ = emitStep(onEvent, in.meta, "plan", stepLabel(in.chatCtx.Locale, "plan"), status, "agent")
		},
		ThinkMessages: func(base []llm.ChatMessage, round int) []llm.ChatMessage {
			return in.state.thinkMessages(base, in.chatCtx.Locale)
		},
		RecordObservation: func(toolName, content string) {
			in.state.absorbObservation(toolName, content, in.chatCtx.Locale, pageScope(in.chatCtx))
		},
		MemoryStep: func(status string, emit loop.Emitter) {
			_ = emitStep(onEvent, in.meta, "agent_memory", stepLabel(in.chatCtx.Locale, "agent_memory"), status, "agent")
			if status == "done" && emit != nil {
				block := loop.FormatMemorySummary(in.state.workingMemory(), in.chatCtx.Locale)
				if block != "" {
					_ = emitReasoning(onEvent, in.meta, "agent-memory", stepLabel(in.chatCtx.Locale, "agent_memory"), block, "markdown")
				}
			}
		},
	}

	if in.plan.NeedPlanner {
		deps.CreatePlan = func(ctx context.Context, msgs []llm.ChatMessage, emit loop.Emitter) (loop.AgentPlan, llm.UsageMeta, error) {
			var planUsage llm.UsageMeta
			plan, err := a.createAgentPlan(ctx, in.chatCtx, in.userMsg, in.plan, func(u llm.UsageMeta) {
				planUsage = u
				recordUsage(u)
			})
			if err != nil {
				return loop.AgentPlan{}, llm.UsageMeta{}, err
			}
			in.state.metrics.recordPlanUsage(planUsage)
			in.state.setAgentPlan(plan)
			return plan, llm.UsageMeta{}, nil
		}
		deps.EmitStrategy = func(plan loop.AgentPlan, emit loop.Emitter) error {
			block := loop.FormatPlanBlock(plan, in.chatCtx.Locale)
			return emitReasoning(onEvent, in.meta, "agent-strategy", stepLabel(in.chatCtx.Locale, "agent_strategy"), block, "markdown")
		}
	}

	requiresTools := in.plan.NeedPlanner || turn.RequiresToolExecution(in.userMsg) || in.plan.Execution.Tool != ""

	err := loop.Run(ctx, loop.Config{
		ChatCtx:           in.chatCtx,
		Messages:          in.msgs,
		Tools:             in.tools,
		UserMsg:           in.userMsg,
		ChipTurn:          in.chipTurn,
		OverviewTruncated: in.overviewTruncated,
		RequiresTools:     requiresTools,
		MaxRounds:         in.plan.MaxRounds,
		ExecutionTool:     in.plan.Execution.Tool,
		ExecutionArgs:     in.plan.Execution.Args,
	}, deps, emit, recordUsage)
	return err
}
