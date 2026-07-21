package runtime

import (
	"context"
	"log"

	"hootrix-main-backend/service/sage/billing"
	"hootrix-main-backend/service/sage/llm"
)

func (a *Agent) chargeLLMUsage(ctx context.Context, chatCtx ChatContext, callIndex int, usage llm.UsageMeta) float64 {
	if a == nil || a.db == nil || chatCtx.UserID == 0 || !usage.Billable() {
		return 0
	}
	idem := billing.ChatLLMIdempotencyKey(chatCtx.ConversationID, chatCtx.MessageID, callIndex, usage.Model)
	charged, err := billing.ChargeLLMUsage(ctx, a.db, chatCtx.UserID, chatCtx.OwnerUserID, usage, idem, map[string]interface{}{
		"conversation_id": chatCtx.ConversationID,
		"message_id":      chatCtx.MessageID,
		"call_index":      callIndex,
	})
	if err != nil {
		log.Printf("sage llm billing failed user=%s: %v", chatCtx.OwnerUserID, err)
		return 0
	}
	return charged
}
