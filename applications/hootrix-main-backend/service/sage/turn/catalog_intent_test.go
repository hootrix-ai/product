package turn

import "testing"

func TestClassifyCatalogIntentRules_createSkill(t *testing.T) {
	cases := []struct {
		msg  string
		want CatalogIntent
	}{
		{"我想自己写一个 skill", CatalogCreateSkill},
		{"如果 Skill 市场没有匹配的功能，是否可以自己创建自定义 Skill？如何创建？", CatalogCreateSkill},
		{"how to write a custom skill with SKILL.md", CatalogCreateSkill},
	}
	for _, tc := range cases {
		got, hit := ClassifyCatalogIntentRules(tc.msg)
		if !hit || got != tc.want {
			t.Fatalf("ClassifyCatalogIntentRules(%q) = (%q, %v), want (%q, true)", tc.msg, got, hit, tc.want)
		}
	}
}

func TestClassifyCatalogIntentRules_discoverSkill(t *testing.T) {
	cases := []string{
		"有没有邮件相关 skill",
		"有哪些 skill 可以发邮件？",
		"recommend skills for weather",
	}
	for _, msg := range cases {
		got, hit := ClassifyCatalogIntentRules(msg)
		if !hit || got != CatalogDiscoverSkill {
			t.Fatalf("ClassifyCatalogIntentRules(%q) = (%q, %v), want discover_skill", msg, got, hit)
		}
	}
}

func TestClassifyCatalogIntentRules_discoverPlugin(t *testing.T) {
	got, hit := ClassifyCatalogIntentRules("推荐几个 plugin")
	if !hit || got != CatalogDiscoverPlugin {
		t.Fatalf("got (%q, %v)", got, hit)
	}
}

func TestClassifyCatalogIntentRules_missAmbiguous(t *testing.T) {
	_, hit := ClassifyCatalogIntentRules("skill 相关的问题")
	if hit {
		t.Fatal("ambiguous skill mention should miss fast path for LLM")
	}
}

func TestMapCatalogIntentToRuntime(t *testing.T) {
	if got := MapCatalogIntentToRuntime(CatalogCreateSkill); got != "create_skill" {
		t.Fatalf("got %q", got)
	}
	if got := MapCatalogIntentToRuntime(CatalogDiscoverSkill); got != "skill_discovery" {
		t.Fatalf("got %q", got)
	}
}

func TestParseCatalogIntentLLM(t *testing.T) {
	cases := map[string]CatalogIntent{
		"create_skill":    CatalogCreateSkill,
		"discover_skill":  CatalogDiscoverSkill,
		"discover_plugin": CatalogDiscoverPlugin,
		"other":           CatalogOther,
	}
	for raw, want := range cases {
		got, ok := ParseCatalogIntentLLM(raw)
		if !ok || got != want {
			t.Fatalf("ParseCatalogIntentLLM(%q) = (%q, %v)", raw, got, ok)
		}
	}
}

func TestMightNeedCatalogIntentLLM(t *testing.T) {
	if !MightNeedCatalogIntentLLM("帮我看看 skill") {
		t.Fatal("expected true")
	}
	if MightNeedCatalogIntentLLM("为什么 token 暴涨") {
		t.Fatal("expected false")
	}
}

func TestClassifyIntent_catalogFastPath(t *testing.T) {
	if got := ClassifyIntent("有没有邮件相关 skill", ""); got != "skill_discovery" {
		t.Fatalf("got %q", got)
	}
	if got := ClassifyIntent("我想自己写一个 skill", ""); got != "create_skill" {
		t.Fatalf("got %q", got)
	}
}
