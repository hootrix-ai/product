package runtime

import (
	"testing"

	"hootrix-main-backend/service/sage/knowledgeclient"
)

func TestBuildSkillFollowUps_copyAndRead(t *testing.T) {
	hits := []skillHitPublic{{
		Title:   "Weather Skill",
		Owner:   "openclaw",
		Slug:    "weather",
		Install: "openclaw skills install clawhub:@openclaw/weather",
	}}
	ups := buildSkillFollowUps(ChatContext{Locale: "zh-CN"}, hits)
	if len(ups) < 2 {
		t.Fatalf("ups: %+v", ups)
	}
	if ups[0].Kind != "copy" || ups[0].CopyContent == "" {
		t.Fatalf("expected copy chip, got %+v", ups[0])
	}
	if ups[1].Kind != "send" || ups[1].Intent != "skill_discovery" {
		t.Fatalf("expected send chip, got %+v", ups[1])
	}
}

func TestClassifyIntent_skillDiscovery(t *testing.T) {
	cases := []string{
		"有哪些邮件相关的 skill？",
		"recommend skills for weather",
		"clawhub skill catalog",
	}
	for _, msg := range cases {
		if got := classifyIntent(msg, ""); got != "skill_discovery" {
			t.Fatalf("classifyIntent(%q) = %q, want skill_discovery", msg, got)
		}
	}
}

func TestClassifyIntent_skillCreationNotDiscovery(t *testing.T) {
	msg := "如果 Skill 市场没有匹配的功能，是否可以自己创建自定义 Skill？如何创建？"
	if got := classifyIntent(msg, ""); got != "create_skill" {
		t.Fatalf("classifyIntent(%q) = %q, want create_skill", msg, got)
	}
}

func TestSkillRowFromKnowledge_fillsInstall(t *testing.T) {
	row := skillRowFromKnowledge(knowledgeclient.SkillSearchRow{
		Owner: "acme",
		Slug:  "demo",
		Title: "Demo",
	})
	if row.Install != "openclaw skills install clawhub:@acme/demo" {
		t.Fatalf("install=%q", row.Install)
	}
}
