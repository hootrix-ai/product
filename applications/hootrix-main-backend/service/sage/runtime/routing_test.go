package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

func TestEmitTextDeltas(t *testing.T) {
	var chunks []string
	err := emitTextDeltas(func(_ string, data any) error {
		m, _ := data.(map[string]any)
		if d, ok := m["delta"].(string); ok {
			chunks = append(chunks, d)
		}
		return nil
	}, strings.Repeat("a", 200))
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) < 2 {
		t.Fatalf("expected chunked delta payloads, got %d", len(chunks))
	}
	if strings.Join(chunks, "") != strings.Repeat("a", 200) {
		t.Fatal("delta mismatch")
	}
}

func TestFormatUserMessageWithOverview_spanTree(t *testing.T) {
	out := formatUserMessageWithOverview("en", "why slow?", &scopeOverview{
		JSON:        `{"trace_card":{},"span_tree":{"spans":[]}}`,
		Tier:        "FULL",
		Truncated:   false,
		IOCharLimit: 64000,
	})
	if !strings.Contains(out, "span_tree") {
		t.Fatalf("missing span_tree in overview: %s", out)
	}
}

func TestBuildBudgetAwareOverview_integration(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Scope.TraceID = "t1"
	bundle.Spans = []collector.SpanRow{{SpanID: "s1", Name: "x", InputSummary: "hi"}}
	card := feature.TraceCard{CompressionTier: string(feature.TierFull)}
	sized := feature.BuildBudgetAwareOverview(bundle, card, 50_000, "en")
	if len(sized.Overview.SpanTree.Spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(sized.Overview.SpanTree.Spans))
	}
}
