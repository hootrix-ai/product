package turn

import "testing"

func TestClassifyIntent_explicitAndSlash(t *testing.T) {
	cases := []struct {
		msg, intent, want string
	}{
		{"/analyze", "", "deep_analysis"},
		{"/improve please", "", "deep_analysis"},
		{"/cost", "", "daily_cost"},
		{"/top traces", "", "top_traces"},
		{"/drift", "", "behavior_delta"},
		{"工具调用变化", "", "behavior_delta"},
		{"hello", "analyze", "deep_analysis"},
		{"hello", "cost", "daily_cost"},
		{"随便聊聊", "", "chat"},
	}
	for _, tc := range cases {
		if got := ClassifyIntent(tc.msg, tc.intent); got != tc.want {
			t.Fatalf("ClassifyIntent(%q, %q) = %q, want %q", tc.msg, tc.intent, got, tc.want)
		}
	}
}

func TestClassifyIntent_noFalsePositiveOnAnalyzeWord(t *testing.T) {
	if got := ClassifyIntent("帮我分析一下这个错误日志", ""); got != "chat" {
		t.Fatalf("got %q, want chat", got)
	}
}

func TestClassifyIntent_scopedPrompt(t *testing.T) {
	msg := "请分析这条 Trace，并给出可执行的优化建议与下一步动作。"
	if got := ClassifyIntent(msg, ""); got != "deep_analysis" {
		t.Fatalf("got %q", got)
	}
}

func TestClassifyIntent_runDeepAnalysisPhrase(t *testing.T) {
	if got := ClassifyIntent("继续 运行 run_deep_analysis", ""); got != "deep_analysis" {
		t.Fatalf("got %q, want deep_analysis", got)
	}
}

func TestClassifyIntent_inputTokenPhrase(t *testing.T) {
	msg := "当前 trace 里哪些 span 的 input token 最高?"
	if got := ClassifyIntent(msg, ""); got != "input_tokens" {
		t.Fatalf("got %q, want input_tokens", got)
	}
}

func TestClassifyIntent_spanAnalysisPhrase(t *testing.T) {
	msg := "分析 Span ID = 019ec038-5181-7119-97c1-3d48dcc0a3ed"
	if got := ClassifyIntent(msg, ""); got != "read_span" {
		t.Fatalf("got %q, want read_span", got)
	}
}

func TestResolveIntent_explicitAnalyzeOnShortMessage(t *testing.T) {
	c := Context{Intent: "analyze"}
	if got := ResolveIntent(c, "hello"); got != "deep_analysis" {
		t.Fatalf("explicit analyze on opening turn should apply, got %q", got)
	}
}
