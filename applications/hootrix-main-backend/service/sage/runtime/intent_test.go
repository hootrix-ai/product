package runtime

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
		if got := classifyIntent(tc.msg, tc.intent); got != tc.want {
			t.Fatalf("classifyIntent(%q, %q) = %q, want %q", tc.msg, tc.intent, got, tc.want)
		}
	}
}

func TestClassifyIntent_noFalsePositiveOnAnalyzeWord(t *testing.T) {
	if got := classifyIntent("帮我分析一下这个错误日志", ""); got != "chat" {
		t.Fatalf("got %q, want chat", got)
	}
}

func TestClassifyIntent_scopedPrompt(t *testing.T) {
	msg := "请分析这条 Trace，并给出可执行的优化建议与下一步动作。"
	if got := classifyIntent(msg, ""); got != "deep_analysis" {
		t.Fatalf("got %q", got)
	}
}

func TestClassifyIntent_runDeepAnalysisPhrase(t *testing.T) {
	if got := classifyIntent("继续 运行 run_deep_analysis", ""); got != "deep_analysis" {
		t.Fatalf("got %q, want deep_analysis", got)
	}
}

func TestResolvedIntent_followUpGeneralQuestion(t *testing.T) {
	// Follow-up turns must not carry sticky opening intent (see site_api_sage runSageMessageStream).
	chatCtx := ChatContext{ThreadKey: "thread-1"}
	got := resolvedIntent(chatCtx, "怎么 安装 openclaw ?")
	if got != "chat" {
		t.Fatalf("follow-up general question should be chat, got %q", got)
	}
	if isDeepAnalysisIntent(got) {
		t.Fatal("should not trigger deep analysis")
	}
}

func TestResolvedIntent_explicitAnalyzeOnShortMessage(t *testing.T) {
	chatCtx := ChatContext{Intent: "analyze"}
	got := resolvedIntent(chatCtx, "hello")
	if got != "deep_analysis" {
		t.Fatalf("explicit analyze on opening turn should apply, got %q", got)
	}
}
