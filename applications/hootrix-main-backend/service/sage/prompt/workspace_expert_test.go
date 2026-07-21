package prompt

import (
	"strings"
	"testing"
)

func TestSystemPrompt_workspaceExpertOpenClaw(t *testing.T) {
	out := runtimePromptZH(Context{
		Locale:        "zh-CN",
		WorkspaceName: "OpenClaw",
		ScopeKind:     "general",
	})
	for _, p := range []string{"OpenClaw", "ClawHub", "工作区"} {
		if !strings.Contains(out, p) {
			t.Fatalf("missing %q in OpenClaw runtime prompt", p)
		}
	}
	if strings.Contains(systemPromptZH(Context{Locale: "zh-CN", WorkspaceName: "OpenClaw"}), "ClawHub") {
		t.Fatal("workspace domain details should not appear in stable system prompt")
	}
}

func TestSystemPrompt_workspaceExpertHermes(t *testing.T) {
	out := runtimePromptEN(Context{
		Locale:        "en",
		WorkspaceName: "Hermes-Agent",
		ScopeKind:     "general",
	})
	for _, p := range []string{"Hermes-Agent", "OpenClaw-specific"} {
		if !strings.Contains(out, p) {
			t.Fatalf("missing %q in Hermes runtime prompt", p)
		}
	}
}

func TestSystemPrompt_stableCore(t *testing.T) {
	out := systemPromptZH(Context{Locale: "zh-CN", WorkspaceName: "OpenClaw"})
	for _, p := range []string{"Agent Copilot", "角色", "用户受众", "沟通风格", "工作原则", "决策原则", "结束原则"} {
		if !strings.Contains(out, p) {
			t.Fatalf("missing %q in system core", p)
		}
	}
	idxPersona := strings.Index(out, "角色")
	idxMission := strings.Index(out, "使命")
	if idxPersona < 0 || idxMission < 0 || idxPersona >= idxMission {
		t.Fatalf("persona should precede mission: persona=%d mission=%d", idxPersona, idxMission)
	}
}
