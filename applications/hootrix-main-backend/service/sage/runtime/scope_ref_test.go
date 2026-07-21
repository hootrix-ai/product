package runtime

import "testing"

func TestExtractScopeRefFromMessage(t *testing.T) {
	const traceID = "019ec038-5180-704f-9028-5954bb4ea18f"
	const spanID = "019ec038-5181-7119-97c1-3d48dcc0a3ed"
	cases := []struct {
		msg      string
		wantKind ScopeRefKind
		wantID   string
	}{
		{"分析 " + traceID, ScopeRefTrace, traceID},
		{"分析 Trace ID = " + traceID, ScopeRefTrace, traceID},
		{"分析 Span ID = " + spanID, ScopeRefSpan, spanID},
		{"please inspect span_id: " + spanID, ScopeRefSpan, spanID},
		{"thread_key=agent:main:feishu:dm:1", ScopeRefThread, "agent:main:feishu:dm:1"},
		{"分析 会话 id = agent:main:feishu:dm:1", ScopeRefThread, "agent:main:feishu:dm:1"},
		{"/trace " + traceID, ScopeRefTrace, traceID},
		{"/span " + spanID, ScopeRefSpan, spanID},
		{"hello world", "", ""},
	}
	for _, tc := range cases {
		kind, id := extractScopeRefFromMessage(tc.msg)
		if kind != tc.wantKind || id != tc.wantID {
			t.Fatalf("extractScopeRefFromMessage(%q) = (%q, %q), want (%q, %q)", tc.msg, kind, id, tc.wantKind, tc.wantID)
		}
	}
}

func TestExtractTraceIDFromMessage_ignoresSpanLabel(t *testing.T) {
	const spanID = "019ec038-5181-7119-97c1-3d48dcc0a3ed"
	if got := extractTraceIDFromMessage("分析 Span ID = " + spanID); got != "" {
		t.Fatalf("extractTraceIDFromMessage should ignore span-labeled id, got %q", got)
	}
}

func TestExtractSpanIDFromMessage(t *testing.T) {
	const spanID = "019ec038-5181-7119-97c1-3d48dcc0a3ed"
	if got := extractSpanIDFromMessage("分析 Span ID = " + spanID); got != spanID {
		t.Fatalf("extractSpanIDFromMessage = %q, want %q", got, spanID)
	}
}

func TestShouldUseSpanAnalysisAnswer(t *testing.T) {
	const spanID = "019ec038-5181-7119-97c1-3d48dcc0a3ed"
	msg := "分析 Span ID = " + spanID
	if !shouldUseSpanAnalysisAnswer(msg, "chat") {
		t.Fatal("expected span analysis fast path")
	}
	if shouldUseTraceOverviewAnswer(msg, "chat") {
		t.Fatal("span message must not trigger trace overview path")
	}
}
