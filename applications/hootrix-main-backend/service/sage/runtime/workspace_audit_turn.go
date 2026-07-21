package runtime

import (
	"context"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/turn"
)

func (a *Agent) runWorkspaceAuditTurn(
	ctx context.Context,
	chatCtx ChatContext,
	meta *StreamMeta,
	state *loopState,
	history []map[string]string,
	userMsg string,
	plan turn.ExecutionPlan,
	onEvent func(string, any) error,
	onUsage func(llm.UsageMeta),
) error {
	_ = emitStep(onEvent, meta, "plan", stepLabel(chatCtx.Locale, "plan"), "done", "agent")

	batch := plan.ExecutionBatch
	if len(batch) == 0 {
		batch = turn.WorkspaceAuditBatch(userMsg)
	}

	scope := pageScope(chatCtx)
	for _, spec := range batch {
		call, err := toolCallFromSpec(spec)
		if err != nil {
			continue
		}
		state.markSeen(call.Name, call.Arguments)
		state.recordToolCall(call.Name)
		out := a.executeTool(ctx, chatCtx, meta, onEvent, call, state)
		content := toolResultJSON(out.Result, out.Err)
		state.recordOutput(len(content))
		state.absorbObservation(call.Name, content, chatCtx.Locale, scope)
	}

	artifacts := buildAgentArtifacts(meta, state.workingMemory(), chatCtx.Locale)
	return a.runEvidenceBuilder(ctx, plan, chatCtx, meta, history, userMsg, nil, artifacts, onEvent, onUsage, nil, state.workingMemory())
}
