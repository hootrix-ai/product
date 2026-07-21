package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/tools"
)

func TestCatalogSearchQueryFromArgs_acceptsSpecificQuery(t *testing.T) {
	query, ok := catalogSearchQueryFromArgs(tools.NameSearchSkills, map[string]any{"query": "send email smtp"})
	if !ok || query == "" {
		t.Fatalf("expected valid query, got %q ok=%v", query, ok)
	}
}

func TestCatalogSearchQueryFromArgs_rejectsWeakSkillQuery(t *testing.T) {
	_, ok := catalogSearchQueryFromArgs(tools.NameSearchSkills, map[string]any{"query": "skill"})
	if ok {
		t.Fatal("expected weak skill query to be rejected")
	}
}

func TestCatalogSearchQueryFromArgs_rejectsWeakKnowledgeQuery(t *testing.T) {
	_, ok := catalogSearchQueryFromArgs(tools.NameSearchKnowledge, map[string]any{"query": "docs"})
	if ok {
		t.Fatal("expected weak knowledge query to be rejected")
	}
}

func TestNormalizeCatalogSearchQuery_expandsChineseEmailTopic(t *testing.T) {
	query := normalizeCatalogSearchQuery(tools.NameSearchSkills, "发邮件")
	if query == "" || query == "skill" {
		t.Fatalf("expected expanded query, got %q", query)
	}
	if !strings.Contains(strings.ToLower(query), "email") {
		t.Fatalf("expected email-related terms, got %q", query)
	}
}

func TestWeakSearchQueryResult(t *testing.T) {
	out := weakSearchQueryResult("zh-CN", tools.NameSearchSkills)
	if out["error"] != "weak_search_query" {
		t.Fatalf("unexpected result: %+v", out)
	}
}

func TestIsVagueCatalogFollowUp(t *testing.T) {
	if !isVagueCatalogFollowUp("还有哪些 同类型的 skills 推荐？") {
		t.Fatal("expected vague follow-up")
	}
	if isVagueCatalogFollowUp("有没有邮件相关 skill") {
		t.Fatal("expected specific skill discovery question")
	}
}

func TestFallbackCatalogSearchQueryFromHistory_priorUserQuestion(t *testing.T) {
	history := []map[string]string{
		{"role": "user", "content": "有没有邮件相关 skill"},
		{"role": "assistant", "content": "以下是与「send email smtp」相关的 Skill 推荐（共 3 个）："},
		{"role": "user", "content": "还有哪些 同类型的 skills 推荐？"},
	}
	query, ok := fallbackCatalogSearchQueryFromHistory(history, tools.NameSearchSkills, "还有哪些 同类型的 skills 推荐？")
	if !ok || query == "" || isWeakSkillQuery(query) {
		t.Fatalf("expected fallback query from history, got %q ok=%v", query, ok)
	}
	if !strings.Contains(strings.ToLower(query), "email") {
		t.Fatalf("expected email-related query, got %q", query)
	}
}

func TestFallbackCatalogSearchQueryFromHistory_priorAnswerTopic(t *testing.T) {
	history := []map[string]string{
		{"role": "assistant", "content": "以下是与「weather forecast」相关的 Skill 推荐（共 2 个）："},
		{"role": "user", "content": "还有哪些 同类型的 skills 推荐？"},
	}
	query, ok := fallbackCatalogSearchQueryFromHistory(history, tools.NameSearchSkills, "还有哪些 同类型的 skills 推荐？")
	if !ok || query == "" {
		t.Fatalf("expected fallback query from prior answer, got %q ok=%v", query, ok)
	}
	if !strings.Contains(strings.ToLower(query), "weather") {
		t.Fatalf("expected weather-related query, got %q", query)
	}
}

func TestParseCatalogSearchQueryLLMResponse(t *testing.T) {
	query, ok := parseCatalogSearchQueryLLMResponse(tools.NameSearchSkills, `{"query":"send email smtp","reason":"email capability"}`)
	if !ok || query == "" {
		t.Fatalf("expected valid query, got %q ok=%v", query, ok)
	}
	if _, ok := parseCatalogSearchQueryLLMResponse(tools.NameSearchSkills, ""); ok {
		t.Fatal("expected empty raw to fail")
	}
}
