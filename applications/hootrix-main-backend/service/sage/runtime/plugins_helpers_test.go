package runtime

import "testing"

func TestBuildPluginFollowUps_copyAndRead(t *testing.T) {
	hits := []pluginHitPublic{{
		Title:   "WhatsApp Plugin",
		Owner:   "openclaw",
		Slug:    "whatsapp",
		Name:    "@openclaw/whatsapp",
		Install: "openclaw plugins install @openclaw/whatsapp",
	}}
	ups := buildPluginFollowUps(ChatContext{Locale: "en"}, hits)
	if len(ups) < 2 {
		t.Fatalf("ups: %+v", ups)
	}
	if ups[0].Kind != "copy" || ups[0].CopyContent == "" {
		t.Fatalf("expected copy chip, got %+v", ups[0])
	}
	if ups[1].Kind != "send" || ups[1].Intent != "plugin_discovery" {
		t.Fatalf("expected send chip, got %+v", ups[1])
	}
}

func TestMergePluginHits_dedupes(t *testing.T) {
	a := []pluginHitPublic{{Name: "@openclaw/a", Slug: "a"}}
	b := []pluginHitPublic{{Name: "@openclaw/a", Slug: "a"}, {Name: "@openclaw/b", Slug: "b"}}
	merged := mergePluginHits(a, b, 10)
	if len(merged) != 2 {
		t.Fatalf("merged=%+v", merged)
	}
}
