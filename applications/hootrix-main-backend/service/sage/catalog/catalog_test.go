package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"hootrix-main-backend/service/sage/cfg"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

func TestBuildSearchQuery_truncates(t *testing.T) {
	long := string(make([]byte, 400))
	for i := range long {
		long = long[:i] + "a" + long[i+1:]
	}
	q := BuildSearchQuery(long)
	if len(q) > maxQueryLen {
		t.Fatalf("query too long: %d", len(q))
	}
}

func TestResolveSkill_clawhubAndFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/search" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"results": []map[string]any{{
				"slug": "web-search", "owner": "openclaw", "displayName": "Web Search", "score": 0.9,
			}},
		})
	}))
	defer srv.Close()

	resolver := NewResolver(cfg.Config{
		ClawHubRegistry:      srv.URL,
		ClawHubSearchLimit:   5,
		CatalogMinConfidence: 0.5,
	}, nil)

	bundle := &collector.FeatureBundle{
		Traces: []collector.TraceRow{{TraceID: "t1", MetadataJSON: `{"created_from":"openclaw"}`}},
		Spans:  []collector.SpanRow{{SpanID: "s1", Name: "llm", SemanticKind: "LLM", InputSummary: "search the web for news"}},
	}
	snap := feature.Extract(bundle)
	in := buildResolveInput(bundle, snap)
	got := resolver.ResolveSkill(context.Background(), in, "")
	if got == nil || got.Slug != "web-search" {
		t.Fatalf("expected web-search, got %+v", got)
	}
	if got.Install == "" {
		t.Fatal("expected install command")
	}
}

func TestFallbackHints_skillMatch(t *testing.T) {
	bundle := &collector.FeatureBundle{
		Spans: []collector.SpanRow{{SpanID: "s1", Name: "llm", SemanticKind: "LLM", InputSummary: "please review this pull request diff"}},
	}
	snap := feature.Extract(bundle)
	hints := FallbackHints(bundle, snap)
	if hints.Skill == nil || hints.Skill.Slug != "code-review" {
		t.Fatalf("expected code-review fallback, got %+v", hints.Skill)
	}
}

func TestPluginInstallCmd(t *testing.T) {
	cmd := PluginInstallCmd("@hootrix/openclaw-hootrix-trace")
	if cmd != "openclaw plugins install clawhub:@hootrix/openclaw-hootrix-trace" {
		t.Fatalf("unexpected cmd: %s", cmd)
	}
}
