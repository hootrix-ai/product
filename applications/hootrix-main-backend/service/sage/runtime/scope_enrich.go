package runtime

import (
	"strings"

	"hootrix-main-backend/service/sage/collector"
)

// enrichChatScopeFromBundle may pin trace_id for agent-only scope when the bundle resolves to a single trace.
// Explicit thread_key scope is never promoted to trace — the user opened Sage from a conversation, not a trace detail page.
func enrichChatScopeFromBundle(chatCtx ChatContext, bundle *collector.FeatureBundle) ChatContext {
	if bundle == nil {
		return chatCtx
	}
	if chatCtx.TraceID != "" {
		return chatCtx
	}
	if strings.TrimSpace(chatCtx.ThreadKey) != "" {
		return chatCtx
	}
	if len(bundle.Traces) == 1 {
		chatCtx.TraceID = strings.TrimSpace(bundle.Traces[0].TraceID)
	}
	return chatCtx
}
