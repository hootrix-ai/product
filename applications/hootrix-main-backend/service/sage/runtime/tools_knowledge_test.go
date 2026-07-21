package runtime

import (
	"context"
	"testing"

	"hootrix-main-backend/service/sage/cfg"
	"hootrix-main-backend/service/sage/knowledgeclient"
)

func TestShouldAutoRetrieveKnowledge_skipsScopedTraceQuestions(t *testing.T) {
	a := &Agent{
		cfg: cfg.Config{
			KnowledgeEnabled:      true,
			KnowledgeBaseURL:      "http://knowledge.test",
			KnowledgeAutoRetrieve: true,
		},
		knowClient: disabledKnowledgeClient{},
	}
	chatCtx := ChatContext{TraceID: "trace-1"}
	if a.shouldAutoRetrieveKnowledge(chatCtx, "Top 4 trace 的 input token 主要来自哪些 span？") {
		t.Fatal("scoped trace analysis should skip knowledge auto-retrieve")
	}
	if !a.shouldAutoRetrieveKnowledge(chatCtx, "如何安装 OpenClaw skill？") {
		t.Fatal("scoped product question should still auto-retrieve")
	}
	if a.shouldAutoRetrieveKnowledge(ChatContext{}, "Top 4 trace 的 input token 主要来自哪些 span？") {
		t.Fatal("non-scoped trace analysis should skip knowledge auto-retrieve")
	}
	if !a.shouldAutoRetrieveKnowledge(ChatContext{}, "如何安装 OpenClaw skill？") {
		t.Fatal("non-scoped product question should still auto-retrieve")
	}
}

type disabledKnowledgeClient struct{}

func (disabledKnowledgeClient) Enabled() bool { return true }

func (disabledKnowledgeClient) Search(context.Context, string, string, string, int) ([]knowledgeclient.Hit, error) {
	return nil, nil
}

func (disabledKnowledgeClient) Retrieve(context.Context, string, string, int) (knowledgeclient.RetrieveResult, error) {
	return knowledgeclient.RetrieveResult{}, nil
}

func (disabledKnowledgeClient) SearchSkills(context.Context, string, string, int) (knowledgeclient.SearchSkillsResult, error) {
	return knowledgeclient.SearchSkillsResult{}, nil
}

func (disabledKnowledgeClient) SearchPlugins(context.Context, string, string, int) (knowledgeclient.SearchPluginsResult, error) {
	return knowledgeclient.SearchPluginsResult{}, nil
}

type stubKnowledgeSearchClient struct {
	hits []knowledgeclient.Hit
}

func (c stubKnowledgeSearchClient) Enabled() bool { return true }

func (c stubKnowledgeSearchClient) Search(_ context.Context, _, _, _ string, _ int) ([]knowledgeclient.Hit, error) {
	return append([]knowledgeclient.Hit(nil), c.hits...), nil
}

func (stubKnowledgeSearchClient) Retrieve(context.Context, string, string, int) (knowledgeclient.RetrieveResult, error) {
	return knowledgeclient.RetrieveResult{}, nil
}

func (stubKnowledgeSearchClient) SearchSkills(context.Context, string, string, int) (knowledgeclient.SearchSkillsResult, error) {
	return knowledgeclient.SearchSkillsResult{}, nil
}

func (stubKnowledgeSearchClient) SearchPlugins(context.Context, string, string, int) (knowledgeclient.SearchPluginsResult, error) {
	return knowledgeclient.SearchPluginsResult{}, nil
}

func TestToolExecSearchKnowledge_returnsContextBlockWithoutUIEmit(t *testing.T) {
	a := &Agent{
		cfg: cfg.Config{KnowledgeTopK: 5},
		knowClient: stubKnowledgeSearchClient{
			hits: []knowledgeclient.Hit{{
				Score: 0.9,
				Chunk: knowledgeclient.Chunk{
					Title: "Gateway",
					URL:   "https://docs.openclaw.ai/gateway",
					Text:  "Setup gateway",
				},
			}},
		},
	}
	var events []string
	out := a.toolExecSearchKnowledge(context.Background(), ChatContext{Locale: "zh-CN"}, &StreamMeta{}, func(event string, _ any) error {
		events = append(events, event)
		return nil
	}, &loopState{citations: newCitationTracker()}, map[string]any{"query": "gateway setup"})
	if out.Err != nil {
		t.Fatalf("unexpected err: %v", out.Err)
	}
	result, ok := out.Result.(map[string]any)
	if !ok {
		t.Fatalf("expected map result, got %T", out.Result)
	}
	if result["context_block"] == "" {
		t.Fatal("expected context_block in tool result for LLM")
	}
	if result["usage_hint"] == "" {
		t.Fatal("expected usage_hint for LLM filtering guidance")
	}
	for _, ev := range events {
		if ev == "tool_result" {
			t.Fatal("search_knowledge must not emit tool_result to session UI")
		}
	}
}
