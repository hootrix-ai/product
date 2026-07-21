package billing

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"hootrix-main-backend/service/sage/cfg"
	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sitecredit"
)

// ChargeLLMUsage bills a Sage LLM call after provider usage is known.
func ChargeLLMUsage(ctx context.Context, db *gorm.DB, userID uint64, userPublicID string, usage llm.UsageMeta, idempotencyKey string, extraMeta map[string]interface{}) (float64, error) {
	if db == nil || userID == 0 || !usage.Billable() {
		return 0, nil
	}
	pricing := cfg.LoadCreditPricing()
	rates := pricing.ResolveModelRates(usage.ProfileID, usage.Model)
	amount := pricing.CalculateTokenCredits(rates, usage.PromptTokens, usage.CompletionTokens)
	if amount <= 0 {
		return 0, nil
	}
	meta := map[string]interface{}{
		"model":           usage.Model,
		"profile_id":      usage.ProfileID,
		"input_tokens":    usage.PromptTokens,
		"output_tokens":   usage.CompletionTokens,
		"credits_per_1k_in":  rates.CreditsPer1kInput,
		"credits_per_1k_out": rates.CreditsPer1kOutput,
	}
	for k, v := range extraMeta {
		meta[k] = v
	}
	charged, apiErr := sitecredit.Consume(ctx, db, sitecredit.ConsumeInput{
		UserID:         userID,
		UserPublicID:   userPublicID,
		MeterSlug:      "ai_agent.tokens",
		Quantity:       float64(usage.TotalTokens()),
		Amount:         amount,
		IdempotencyKey: idempotencyKey,
		Metadata:       meta,
	})
	if apiErr != nil {
		return 0, fmt.Errorf("%s", apiErr.MessageEN)
	}
	return charged, nil
}

// ChatLLMIdempotencyKey builds a stable idempotency key for chat LLM calls.
func ChatLLMIdempotencyKey(conversationID string, messageID uint64, callIndex int, model string) string {
	conv := strings.TrimSpace(conversationID)
	if conv == "" {
		conv = "ephemeral"
	}
	return fmt.Sprintf("sage-llm:%s:%d:%d:%s", conv, messageID, callIndex, strings.TrimSpace(model))
}

// JobLLMIdempotencyKey builds a stable idempotency key for analysis job LLM calls.
func JobLLMIdempotencyKey(jobPublicID string, callIndex int, model string) string {
	return fmt.Sprintf("sage-job-llm:%s:%d:%s", strings.TrimSpace(jobPublicID), callIndex, strings.TrimSpace(model))
}
