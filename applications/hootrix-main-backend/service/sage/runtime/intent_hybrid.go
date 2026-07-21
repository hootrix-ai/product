package runtime

import (
	"context"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/turn"
)

// resolveTurnIntentHybrid applies rule fast-path then LLM for ambiguous Skill/Plugin catalog questions.
func (a *Agent) resolveTurnIntentHybrid(
	ctx context.Context,
	chatCtx ChatContext,
	userMsg string,
	onUsage func(llm.UsageMeta),
	onEvent func(string, any) error,
	meta *StreamMeta,
) string {
	explicit := strings.TrimSpace(chatCtx.Intent)
	if explicit != "" {
		mapped := turn.ClassifyIntent(userMsg, explicit)
		if mapped != "chat" {
			return mapped
		}
	}

	base := turn.ClassifyIntent(userMsg, "")
	if turn.IsNonCatalogDeterministicIntent(base) {
		return base
	}
	if base != "chat" {
		return base
	}

	if ci, hit := turn.ClassifyCatalogIntentRules(userMsg); hit {
		return turn.MapCatalogIntentToRuntime(ci)
	}

	if a == nil || !a.llmWouldRun(chatCtx.ModelProfileID) || !turn.MightNeedCatalogIntentLLM(userMsg) {
		return "chat"
	}

	if onEvent != nil && meta != nil {
		_ = emitStep(onEvent, meta, "intent_detect", stepLabel(chatCtx.Locale, "intent_detect"), "running", "llm")
	}
	intent, ok := a.llmDetectCatalogIntent(ctx, chatCtx, userMsg, onUsage)
	if onEvent != nil && meta != nil {
		status := "done"
		if !ok {
			status = "failed"
		}
		_ = emitStep(onEvent, meta, "intent_detect", stepLabel(chatCtx.Locale, "intent_detect"), status, "llm")
	}
	if ok {
		return intent
	}
	return "chat"
}

func (a *Agent) llmDetectCatalogIntent(
	ctx context.Context,
	chatCtx ChatContext,
	userMsg string,
	onUsage func(llm.UsageMeta),
) (string, bool) {
	if a == nil || a.llm == nil {
		return "", false
	}
	msgs := []map[string]string{
		{"role": "system", "content": turn.CatalogIntentDetectPrompt(chatCtx.Locale)},
		{"role": "user", "content": strings.TrimSpace(userMsg)},
	}
	raw, usage, err := a.llm.Complete(ctx, chatCtx.ModelProfileID, msgs, 16, 0)
	if onUsage != nil && usage.Billable() {
		onUsage(usage)
	}
	if err != nil {
		return "", false
	}
	ci, ok := turn.ParseCatalogIntentLLM(raw)
	if !ok || ci == turn.CatalogOther {
		if ci == turn.CatalogOther {
			return "chat", true
		}
		return "", false
	}
	return turn.MapCatalogIntentToRuntime(ci), true
}
