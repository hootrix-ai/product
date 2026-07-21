package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/prompt"
)

func TestBuildContextPrefix_traceScope(t *testing.T) {
	prefix := buildContextPrefix(ChatContext{
		TraceID: "tr-abc",
		LocalContext: map[string]any{
			"page": "trace_detail",
		},
	})
	if !strings.Contains(prefix, "tr-abc") {
		t.Fatalf("missing trace_id: %s", prefix)
	}
	if !strings.Contains(prefix, "Primary evidence") && !strings.Contains(prefix, "主要证据范围") {
		t.Fatalf("missing evidence boundary: %s", prefix)
	}
	if !strings.Contains(prefix, "Page data:") && !strings.Contains(prefix, "页面数据:") {
		t.Fatalf("missing page data: %s", prefix)
	}
}

func TestBuildScopeFacts_usesWorkspaceNameNotID(t *testing.T) {
	facts := buildScopeFacts(ChatContext{
		WorkspaceID: 6,
		Locale:      "zh-CN",
		LocalContext: map[string]any{
			"workspace_name": "OpenClaw",
		},
	})
	if strings.Contains(facts, "workspace_id") {
		t.Fatalf("scope facts must not include workspace_id: %s", facts)
	}
	if !strings.Contains(facts, "OpenClaw") {
		t.Fatalf("expected workspace name in scope facts: %s", facts)
	}
}

func TestPrependChatSystem_dropsDuplicateSystem(t *testing.T) {
	out := prependChatSystem(ChatContext{Locale: "en"}, prompt.Context{Locale: "en", ScopeKind: "general"}, []map[string]string{
		{"role": "system", "content": "old"},
		{"role": "user", "content": "hi"},
	})
	if len(out) != 2 {
		t.Fatalf("len=%d", len(out))
	}
	if out[0]["role"] != "system" || !strings.Contains(out[0]["content"], "Sage") {
		t.Fatalf("system: %v", out[0])
	}
	if out[1]["content"] != "hi" {
		t.Fatalf("user: %v", out[1])
	}
}
