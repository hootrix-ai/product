package runtime

import (
	"context"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/turn"
)

// CompleteTurn runs NEXT_STEP + CITATIONS + TURN_COMPLETE SSE (runtime-side).
func (a *Agent) CompleteTurn(ctx context.Context, onEvent func(string, any) error, meta *StreamMeta, chatCtx turn.Context, userMsg, answerText string, onUsage func(llm.UsageMeta)) error {
	return a.completeTurnAfterReply(ctx, onEvent, meta, chatCtx, userMsg, answerText, onUsage)
}
