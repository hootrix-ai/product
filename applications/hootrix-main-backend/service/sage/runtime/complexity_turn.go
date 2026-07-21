package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/turn"
)

func (a *Agent) runStructuredTurn(
	ctx context.Context,
	chatCtx ChatContext,
	meta *StreamMeta,
	state *loopState,
	history []map[string]string,
	userMsg string,
	intent string,
	plan turn.ExecutionPlan,
	onEvent func(string, any) error,
	onUsage func(llm.UsageMeta),
) error {
	_ = emitStep(onEvent, meta, "plan", stepLabel(chatCtx.Locale, "plan"), "done", "agent")
	spec := plan.Execution
	if spec.Tool == "" {
		return fmt.Errorf("structured turn missing execution spec")
	}
	call, err := toolCallFromSpec(spec)
	if err != nil {
		return err
	}
	if isCatalogSearchTool(spec.Tool) {
		derived, derr := a.llmDeriveCatalogSearchQuery(ctx, chatCtx, history, userMsg, spec.Tool, onUsage)
		if derr != nil {
			answer := structuredErrorAnswer(chatCtx.Locale, derr.Error())
			return a.finishStreamedAnswer(ctx, onEvent, meta, chatCtx, userMsg, answer, &streamRoundState{}, onUsage)
		}
		call, err = mergeToolCallQuery(call, derived)
		if err != nil {
			return err
		}
	}
	out := a.executeTool(ctx, chatCtx, meta, onEvent, call, state)
	if out.Err != nil {
		answer := structuredErrorAnswer(chatCtx.Locale, out.Err.Error())
		return a.finishStreamedAnswer(ctx, onEvent, meta, chatCtx, userMsg, answer, &streamRoundState{}, onUsage)
	}
	toolData := toolResultMap(out.Result)
	pctx := buildPromptContext(chatCtx, userMsg, plan, nil, promptLoopInput{})
	msgs := buildAutonomousMessages(chatCtx, history, userMsg, nil, "", pctx)
	msgs = append(msgs, llm.ChatMessage{
		"role":    "user",
		"content": structuredToolResultPrompt(spec.Tool, toolData),
	})
	meta.LLMInvoked = true
	streamed, err := a.llmStream(ctx, chatCtx, meta, msgsAsStringMaps(msgs), onEvent, onUsage, userMsg, pctx, structuredRenderInstruction(chatCtx.Locale))
	if err != nil {
		return err
	}
	finalAnswer := strings.TrimSpace(sanitizeAssistantAnswer(streamed))
	if finalAnswer != "" && structuredAnswerContradictsToolData(spec.Tool, finalAnswer, toolData) {
		finalAnswer = structuredFallbackAnswer(chatCtx.Locale, spec.Tool, toolData)
	}
	if finalAnswer == "" {
		return finalizeStructuredStream(ctx, a, onEvent, meta, chatCtx, userMsg, spec.Tool, toolData, streamed, onUsage)
	}
	if err := syncStreamedFinalAnswer(onEvent, nil, streamed, finalAnswer); err != nil {
		return err
	}
	return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, finalAnswer, onUsage)
}

func finalizeStructuredStream(
	ctx context.Context,
	a *Agent,
	onEvent func(string, any) error,
	meta *StreamMeta,
	chatCtx ChatContext,
	userMsg, toolName string,
	toolResult map[string]any,
	streamed string,
	onUsage func(llm.UsageMeta),
) error {
	visible := strings.TrimSpace(sanitizeAssistantAnswer(streamed))
	if visible != "" && !structuredAnswerContradictsToolData(toolName, visible, toolResult) {
		return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, visible, onUsage)
	}
	answer := structuredFallbackAnswer(chatCtx.Locale, toolName, toolResult)
	if answer == "" {
		answer = genericFallbackAnswer(chatCtx.Locale)
	}
	if err := emitAnswerDeltas(onEvent, answer); err != nil {
		return err
	}
	return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, answer, onUsage)
}

func toolResultMap(v any) map[string]any {
	if v == nil {
		return nil
	}
	if m, ok := v.(map[string]any); ok {
		return m
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil
	}
	return out
}

func toolCallFromSpec(spec turn.ExecutionSpec) (llm.ToolCall, error) {
	if spec.Tool == "" {
		return llm.ToolCall{}, fmt.Errorf("empty tool name")
	}
	args, err := json.Marshal(spec.Args)
	if err != nil {
		return llm.ToolCall{}, err
	}
	return llm.ToolCall{
		ID:        fmt.Sprintf("exec-%s", spec.Tool),
		Name:      spec.Tool,
		Arguments: string(args),
	}, nil
}
