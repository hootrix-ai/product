package synthesizer

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/stream"
)

func TestIsSparseDailyCostCoverageQuestion_userExample(t *testing.T) {
	msg := "为什么最近30天只有4天有 token 消耗记录，是 Agent 没有被调用还是上报配置有问题？"
	if !IsSparseDailyCostCoverageQuestion(msg) {
		t.Fatal("expected sparse coverage question")
	}
	if IsTokenSpikeInvestigation(msg) {
		t.Fatal("coverage question should not be token spike investigation")
	}
}

func TestSummarizeSparseCoverageNarrative(t *testing.T) {
	meta := &stream.Meta{
		Reasoning: []stream.Reasoning{
			{
				Tool: "daily_cost",
				Content: `{
  "total_tokens": 2355596,
  "tokens_by_day": [
    {"day":"2026-06-12","tokens":634786},
    {"day":"2026-06-13","tokens":579919},
    {"day":"2026-06-14","tokens":1096206},
    {"day":"2026-06-20","tokens":44685}
  ]
}`,
			},
			{
				Tool: "behavior_delta",
				Content: `{"previous":{"traces":2},"current":{"traces":8},"delta":{"traces":6,"exec":39}}`,
			},
		},
	}
	msg := "为什么最近30天只有4天有 token 消耗记录，是 Agent 没有被调用还是上报配置有问题？"
	out := summarizeSparseCoverageNarrative(msg, meta, "zh-CN")
	if out == "" {
		t.Fatal("expected coverage narrative")
	}
	for _, want := range []string{"30 天", "4 天", "Agent 调用频率低", "2026-06-12"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
}

func TestBuildTopTracesTable_skipsForCoverageQuestion(t *testing.T) {
	meta := &stream.Meta{
		Reasoning: []stream.Reasoning{{
			Tool:    "top_traces",
			Content: `{"rows":[{"trace_id":"019ec038-5180-704f-9028-5954bb4ea18f","total_tokens":100}]}`,
		}},
	}
	msg := "为什么最近30天只有4天有 token 消耗记录？"
	if table := buildTopTracesTable(msg, meta, "zh-CN"); table != "" {
		t.Fatalf("expected no top traces table, got %q", table)
	}
}
