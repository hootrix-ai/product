package synthesizer

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/stream"
)

func TestSynthesizeFromToolData_narrativeNoEvidenceTable(t *testing.T) {
	md := SynthesizeFromToolData(SynthesizeInput{
		Locale:      "zh-CN",
		UserMessage: "为什么 Token 这么高？",
		Meta: &stream.Meta{
			Steps: []stream.Step{
				{ID: "fetch_top_traces", Label: "拉取 Top Trace 数据", Kind: "tool"},
				{ID: "get_error_summary", Label: "汇总错误信息", Kind: "tool"},
			},
			Reasoning: []stream.Reasoning{
				{
					ID: "fetch_top_traces", Tool: "top_traces",
					Content: `{"rows":[{"trace_id":"019ec473-b751-7649-b094-d1edd1ae7a31","model":"gpt-4","total_tokens":90000}]}`,
				},
				{
					ID: "get_error_summary", Tool: "get_error_summary",
					Content: `{"failed_traces":0,"top_errors":[]}`,
				},
			},
		},
		Scaffold: EvidenceReport{Confidence: 0.8},
	})
	for _, forbidden := range []string{
		"## 依据", "top_traces", "get_error_summary", "拉取 Top Trace",
		"Workspace 统计", "| 来源 |", "read_span", "置信度", "针对您的问题",
	} {
		if strings.Contains(md, forbidden) {
			t.Fatalf("forbidden %q in:\n%s", forbidden, md)
		}
	}
	for _, want := range []string{"## 结论", "## 建议", "Token", "d1ae7a31", "## 主要发现"} {
		if !strings.Contains(md, want) {
			t.Fatalf("missing %q in:\n%s", want, md)
		}
	}
}

func TestSynthesizeFromToolData_behaviorDeltaReadable(t *testing.T) {
	md := SynthesizeFromToolData(SynthesizeInput{
		Locale:      "zh-CN",
		UserMessage: "帮我分析一下最近的 Trace，看看有什么问题，怎么优化。",
		Memory:      MemorySnapshot{RootCause: "指标 exec 从 28 变为 0"},
		Meta: &stream.Meta{
			Reasoning: []stream.Reasoning{
				{
					ID: "fetch_behavior_delta", Tool: "behavior_delta",
					Content: `{"delta":{"exec":-28},"previous":{"exec":28},"current":{"exec":0}}`,
				},
				{
					ID: "get_error_summary", Tool: "get_error_summary",
					Content: `{"failed_traces":0,"top_errors":[]}`,
				},
			},
		},
	})
	for _, forbidden := range []string{"指标 exec 从 28 变为 0", "针对您的问题", "置信度"} {
		if strings.Contains(md, forbidden) {
			t.Fatalf("forbidden %q in:\n%s", forbidden, md)
		}
	}
	for _, want := range []string{"exec 工具调用", "28", "0", "主要发现", "## 建议"} {
		if !strings.Contains(md, want) {
			t.Fatalf("missing %q in:\n%s", want, md)
		}
	}
}

func TestIsAcceptableLLMReport_narrativeFormat(t *testing.T) {
	good := "## 主要发现\n\n1. Top Trace Token 偏高。\n\n## 结论\n\nWorkspace 当前无集中错误，Top Trace Token 偏高。\n\n## 建议\n\n1. 裁剪 system prompt"
	if !IsAcceptableEvidenceAnswer(good) {
		t.Fatal("expected acceptable narrative")
	}
	legacy := "## 结论\n\nWorkspace 当前无集中错误，Top Trace Token 偏高，P95 延迟在可接受范围内，整体观测面健康。\n\n## 建议\n\n1. 裁剪 system prompt 并检查 history compaction 配置。"
	if !IsAcceptableEvidenceAnswer(legacy) {
		t.Fatal("expected acceptable legacy conclusion-only answer when long enough")
	}
	bad := "## 结论\n\nx\n\n## 依据\n\n| 来源 | 引用 | 说明 |\n| Workspace 统计 | 拉取 Top Trace | 共 15 条 |"
	if IsAcceptableEvidenceAnswer(bad) {
		t.Fatal("expected rejection of evidence table dump")
	}
}

func TestStripConfidenceFromAnswer(t *testing.T) {
	in := "## 结论\n\nok\n\n**置信度：0.98**"
	got := strings.TrimSpace(StripConfidenceFromAnswer(in))
	if strings.Contains(got, "置信度") {
		t.Fatalf("confidence not stripped: %q", got)
	}
}
