package feature

import (
	"testing"

	"hootrix-main-backend/service/sage/collector"
)

func TestExtract_fallsBackToTraceTotalsWhenSpansEmpty(t *testing.T) {
	bundle := &collector.FeatureBundle{
		Traces: []collector.TraceRow{{
			TraceID: "tr-1", TotalTokens: 5000, TotalCost: 0.12, DurationMs: 3200,
		}},
	}
	snap := Extract(bundle)
	if snap.TotalTokens != 5000 {
		t.Fatalf("total_tokens=%d", snap.TotalTokens)
	}
	if snap.TotalCost != 0.12 {
		t.Fatalf("total_cost=%v", snap.TotalCost)
	}
	if snap.DurationMs != 3200 {
		t.Fatalf("duration_ms=%d", snap.DurationMs)
	}
}
