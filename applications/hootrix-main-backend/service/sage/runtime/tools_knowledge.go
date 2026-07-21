package runtime

import (
	"context"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/knowledgeclient"
	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/tools"
	"hootrix-main-backend/service/sage/turn"
)

func (a *Agent) toolExecSearchKnowledge(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, state *loopState, args map[string]any) toolOutcome {
	query, ok := catalogSearchQueryFromArgs(tools.NameSearchKnowledge, args)
	if !ok {
		return toolOutcome{Result: weakSearchQueryResult(chatCtx.Locale, tools.NameSearchKnowledge), StepID: "search_knowledge"}
	}
	if !a.knowClient.Enabled() {
		return toolOutcome{Err: fmt.Errorf("knowledge index not available")}
	}
	stepID := "search_knowledge"
	_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "running", "tool")

	limit := intArg(args, "limit", a.cfg.KnowledgeTopK)
	sources := strArg(args, "sources", "all")
	hits, err := a.knowClient.Search(ctx, chatCtx.ModelProfileID, query, sources, limit)
	if err != nil {
		_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "failed", "tool")
		return toolOutcome{Err: err}
	}
	if state != nil && state.citations != nil {
		state.citations.AddHits(hits)
	}

	contextBlock := knowledgeclient.FormatContextBlock(hits)
	out := map[string]any{
		"query":         query,
		"count":         len(hits),
		"context_block": contextBlock,
		"usage_hint":    knowledgeToolUsageHint(chatCtx.Locale),
	}
	if contextBlock == "" {
		out["message"] = knowledgeToolEmptyHint(chatCtx.Locale, query)
	}

	_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "done", "tool")
	// Raw retrieval is LLM context only — do not emit tool_result to the session UI.
	return toolOutcome{Result: out, StepID: stepID}
}

func (a *Agent) autoRetrieveKnowledge(ctx context.Context, chatCtx ChatContext, userMsg string, state *loopState, onUsage func(llm.UsageMeta)) string {
	if !a.shouldAutoRetrieveKnowledge(chatCtx, userMsg) {
		return ""
	}
	result, err := a.knowClient.Retrieve(ctx, chatCtx.ModelProfileID, userMsg, a.cfg.KnowledgeTopK)
	if err != nil || result.ContextBlock == "" {
		return ""
	}
	if state != nil && state.citations != nil {
		state.citations.AddCitations(result.Citations)
	}
	return result.ContextBlock
}

func (a *Agent) shouldAutoRetrieveKnowledge(chatCtx ChatContext, userMsg string) bool {
	if !a.cfg.KnowledgeServiceEnabled() || !a.cfg.KnowledgeAutoRetrieve || !a.knowClient.Enabled() {
		return false
	}
	lower := strings.ToLower(strings.TrimSpace(userMsg))
	if !messageNeedsProductKnowledge(userMsg) && !turn.IsProductConfigurationQuestion(userMsg) && !isSkillDiscoveryPhrase(lower) && !turn.IsCreateSkillIntent(turn.ClassifyIntent(userMsg, "")) && !turn.IsSkillCreationQuestion(userMsg) {
		return false
	}
	return true
}

func knowledgeToolUsageHint(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "以上为向量检索候选片段，可能含无关内容。仅采纳与用户问题相关的部分，忽略低相关或重复片段；在最终回复中筛选总结，不要逐条复述检索结果。"
	}
	return "The snippets above are vector-retrieval candidates and may include irrelevant hits. Use only parts relevant to the user's question; ignore low-relevance or duplicate snippets and synthesize a filtered answer — do not dump raw retrieval rows."
}

func knowledgeToolEmptyHint(locale, query string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		if query != "" {
			return fmt.Sprintf("未找到与「%s」相关的知识库文档。请尝试换关键词或说明具体场景。", query)
		}
		return "未找到相关知识库文档。请尝试换关键词或说明具体场景。"
	}
	if query != "" {
		return fmt.Sprintf("No knowledge base documents matched “%s”. Try different keywords or add scenario detail.", query)
	}
	return "No knowledge base documents matched. Try different keywords or add scenario detail."
}

func messageNeedsProductKnowledge(msg string) bool {
	return turn.MessageNeedsProductKnowledge(msg)
}
