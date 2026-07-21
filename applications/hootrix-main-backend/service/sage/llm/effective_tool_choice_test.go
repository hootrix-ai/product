package llm

import "testing"

func TestEffectiveToolChoice_deepSeekV4DowngradesRequired(t *testing.T) {
	if got := EffectiveToolChoice("deepseek-v4-pro", "required"); got != "auto" {
		t.Fatalf("got %q, want auto", got)
	}
	if got := EffectiveToolChoice("deepseek-v4-flash", "any"); got != "auto" {
		t.Fatalf("got %q, want auto", got)
	}
}

func TestEffectiveToolChoice_otherModelsPreserveRequired(t *testing.T) {
	if got := EffectiveToolChoice("gpt-4o", "required"); got != "required" {
		t.Fatalf("got %q, want required", got)
	}
	if got := EffectiveToolChoice("deepseek-chat", "required"); got != "required" {
		t.Fatalf("got %q, want required", got)
	}
}

func TestEffectiveToolChoice_autoUnchanged(t *testing.T) {
	if got := EffectiveToolChoice("deepseek-v4-pro", "auto"); got != "auto" {
		t.Fatalf("got %q, want auto", got)
	}
}
