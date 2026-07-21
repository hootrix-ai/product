package runtime

import (
	"strings"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/feature/pathev"
)

// scopeEntityCache holds JSON entities the agent can scan during one loop run.
type scopeEntityCache struct {
	entities map[string]any
}

func newScopeEntityCache() *scopeEntityCache {
	return &scopeEntityCache{entities: make(map[string]any)}
}

func entityCacheKey(entityType, id string) string {
	return strings.ToLower(strings.TrimSpace(entityType)) + ":" + strings.TrimSpace(id)
}

func (c *scopeEntityCache) populated() bool {
	return c != nil && len(c.entities) > 0
}

func (c *scopeEntityCache) put(entityType, id string, doc any) {
	if c == nil || doc == nil {
		return
	}
	generic, err := pathev.ToGeneric(doc)
	if err != nil {
		return
	}
	c.entities[entityCacheKey(entityType, id)] = generic
}

func (c *scopeEntityCache) get(entityType, id string) (any, bool) {
	if c == nil {
		return nil, false
	}
	v, ok := c.entities[entityCacheKey(entityType, id)]
	return v, ok
}

// resolve finds a cached entity, with scope and span-suffix fallbacks for agent tool calls.
func (c *scopeEntityCache) resolve(entityType, id string, chatCtx ChatContext) (any, bool) {
	if doc, ok := c.get(entityType, id); ok {
		return doc, true
	}
	if entityType == "span" {
		if doc, ok := c.getSpanByRef(id); ok {
			return doc, true
		}
	}
	scopeType, scopeID := scopedEntityRef(chatCtx)
	if entityType == scopeType && scopeID != "" {
		if doc, ok := c.get(scopeType, scopeID); ok {
			return doc, true
		}
	}
	return nil, false
}

func (c *scopeEntityCache) getSpanByRef(ref string) (any, bool) {
	ref = strings.TrimSpace(ref)
	if c == nil || ref == "" {
		return nil, false
	}
	if doc, ok := c.get("span", ref); ok {
		return doc, true
	}
	refLower := strings.ToLower(ref)
	var suffixMatch any
	for key, doc := range c.entities {
		if !strings.HasPrefix(key, "span:") {
			continue
		}
		spanID := strings.TrimPrefix(key, "span:")
		if len(refLower) >= 6 && strings.HasSuffix(strings.ToLower(spanID), refLower) {
			suffixMatch = doc
		}
	}
	if suffixMatch != nil {
		return suffixMatch, true
	}
	return nil, false
}

func (c *scopeEntityCache) seedFromOverview(chatCtx ChatContext, bundle *collector.FeatureBundle, card feature.TraceCard) {
	if c == nil || bundle == nil {
		return
	}
	scopeType, scopeID := scopedEntityRef(chatCtx)
	if scopeType != "" && scopeID != "" {
		c.put(scopeType, scopeID, buildScopeScanDoc(bundle, card))
	}
	for i := range bundle.Spans {
		sp := &bundle.Spans[i]
		c.put("span", sp.SpanID, feature.ExpandSpanForAgent(sp, chatCtx.Locale))
	}
}

func scopedEntityRef(chatCtx ChatContext) (entityType, id string) {
	if chatCtx.TraceID != "" {
		return "trace", chatCtx.TraceID
	}
	if chatCtx.ThreadKey != "" {
		return "thread", chatCtx.ThreadKey
	}
	if agentID := scopedAgentID(chatCtx); agentID != "" {
		return "agent", agentID
	}
	return "", ""
}

func buildScopeScanDoc(bundle *collector.FeatureBundle, card feature.TraceCard) map[string]any {
	spans := make([]map[string]any, 0, len(bundle.Spans))
	for _, sp := range bundle.Spans {
		spans = append(spans, map[string]any{
			"span_id":        sp.SpanID,
			"trace_id":       sp.TraceID,
			"parent_span_id": sp.ParentSpanID,
			"name":           sp.Name,
			"semantic_kind":  sp.SemanticKind,
			"model":          sp.Model,
			"tokens":         sp.Tokens,
			"prompt_tokens":  sp.PromptTokens,
			"completion_tokens": sp.CompletionTokens,
			"duration_ms":    sp.DurationMs,
			"error":          sp.Error,
			"input_summary":  sp.InputSummary,
			"output_summary": sp.OutputSummary,
		})
	}
	doc := map[string]any{
		"trace_card": card,
		"spans":      spans,
		"scope": map[string]any{
			"trace_id":   bundle.Scope.TraceID,
			"thread_key": bundle.Scope.ThreadKey,
		},
	}
	if bundle.AuditSummary.ErrorEvents > 0 || len(bundle.AuditSummary.TopRiskFlags) > 0 {
		doc["audit_summary"] = map[string]any{
			"error_events":   bundle.AuditSummary.ErrorEvents,
			"loop_alerts":    bundle.AuditSummary.LoopAlerts,
			"top_risk_flags": bundle.AuditSummary.TopRiskFlags,
		}
	}
	return doc
}
