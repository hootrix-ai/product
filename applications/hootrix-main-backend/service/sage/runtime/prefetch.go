package runtime

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/turn"
)

const prefetchAutonomousBudget = 10 * time.Second

type autonomousPrefetch struct {
	overview        *scopeOverview
	knowledgeBlock  string
	traceSkillBlock string
	traceSkillHits  []skillHitPublic
}

type prefetchOptions struct {
	onEvent         func(string, any) error
	meta            *StreamMeta
	skipTraceSkills bool
	plan            turn.ExecutionPlan
}

// prefetchAutonomous loads context progressively: overview → judge → knowledge → judge → skills.
func (a *Agent) prefetchAutonomous(
	ctx context.Context,
	chatCtx ChatContext,
	userMsg string,
	state *loopState,
	onUsage func(llm.UsageMeta),
	opts prefetchOptions,
) autonomousPrefetch {
	var out autonomousPrefetch
	scoped := isScopedChat(chatCtx)
	mightKnowledge := a.shouldAutoRetrieveKnowledge(chatCtx, userMsg)

	if !scoped && !mightKnowledge {
		return out
	}

	pctx, cancel := context.WithTimeout(ctx, prefetchAutonomousBudget)
	defer cancel()
	stopKeepalive := prefetchKeepalive(pctx, opts.onEvent)
	defer stopKeepalive()

	// Stage 1: scope overview
	if scoped {
		out.overview = a.loadScopeOverviewStaged(pctx, chatCtx, opts)
	}

	need := a.resolveContextNeed(pctx, chatCtx, userMsg, out.overview, onUsage, opts.onEvent, opts.meta)

	// Stage 2: product knowledge (optional)
	if need.Knowledge && a.shouldAutoRetrieveKnowledge(chatCtx, userMsg) {
		if opts.onEvent != nil && opts.meta != nil {
			_ = emitStep(opts.onEvent, opts.meta, "prefetch_knowledge", stepLabel(chatCtx.Locale, "prefetch_knowledge"), "running", "tool")
		}
		block := a.autoRetrieveKnowledge(pctx, chatCtx, userMsg, state, onUsage)
		if block != "" {
			out.knowledgeBlock = block
		}
		if opts.onEvent != nil && opts.meta != nil {
			_ = emitStep(opts.onEvent, opts.meta, "prefetch_knowledge", stepLabel(chatCtx.Locale, "prefetch_knowledge"), "done", "tool")
		}
	}

	// Stage 3: trace skill hints (optional)
	if need.Skills && scoped && !opts.skipTraceSkills && out.overview != nil {
		if opts.onEvent != nil && opts.meta != nil {
			_ = emitStep(opts.onEvent, opts.meta, "prefetch_skills", stepLabel(chatCtx.Locale, "prefetch_skills"), "running", "tool")
		}
		block, hits := a.autoSuggestSkillsForTrace(pctx, chatCtx, out.overview, state)
		out.traceSkillBlock = block
		out.traceSkillHits = hits
		if opts.onEvent != nil && opts.meta != nil {
			_ = emitStep(opts.onEvent, opts.meta, "prefetch_skills", stepLabel(chatCtx.Locale, "prefetch_skills"), "done", "tool")
		}
	}

	return out
}

func (a *Agent) loadScopeOverviewStaged(ctx context.Context, chatCtx ChatContext, opts prefetchOptions) *scopeOverview {
	key := scopeSessionKey(chatCtx)
	if a.scopeSessions != nil && key != "" {
		if cached, ok := a.scopeSessions.GetOverview(key); ok && cached != nil {
			if opts.onEvent != nil && opts.meta != nil {
				_ = emitStep(opts.onEvent, opts.meta, "fetch_scope_card", stepLabelScoped(chatCtx, "fetch_scope_card"), "done", "tool")
				emitScopeTraceCard(opts.onEvent, opts.meta, chatCtx, cached.Card)
			}
			return cached
		}
	}

	if opts.onEvent != nil && opts.meta != nil {
		_ = emitStep(opts.onEvent, opts.meta, "fetch_scope_card", stepLabelScoped(chatCtx, "fetch_scope_card"), "running", "tool")
	}

	loaded, err := a.loadScopeOverview(ctx, chatCtx)
	if opts.onEvent != nil && opts.meta != nil {
		status := "done"
		if err != nil || loaded == nil {
			status = "failed"
		}
		_ = emitStep(opts.onEvent, opts.meta, "fetch_scope_card", stepLabelScoped(chatCtx, "fetch_scope_card"), status, "tool")
		if loaded != nil {
			emitScopeTraceCard(opts.onEvent, opts.meta, chatCtx, loaded.Card)
		}
	}
	if err == nil {
		return loaded
	}
	return nil
}

func emitScopeTraceCard(onEvent func(string, any) error, meta *StreamMeta, chatCtx ChatContext, card any) {
	if onEvent == nil || meta == nil {
		return
	}
	cardJSON, err := json.Marshal(card)
	if err != nil || len(cardJSON) == 0 || string(cardJSON) == "null" {
		return
	}
	_ = emitReasoning(onEvent, meta, "trace_card", reasoningTitleScoped(chatCtx, "trace_card"), string(cardJSON), "json")
}

func prefetchKeepalive(ctx context.Context, onEvent func(string, any) error) func() {
	if onEvent == nil {
		return func() {}
	}
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-stop:
				return
			case <-ticker.C:
				_ = onEvent(StreamKeepaliveEvent, nil)
			}
		}
	}()
	return func() { close(stop) }
}

func mergeKnowledgeBlocks(parts ...string) string {
	var merged string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if merged == "" {
			merged = p
			continue
		}
		merged += "\n\n" + p
	}
	return merged
}
