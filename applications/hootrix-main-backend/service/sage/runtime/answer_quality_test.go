package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/synthesizer"
)

func TestIsIntentOnlyAnswer(t *testing.T) {
	chipReply := "我来获取 Top 4 的详细 span 数据，分析 input token 的具体构成。"
	if !isIntentOnlyAnswer(chipReply) {
		t.Fatalf("expected intent-only reply")
	}

	thinkReply := `用户问的是 '最近运行情况怎么样？'，这是一个关于工作区运行情况的通用查询。

根据上下文：
- 工作区名称：Hermes-Agent
- 页面数据：{"locale":"zh-CN","page":"general","trace_count":7,"workspace_name":"Hermes-Agent"}

这意味着用户想要了解这个工作区的整体运行状况。我需要查看工作区内的 traces 来分析运行情况。让我先获取工作区的概览信息，看看有哪些 traces 可用。`
	if !isIntentOnlyAnswer(thinkReply) {
		t.Fatalf("expected thinking preamble to be intent-only")
	}

	substantive := "## 结论\n\nTop 4 input token 占比超过 99%。\n\n## 依据\n\n来自 get_top_traces。"
	if isIntentOnlyAnswer(substantive) {
		t.Fatalf("expected substantive reply")
	}

	identity := "我是 Sage，OpenClaw 的 AI 智能分析专家。"
	if isIntentOnlyAnswer(identity) {
		t.Fatalf("short identity intro should not be intent-only")
	}
}

func TestFormatActionableUserMessage_passesQuestionThrough(t *testing.T) {
	chip := "Top 4 trace 的 input token 主要来自哪些 span？"
	got := formatActionableUserMessage("zh-CN", chip)
	if got != chip {
		t.Fatalf("expected question unchanged, got %q", got)
	}
	legacy := "请继续：Top 4 的 input token 占比均 >99%"
	got = formatActionableUserMessage("zh-CN", legacy)
	if strings.Contains(got, "请继续：") {
		t.Fatalf("expected legacy prefix stripped, got %q", got)
	}
}

func TestRequiresToolExecution(t *testing.T) {
	chip := "请继续：Top 4 的 input token 占比均 >99%"
	if !requiresToolExecution(chip) {
		t.Fatal("legacy chip follow-up should require tool execution")
	}
	if requiresToolExecution("谢谢") {
		t.Fatal("simple thanks should not require tools")
	}
}

func TestBuildToolResultsSummary(t *testing.T) {
	meta := &StreamMeta{
		Steps: []StreamStep{
			{ID: "scan", Label: "Scan", Status: "failed", Kind: "tool"},
		},
	}
	got := synthesizer.ToolResultsSummary(meta)
	if !strings.Contains(got, "failed") {
		t.Fatalf("expected failed step in summary, got %q", got)
	}
}
