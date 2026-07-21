package runtime

import (
	"testing"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/feature/pathev"
)

func TestScopeEntityCache_seedAndScan(t *testing.T) {
	cache := newScopeEntityCache()
	bundle := &collector.FeatureBundle{}
	bundle.Scope.TraceID = "tr-1"
	bundle.Spans = []collector.SpanRow{
		{SpanID: "s1", Name: "llm", Tokens: 500, InputSummary: "hello"},
	}
	card := feature.TraceCard{ScopeType: "trace", ScopeRef: "tr-1", TotalTokens: 500}
	cache.seedFromOverview(ChatContext{TraceID: "tr-1", Locale: "en"}, bundle, card)

	doc, ok := cache.get("trace", "tr-1")
	if !ok {
		t.Fatal("trace not cached")
	}
	results, err := pathev.Evaluate(".spans[0].name", doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0] != "llm" {
		t.Fatalf("got %v", results)
	}
}

func TestEntityCacheKey(t *testing.T) {
	if entityCacheKey("Trace", "ABC") != "trace:ABC" {
		t.Fatal("key normalization failed")
	}
}

func TestScopeEntityCache_resolveScopeFallback(t *testing.T) {
	cache := newScopeEntityCache()
	bundle := &collector.FeatureBundle{}
	bundle.Scope.TraceID = "tr-full-id"
	bundle.Spans = []collector.SpanRow{
		{SpanID: "abc123def456", Name: "tool", InputSummary: "keyword hit"},
	}
	card := feature.TraceCard{ScopeType: "trace", ScopeRef: "tr-full-id"}
	cache.seedFromOverview(ChatContext{TraceID: "tr-full-id", Locale: "en"}, bundle, card)

	doc, ok := cache.resolve("trace", "tr-full-id", ChatContext{TraceID: "tr-full-id"})
	if !ok || doc == nil {
		t.Fatal("expected trace doc")
	}

	doc, ok = cache.resolve("span", "def456", ChatContext{TraceID: "tr-full-id"})
	if !ok || doc == nil {
		t.Fatal("expected span suffix match")
	}
}
