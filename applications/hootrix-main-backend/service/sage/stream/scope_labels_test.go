package stream

import "testing"

func TestStepLabelForScope_thread(t *testing.T) {
	got := StepLabelForScope("zh-CN", "fetch_scope_card", "thread_detail")
	if got != "加载当前范围会话摘要" {
		t.Fatalf("got %q", got)
	}
}

func TestStepLabelForScope_trace(t *testing.T) {
	got := StepLabelForScope("en", "fetch_scope_card", "trace_detail")
	if got != "Load scoped trace summary" {
		t.Fatalf("got %q", got)
	}
}

func TestReasoningTitleForScope_thread(t *testing.T) {
	got := ReasoningTitleForScope("zh-CN", "trace_card", "thread_detail")
	if got != "会话摘要卡" {
		t.Fatalf("got %q", got)
	}
}

func TestScopeEvidenceCheckedLabel(t *testing.T) {
	if got := ScopeEvidenceCheckedLabel("zh-CN", "thread_detail"); got != "会话" {
		t.Fatalf("thread zh = %q", got)
	}
	if got := ScopeEvidenceCheckedLabel("zh-CN", "trace_detail"); got != "消息" {
		t.Fatalf("trace zh = %q", got)
	}
}
