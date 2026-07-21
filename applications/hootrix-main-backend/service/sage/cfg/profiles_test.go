package cfg

import (
	"os"
	"testing"
)

func TestNormalizeLLMModel_deepSeekV4Lowercase(t *testing.T) {
	if got := normalizeLLMModel("deepseek-v4-Pro"); got != "deepseek-v4-pro" {
		t.Fatalf("got %q, want deepseek-v4-pro", got)
	}
}

func TestLoadProfilesFromEnvList(t *testing.T) {
	t.Setenv("SAGE_LLM_PROFILES", "openai,deepseek")
	t.Setenv("SAGE_LLM_PROFILE_openai_BASE_URL", "https://api.openai.com/v1")
	t.Setenv("SAGE_LLM_PROFILE_openai_API_KEY", "sk-openai")
	t.Setenv("SAGE_LLM_PROFILE_openai_MODEL", "gpt-4o-mini")
	t.Setenv("SAGE_LLM_PROFILE_openai_LABEL", "GPT-4o Mini")
	t.Setenv("SAGE_LLM_PROFILE_deepseek_BASE_URL", "https://api.deepseek.com/v1")
	t.Setenv("SAGE_LLM_PROFILE_deepseek_API_KEY", "sk-deepseek")
	t.Setenv("SAGE_LLM_PROFILE_deepseek_MODEL", "deepseek-chat")
	t.Setenv("SAGE_LLM_DEFAULT", "deepseek")
	t.Setenv("SAGE_LLM_BASE_URL", "")
	t.Setenv("SAGE_LLM_API_KEY", "")

	cfg := LoadConfig()
	if len(cfg.LLMProfiles) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(cfg.LLMProfiles))
	}
	p, err := cfg.ResolveProfile("deepseek")
	if err != nil {
		t.Fatal(err)
	}
	if p.Model != "deepseek-chat" || p.BaseURL != "https://api.deepseek.com/v1" {
		t.Fatalf("unexpected deepseek profile: %+v", p)
	}
	def, err := cfg.DefaultProfile()
	if err != nil || def.ID != "deepseek" {
		t.Fatalf("expected default deepseek, got %+v err=%v", def, err)
	}
}

func TestLegacySingleProfile(t *testing.T) {
	t.Setenv("SAGE_LLM_PROFILES", "")
	t.Setenv("SAGE_LLM_DEFAULT", "")
	t.Setenv("SAGE_LLM_BASE_URL", "https://api.openai.com/v1")
	t.Setenv("SAGE_LLM_API_KEY", "sk-test")
	t.Setenv("SAGE_LLM_MODEL", "gpt-4o-mini")

	cfg := LoadConfig()
	if !cfg.LLMEnabled() {
		t.Fatal("expected llm enabled")
	}
	p, err := cfg.DefaultProfile()
	if err != nil {
		t.Fatal(err)
	}
	if p.Model != "gpt-4o-mini" {
		t.Fatalf("got model %q", p.Model)
	}
}

func TestProfileForJobLegacyModelName(t *testing.T) {
	t.Setenv("SAGE_LLM_PROFILES", "")
	t.Setenv("SAGE_LLM_BASE_URL", "https://api.openai.com/v1")
	t.Setenv("SAGE_LLM_API_KEY", "sk-test")
	t.Setenv("SAGE_LLM_MODEL", "gpt-4o-mini")

	cfg := LoadConfig()
	p, err := cfg.ProfileForJob("gpt-4o")
	if err != nil {
		t.Fatal(err)
	}
	if p.Model != "gpt-4o" {
		t.Fatalf("expected model override, got %q", p.Model)
	}
}

func TestLoadProfilesJSON(t *testing.T) {
	t.Setenv("SAGE_LLM_PROFILES", `[{"id":"deepseek","label":"DeepSeek","base_url":"https://api.deepseek.com/v1","api_key":"sk-ds","model":"deepseek-chat"}]`)
	t.Setenv("SAGE_LLM_BASE_URL", "")
	t.Setenv("SAGE_LLM_API_KEY", "")

	cfg := LoadConfig()
	if len(cfg.LLMProfiles) != 1 {
		t.Fatalf("expected 1 profile, got %d", len(cfg.LLMProfiles))
	}
	pub := cfg.PublicProfiles()
	if len(pub) != 1 || pub[0].ID != "deepseek" {
		t.Fatalf("unexpected public profiles: %+v", pub)
	}
}

