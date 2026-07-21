package synthesizer

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/stream"
)

func TestSummarizeTokenSpikeNarrative_peakWindow(t *testing.T) {
	meta := &stream.Meta{
		Reasoning: []stream.Reasoning{
			{
				Tool: "daily_cost",
				Content: `{
  "total_tokens": 2500000,
  "tokens_by_day": [
    {"day":"2026-06-10","tokens":100000},
    {"day":"2026-06-12","tokens":634786},
    {"day":"2026-06-13","tokens":579919},
    {"day":"2026-06-14","tokens":1096206},
    {"day":"2026-06-20","tokens":44685}
  ]
}`,
			},
			{
				Tool: "behavior_delta",
				Content: `{
  "previous":{"traces":5,"tokens":500000},
  "current":{"traces":20,"tokens":2300000},
  "delta":{"traces":15,"tokens":1800000}
}`,
			},
			{
				Tool: "top_traces",
				Content: `{
  "rows":[{"trace_id":"abc-3cf117ab","model":"gpt-4.1","total_tokens":257566}]
}`,
			},
		},
	}
	msg := "为什么 6 月 12–14 日的 token 用量突然大幅增加？"
	out := summarizeTokenSpikeNarrative(msg, meta, "zh-CN")
	if out == "" {
		t.Fatal("expected spike narrative")
	}
	for _, want := range []string{"6月12–14日", "流量型", "3cf117ab", "25.8万"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
}

func TestSummarizeTokenSpikeRecommendations_specific(t *testing.T) {
	meta := &stream.Meta{
		Reasoning: []stream.Reasoning{
			{
				Tool: "daily_cost",
				Content: `{"tokens_by_day":[{"day":"2026-06-14","tokens":1000000}]}`,
			},
			{
				Tool: "behavior_delta",
				Content: `{"previous":{"traces":5,"tokens":200000},"current":{"traces":15,"tokens":900000},"delta":{"traces":10}}`,
			},
			{
				Tool: "top_traces",
				Content: `{"rows":[{"trace_id":"x-abc12345","model":"claude","total_tokens":400000}]}`,
			},
		},
	}
	recs := summarizeTokenSpikeRecommendations("为什么 token 暴涨？", meta, "zh-CN")
	if len(recs) == 0 {
		t.Fatal("expected recommendations")
	}
	if !strings.Contains(recs[0], "Trace 数量") {
		t.Fatalf("expected volume-driven rec, got %v", recs)
	}
}
