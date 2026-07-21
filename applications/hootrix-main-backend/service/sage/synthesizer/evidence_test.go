package synthesizer

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/stream"
)

func TestBuildScaffold_rootCauseAndEvidence(t *testing.T) {
	report := BuildScaffoldFromFindings(FindingsBundle{
		Locale: "zh-CN",
		Memory: MemorySnapshot{
			RootCause: "数据库连接超时",
			Findings:  []string{"连接池已满，等待 30s 后超时"},
			Checked:   []string{"read_span"},
		},
		Meta: &stream.Meta{
			Citations: []stream.Citation{{
				Title:   "连接池配置",
				Source:  "openclaw_docs",
				Snippet: "默认 max_connections=10",
			}},
			Steps: []stream.Step{{
				ID:     "read_span",
				Label:  "Span A",
				Status: "done",
				Kind:   "tool",
			}},
		},
	})
	if report.RootCause != "数据库连接超时" {
		t.Fatalf("root cause: got %q", report.RootCause)
	}
	if len(report.Evidence) < 2 {
		t.Fatalf("expected at least 2 evidence items, got %d", len(report.Evidence))
	}
	if report.Confidence < 0.5 || report.Confidence > 1 {
		t.Fatalf("unexpected confidence: %f", report.Confidence)
	}
}

func TestRenderMarkdown_zh(t *testing.T) {
	md := RenderMarkdown(EvidenceReport{Confidence: 0.92}, "zh-CN")
	if !strings.Contains(md, "## 结论") {
		t.Fatalf("missing conclusion section:\n%s", md)
	}
}

func TestMergeLLMOutput_prefersStructured(t *testing.T) {
	scaffold := EvidenceReport{Confidence: 0.8, RootCause: "fallback"}
	in := SynthesizeInput{Locale: "zh-CN", Scaffold: scaffold}
	llm := "## 主要发现\n\n1. 连接池已满。\n\n## 结论\n\n数据库连接超时\n\n## 建议\n\n1. 扩大连接池\n\n**置信度：0.92**"
	got := MergeLLMOutput("zh-CN", "why timeout?", llm, in)
	if !strings.Contains(got, "数据库连接超时") {
		t.Fatalf("expected LLM text, got %q", got)
	}
	if strings.Contains(got, "置信度") {
		t.Fatalf("confidence should be stripped, got %q", got)
	}
}

func TestMergeLLMOutput_rejectsMetadataDump(t *testing.T) {
	in := SynthesizeInput{
		Locale: "zh-CN",
		Meta: &stream.Meta{
			Steps: []stream.Step{{ID: "fetch_top_traces", Label: "拉取 Top Trace 数据", Kind: "tool"}},
			Reasoning: []stream.Reasoning{{
				ID: "fetch_top_traces", Tool: "top_traces",
				Content: `{"rows":[{"model":"gpt-4","total_tokens":900}]}`,
			}},
		},
		Scaffold: EvidenceReport{Confidence: 0.8},
	}
	bad := "## 结论\n\nx\n\n## 依据\n\n| 来源 | 引用 | 说明 |\n| workspace | top_traces | rows |"
	got := MergeLLMOutput("zh-CN", "analyze", bad, in)
	if strings.Contains(got, "top_traces") || strings.Contains(got, `{"rows"`) {
		t.Fatalf("expected synthesized fallback, got %q", got)
	}
}

func TestMergeLLMOutput_emptyUsesSynthesis(t *testing.T) {
	in := SynthesizeInput{
		Locale:   "zh-CN",
		Memory:   MemorySnapshot{RootCause: "连接超时"},
		Scaffold: EvidenceReport{Confidence: 0.75},
	}
	got := MergeLLMOutput("zh-CN", "", "", in)
	if !strings.Contains(got, "连接超时") {
		t.Fatalf("expected synthesized report, got %q", got)
	}
}

func TestBuildEvidenceUserTurn_includesQuestion(t *testing.T) {
	msg := BuildEvidenceUserTurn("zh-CN", "为什么 sessions 下降？", MemorySnapshot{RootCause: "pool exhausted"}, `{"delta":{}}`)
	if !strings.Contains(msg, "为什么 sessions 下降") {
		t.Fatalf("missing user question: %q", msg)
	}
	if strings.Contains(msg, "scaffold") {
		t.Fatalf("should not include scaffold json leak: %q", msg)
	}
}
