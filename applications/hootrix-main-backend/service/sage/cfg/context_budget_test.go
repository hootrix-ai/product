package cfg

import "testing"

func TestInferContextWindow(t *testing.T) {
	if got := InferContextWindow("gpt-4o-mini-2024"); got != 128_000 {
		t.Fatalf("gpt-4o-mini: got %d", got)
	}
	if got := InferContextWindow("deepseek-chat"); got != 64_000 {
		t.Fatalf("deepseek: got %d", got)
	}
	if got := InferContextWindow("unknown-model-xyz"); got != defaultContextWindow {
		t.Fatalf("unknown: got %d", got)
	}
}

func TestEffectiveContextTokens_override(t *testing.T) {
	p := LLMProfile{Model: "gpt-4o", ContextTokens: 32_000}
	if got := p.EffectiveContextTokens(); got != 32_000 {
		t.Fatalf("override: got %d", got)
	}
}

func TestLoadAgenticToolsThreshold(t *testing.T) {
	if got := loadAgenticToolsThreshold(); got != 50_000 {
		t.Fatalf("default threshold: got %d", got)
	}
}