func TestProfileChainWithFallbacks(t *testing.T) {
	t.Setenv("SAGE_LLM_PROFILES", "deepseek,openai")
	t.Setenv("SAGE_LLM_PROFILE_deepseek_BASE_URL", "https://api.deepseek.com/v1")
	t.Setenv("SAGE_LLM_PROFILE_deepseek_API_KEY", "sk-deepseek")
	t.Setenv("SAGE_LLM_PROFILE_deepseek_MODEL", "deepseek-chat")
	t.Setenv("SAGE_LLM_PROFILE_deepseek_FALLBACKS", "openai")
	t.Setenv("SAGE_LLM_PROFILE_openai_BASE_URL", "https://api.openai.com/v1")
	t.Setenv("SAGE_LLM_PROFILE_openai_API_KEY", "sk-openai")
	t.Setenv("SAGE_LLM_PROFILE_openai_MODEL", "gpt-4o-mini")
	t.Setenv("SAGE_LLM_FALLBACKS", "openai")
	t.Setenv("SAGE_LLM_DEFAULT", "deepseek")
	t.Setenv("SAGE_LLM_BASE_URL", "")
	t.Setenv("SAGE_LLM_API_KEY", "")

	cfg := LoadConfig()
	chain, err := cfg.ProfileChain("deepseek")
	if err != nil {
		t.Fatal(err)
	}
	if len(chain) != 2 {
		t.Fatalf("expected chain [deepseek, openai], got %d: %+v", len(chain), chain)
	}
	if chain[0].ID != "deepseek" || chain[1].ID != "openai" {
		t.Fatalf("unexpected chain order: %s -> %s", chain[0].ID, chain[1].ID)
	}
}

func TestProfileChainGlobalFallbackOnly(t *testing.T) {
	t.Setenv("SAGE_LLM_PROFILES", "deepseek,openai")
	t.Setenv("SAGE_LLM_PROFILE_deepseek_BASE_URL", "https://api.deepseek.com/v1")
	t.Setenv("SAGE_LLM_PROFILE_deepseek_API_KEY", "sk-deepseek")
	t.Setenv("SAGE_LLM_PROFILE_deepseek_MODEL", "deepseek-chat")
	t.Setenv("SAGE_LLM_PROFILE_openai_BASE_URL", "https://api.openai.com/v1")
	t.Setenv("SAGE_LLM_PROFILE_openai_API_KEY", "sk-openai")
	t.Setenv("SAGE_LLM_PROFILE_openai_MODEL", "gpt-4o-mini")
	t.Setenv("SAGE_LLM_FALLBACKS", "openai")
	t.Setenv("SAGE_LLM_BASE_URL", "")
	t.Setenv("SAGE_LLM_API_KEY", "")

	cfg := LoadConfig()
	chain, err := cfg.ProfileChain("deepseek")
	if err != nil {
		t.Fatal(err)
	}
	if len(chain) != 2 || chain[1].ID != "openai" {
		t.Fatalf("expected openai fallback, got %+v", chain)
	}
}

func TestMain(m *testing.M) {
	// Clear sage env between tests — each test sets its own.
	for _, k := range []string{
		"SAGE_LLM_PROFILES", "SAGE_LLM_DEFAULT", "SAGE_LLM_FALLBACKS", "SAGE_LLM_BASE_URL", "SAGE_LLM_API_KEY", "SAGE_LLM_MODEL",
		"SAGE_LLM_PROFILE_openai_BASE_URL", "SAGE_LLM_PROFILE_openai_API_KEY", "SAGE_LLM_PROFILE_openai_MODEL",
		"SAGE_LLM_PROFILE_openai_LABEL", "SAGE_LLM_PROFILE_deepseek_BASE_URL", "SAGE_LLM_PROFILE_deepseek_API_KEY",
		"SAGE_LLM_PROFILE_deepseek_MODEL", "SAGE_LLM_PROFILE_deepseek_FALLBACKS",
	} {
		_ = os.Unsetenv(k)
	}
	os.Exit(m.Run())
}
