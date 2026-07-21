package runtime

import (
	"context"
	"encoding/json"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/tools"
	"hootrix-main-backend/service/sage/turn"
)

func (s *loopState) deepAnalysisExecuted() bool {
	if s == nil {
		return false
	}
	return s.telemetry.ToolCallsByName[tools.NameDeepAnalysis] > 0
}

func (a *Agent) ensureReportFinalAnswer(
	ctx context.Context,
	chatCtx ChatContext,
	meta *StreamMeta,
	history []map[string]string,
	userMsg string,
	loopMsgs []llm.ChatMessage,
	draftAnswer string,
	onEvent func(string, any) error,
	onUsage func(llm.UsageMeta),
	roundState *streamRoundState,
	state *loopState,
) error {
	if roundState != nil {
		_ = roundState.discardAnswerBuffer(onEvent, meta)
	} else if onEvent != nil {
		_ = onEvent("text_reset", map[string]any{})
	}
	_ = draftAnswer

	msgs := loopMsgs
	if len(msgs) == 0 {
		plan := turn.ExecutionPlan{Mode: turn.ModeReport}
		pctx := buildPromptContext(chatCtx, userMsg, plan, nil, promptLoopInput{})
		pctx.NeedAnalysisFormat = true
		pctx.NeedSuggestions = true
		msgs = buildAutonomousMessages(chatCtx, history, userMsg, nil, "", pctx)
	}

	var deepOutcome toolOutcome
	needsDeepRun := lastDeepAnalysisToolContent(msgs) == ""
	if state != nil && state.deepAnalysisExecuted() {
		needsDeepRun = false
	}
	if needsDeepRun {
		deepOutcome = a.toolExecDeepAnalysis(ctx, chatCtx, meta, onEvent)
		const callID = "call_deep_analysis_report"
		msgs = append(msgs, assistantToolMessage(llm.ChatTurn{
			ToolCalls: []llm.ToolCall{{ID: callID, Name: tools.NameDeepAnalysis, Arguments: "{}"}},
		}))
		msgs = append(msgs, llm.ChatMessage{
			"role":         "tool",
			"tool_call_id": callID,
			"content":      toolResultJSON(deepOutcome.Result, deepOutcome.Err),
		})
		if state != nil {
			state.absorbObservation(tools.NameDeepAnalysis, toolResultJSON(deepOutcome.Result, deepOutcome.Err), chatCtx.Locale, pageScope(chatCtx))
		}
	}
	resultMap := deepAnalysisResultMap(deepOutcome, msgs)
	actionable := FindingsHaveActionableFixes(resultMap)
	deterministic := formatActionableReportMarkdown(chatCtx.Locale, resultMap)
	_ = emitStep(onEvent, meta, "report_build", stepLabel(chatCtx.Locale, "report_build"), "running", "llm")

	if actionable && deterministic != "" {
		_ = emitStep(onEvent, meta, "report_build", stepLabel(chatCtx.Locale, "report_build"), "done", "llm")
		if roundState != nil {
			if err := syncClientAnswer(onEvent, roundState, deterministic); err != nil {
				return err
			}
		} else if err := emitTextDeltas(onEvent, deterministic); err != nil {
			return err
		}
		attachCitationsFromState(ctx, a, meta, state)
		return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, deterministic, onUsage)
	}

	if !a.llmWouldRun(chatCtx.ModelProfileID) {
		text := reportFallbackMarkdown(chatCtx.Locale, resultMap, deepOutcome.Err)
		_ = emitStep(onEvent, meta, "report_build", stepLabel(chatCtx.Locale, "report_build"), "done", "llm")
		if roundState != nil {
			if err := syncClientAnswer(onEvent, roundState, text); err != nil {
				return err
			}
		} else if text != "" {
			if err := emitTextDeltas(onEvent, text); err != nil {
				return err
			}
		}
		attachCitationsFromState(ctx, a, meta, state)
		return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, text, onUsage)
	}

	streamed, err := a.llmStream(ctx, chatCtx, meta, msgsAsStringMaps(msgs), onEvent, onUsage, userMsg, buildPromptContext(chatCtx, userMsg, turn.ExecutionPlan{Mode: turn.ModeReport}, nil, promptLoopInput{}), deepAnalysisSummarizeInstruction(chatCtx.Locale))
	_ = emitStep(onEvent, meta, "report_build", stepLabel(chatCtx.Locale, "report_build"), "done", "llm")
	if err != nil {
		return err
	}

	finalAnswer := strings.TrimSpace(sanitizeAssistantAnswer(streamed))
	if finalAnswer == "" || isIntentOnlyAnswer(finalAnswer) ||
		(actionable && (AnswerIsTooConceptual(finalAnswer) || !AnswerHasActionableFixes(finalAnswer))) {
		finalAnswer = deterministic
		if finalAnswer == "" {
			finalAnswer = reportFallbackMarkdown(chatCtx.Locale, resultMap, deepOutcome.Err)
		}
	}

	if err := syncStreamedFinalAnswer(onEvent, roundState, streamed, finalAnswer); err != nil {
		return err
	}
	attachCitationsFromState(ctx, a, meta, state)
	return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, finalAnswer, onUsage)
}

func deepAnalysisResultMap(fallback toolOutcome, msgs []llm.ChatMessage) map[string]any {
	if fallback.Result != nil || fallback.Err != nil {
		if fallback.Err != nil {
			return map[string]any{"error": fallback.Err.Error()}
		}
		if m, ok := fallback.Result.(map[string]any); ok {
			return m
		}
	}
	raw := lastDeepAnalysisToolContent(msgs)
	if raw == "" {
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err == nil {
		return m
	}
	return nil
}

func reportFallbackMarkdown(locale string, result map[string]any, execErr error) string {
	if execErr != nil {
		return execErr.Error()
	}
	if result == nil {
		return formatFindingsMarkdown(locale, map[string]any{"job_done": false, "job_status": "missing"})
	}
	return formatFindingsMarkdown(locale, result)
}

func lastDeepAnalysisToolContent(msgs []llm.ChatMessage) string {
	for i := len(msgs) - 1; i >= 0; i-- {
		role, _ := msgs[i]["role"].(string)
		if role != "tool" {
			continue
		}
		content, _ := msgs[i]["content"].(string)
		if strings.Contains(content, `"findings"`) || strings.Contains(content, `"job_status"`) {
			return content
		}
	}
	return ""
}
