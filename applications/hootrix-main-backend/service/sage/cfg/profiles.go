package cfg

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// LLMProfile is one OpenAI-compatible Sage model endpoint.
type LLMProfile struct {
	ID        string
	Label     string
	BaseURL   string
	APIKey    string
	Model     string
	MaxTokens int // 0 = use global LLMMaxTokens
	ContextTokens int // 0 = infer from model name
	Fallbacks []string
}

// PublicProfile is safe to expose via API (no secrets).
type PublicProfile struct {
	ID        string   `json:"id"`
	Label     string   `json:"label"`
	Model     string   `json:"model"`
	Fallbacks []string `json:"fallbacks,omitempty"`
}

func (p LLMProfile) Enabled() bool {
	return strings.TrimSpace(p.BaseURL) != "" && strings.TrimSpace(p.APIKey) != ""
}

func (p LLMProfile) Public() PublicProfile {
	label := strings.TrimSpace(p.Label)
	if label == "" {
		label = p.ID
	}
	return PublicProfile{ID: p.ID, Label: label, Model: p.Model, Fallbacks: nonEmptyStrings(p.Fallbacks)}
}

func nonEmptyStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (p LLMProfile) EffectiveMaxTokens(global int) int {
	if p.MaxTokens > 0 {
		return p.MaxTokens
	}
	return global
}

// normalizeLLMModel fixes provider-specific model id quirks (e.g. DeepSeek V4 is case-sensitive).
func normalizeLLMModel(model string) string {
	m := strings.TrimSpace(model)
	lower := strings.ToLower(m)
	if strings.HasPrefix(lower, "deepseek-v4-") || lower == "deepseek-v4" {
		return lower
	}
	return m
}

type profileJSON struct {
	ID        string   `json:"id"`
	Label     string   `json:"label"`
	BaseURL   string   `json:"base_url"`
	APIKey    string   `json:"api_key"`
	Model     string   `json:"model"`
	MaxTokens int      `json:"max_tokens,omitempty"`
	ContextTokens int  `json:"context_tokens,omitempty"`
	Fallbacks []string `json:"fallbacks,omitempty"`
}

func loadProfiles(maxTokensGlobal int) (map[string]LLMProfile, string) {
	profiles := map[string]LLMProfile{}

	if raw := strings.TrimSpace(os.Getenv("SAGE_LLM_PROFILES")); raw != "" {
		if strings.HasPrefix(raw, "[") {
			var items []profileJSON
			if err := json.Unmarshal([]byte(raw), &items); err == nil {
				for _, it := range items {
					if p, ok := normalizeProfile(it, maxTokensGlobal); ok {
						profiles[p.ID] = p
					}
				}
			}
		} else {
			for _, id := range strings.Split(raw, ",") {
				id = strings.TrimSpace(id)
				if id == "" {
					continue
				}
				if p, ok := loadProfileFromEnv(id, maxTokensGlobal); ok {
					profiles[p.ID] = p
				}
			}
		}
	}

	legacy := legacyProfile(maxTokensGlobal)
	if legacy.Enabled() {
		if _, exists := profiles["default"]; !exists {
			profiles["default"] = legacy
		}
	}

	defaultID := strings.TrimSpace(envFirst("SAGE_LLM_DEFAULT", "ANALYSIS_LLM_DEFAULT"))
	if defaultID == "" {
		if _, ok := profiles["default"]; ok {
			defaultID = "default"
		} else if len(profiles) == 1 {
			for id := range profiles {
				defaultID = id
				break
			}
		}
	}
	return profiles, defaultID
}

func loadProfileFromEnv(id string, maxTokensGlobal int) (LLMProfile, bool) {
	prefix := profileEnvPrefix(id) + "_"
	legacyPrefix := "ANALYSIS_LLM_PROFILE_" + profileEnvKey(id) + "_"

	baseURL := envFirst(prefix+"BASE_URL", legacyPrefix+"BASE_URL")
	apiKey := envFirst(prefix+"API_KEY", legacyPrefix+"API_KEY")
	model := envFirst(prefix+"MODEL", legacyPrefix+"MODEL")
	label := envFirst(prefix+"LABEL", legacyPrefix+"LABEL")
	fallbacks := parseProfileIDs(envFirst(prefix+"FALLBACKS", legacyPrefix+"FALLBACKS"))

	maxTok := maxTokensGlobal
	if v := envFirst(prefix+"MAX_TOKENS", legacyPrefix+"MAX_TOKENS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxTok = n
		}
	}
	ctxTok := 0
	if v := envFirst(prefix+"CONTEXT_TOKENS", legacyPrefix+"CONTEXT_TOKENS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			ctxTok = n
		}
	}

	p := LLMProfile{
		ID: id, Label: label, BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		APIKey: strings.TrimSpace(apiKey), Model: normalizeLLMModel(model), MaxTokens: maxTok,
		ContextTokens: ctxTok,
		Fallbacks: fallbacks,
	}
	if p.Model == "" {
		p.Model = normalizeLLMModel(fallback(envFirst("SAGE_LLM_MODEL", "ANALYSIS_LLM_MODEL"), "gpt-4o-mini"))
	}
	if p.APIKey == "" {
		p.APIKey = strings.TrimSpace(os.Getenv("SAGE_LLM_" + profileEnvKey(id) + "_API_KEY"))
	}
	return p, p.Enabled() && p.Model != ""
}

func normalizeProfile(it profileJSON, maxTokensGlobal int) (LLMProfile, bool) {
	id := strings.TrimSpace(it.ID)
	if id == "" {
		return LLMProfile{}, false
	}
	apiKey := strings.TrimSpace(it.APIKey)
	if apiKey == "" {
		apiKey = strings.TrimSpace(os.Getenv("SAGE_LLM_" + profileEnvKey(id) + "_API_KEY"))
	}
	maxTok := maxTokensGlobal
	if it.MaxTokens > 0 {
		maxTok = it.MaxTokens
	}
	p := LLMProfile{
		ID: id, Label: strings.TrimSpace(it.Label),
		BaseURL: strings.TrimRight(strings.TrimSpace(it.BaseURL), "/"),
		APIKey:  apiKey, Model: normalizeLLMModel(strings.TrimSpace(it.Model)), MaxTokens: maxTok,
		ContextTokens: it.ContextTokens,
		Fallbacks: parseProfileIDsFromSlice(it.Fallbacks),
	}
	if p.Model == "" {
		p.Model = normalizeLLMModel(fallback(envFirst("SAGE_LLM_MODEL", "ANALYSIS_LLM_MODEL"), "gpt-4o-mini"))
	}
	return p, p.Enabled() && p.Model != ""
}

func legacyProfile(maxTokensGlobal int) LLMProfile {
	baseURL := strings.TrimRight(strings.TrimSpace(envFirst("SAGE_LLM_BASE_URL", "ANALYSIS_LLM_BASE_URL")), "/")
	apiKey := strings.TrimSpace(envFirst("SAGE_LLM_API_KEY", "ANALYSIS_LLM_API_KEY"))
	model := fallback(envFirst("SAGE_LLM_MODEL", "ANALYSIS_LLM_MODEL"), "gpt-4o-mini")
	if baseURL == "" || apiKey == "" {
		return LLMProfile{}
	}
	return LLMProfile{
		ID: "default", Label: "Default", BaseURL: baseURL, APIKey: apiKey,
		Model: normalizeLLMModel(model), MaxTokens: maxTokensGlobal,
	}
}

func profileEnvKey(id string) string {
	return strings.NewReplacer("-", "_", ".", "_", " ", "_").Replace(id)
}

func profileEnvPrefix(id string) string {
	return "SAGE_LLM_PROFILE_" + profileEnvKey(id)
}

func sanitizeEnvKey(id string) string {
	return strings.ToUpper(profileEnvKey(id))
}

func (c Config) ResolveProfile(profileID string) (LLMProfile, error) {
	id := strings.TrimSpace(profileID)
	if id != "" {
		if p, ok := c.LLMProfiles[id]; ok {
			return p, nil
		}
		return LLMProfile{}, fmt.Errorf("unknown sage llm profile %q", id)
	}
	return c.DefaultProfile()
}

func (c Config) DefaultProfile() (LLMProfile, error) {
	if c.LLMDefaultID != "" {
		if p, ok := c.LLMProfiles[c.LLMDefaultID]; ok {
			return p, nil
		}
	}
	if p, ok := c.LLMProfiles["default"]; ok {
		return p, nil
	}
	for _, p := range c.LLMProfiles {
		return p, nil
	}
	if c.LLMEnabled() {
		return LLMProfile{
			ID: "default", Label: "Default", BaseURL: c.LLMBaseURL, APIKey: c.LLMAPIKey,
			Model: c.LLMModel, MaxTokens: c.LLMMaxTokens,
		}, nil
	}
	return LLMProfile{}, fmt.Errorf("sage llm not configured")
}

func (c Config) ProfileForJob(stored string) (LLMProfile, error) {
	stored = strings.TrimSpace(stored)
	if stored == "" {
		return c.DefaultProfile()
	}
	if p, ok := c.LLMProfiles[stored]; ok {
		return p, nil
	}
	// Legacy jobs stored the raw model name on the default endpoint.
	def, err := c.DefaultProfile()
	if err != nil {
		return LLMProfile{}, err
	}
	def.Model = stored
	return def, nil
}

func (c Config) ProfileChain(profileID string) ([]LLMProfile, error) {
	primary, err := c.ResolveProfile(profileID)
	if err != nil {
		return nil, err
	}
	return c.buildProfileChain(primary, primary.Fallbacks), nil
}

func (c Config) ProfileChainForJob(stored string) ([]LLMProfile, error) {
	stored = strings.TrimSpace(stored)
	if stored == "" {
		return c.ProfileChain("")
	}
	if p, ok := c.LLMProfiles[stored]; ok {
		return c.buildProfileChain(p, p.Fallbacks), nil
	}
	primary, err := c.ProfileForJob(stored)
	if err != nil {
		return nil, err
	}
	fallbacks := c.LLMFallbacks
	if def, ok := c.LLMProfiles[primary.ID]; ok && len(def.Fallbacks) > 0 {
		fallbacks = def.Fallbacks
	}
	return c.buildProfileChain(primary, fallbacks), nil
}

func (c Config) buildProfileChain(primary LLMProfile, profileFallbacks []string) []LLMProfile {
	ids := make([]string, 0, 1+len(profileFallbacks)+len(c.LLMFallbacks))
	ids = append(ids, primary.ID)
	ids = append(ids, profileFallbacks...)
	ids = append(ids, c.LLMFallbacks...)

	seen := map[string]struct{}{primary.ID: {}}
	chain := []LLMProfile{primary}
	for _, id := range ids[1:] {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		p, ok := c.LLMProfiles[id]
		if !ok || !p.Enabled() {
			continue
		}
		seen[id] = struct{}{}
		chain = append(chain, p)
	}
	return chain
}

func parseProfileIDs(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return parseProfileIDsFromSlice(strings.Split(raw, ","))
}

func parseProfileIDsFromSlice(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (c Config) AnalysisModelRef(modelProfileID string) string {
	return analysisModelRef(c, modelProfileID)
}

func analysisModelRef(cfg Config, modelProfileID string) string {
	id := strings.TrimSpace(modelProfileID)
	if id != "" {
		return id
	}
	def, err := cfg.DefaultProfile()
	if err != nil {
		return cfg.LLMModel
	}
	if len(cfg.LLMProfiles) > 0 {
		return def.ID
	}
	return def.Model
}

func (c Config) PublicProfiles() []PublicProfile {
	out := make([]PublicProfile, 0, len(c.LLMProfiles))
	seen := map[string]struct{}{}
	if c.LLMDefaultID != "" {
		if p, ok := c.LLMProfiles[c.LLMDefaultID]; ok {
			out = append(out, p.Public())
			seen[p.ID] = struct{}{}
		}
	}
	ids := make([]string, 0, len(c.LLMProfiles))
	for id := range c.LLMProfiles {
		if _, ok := seen[id]; !ok {
			ids = append(ids, id)
		}
	}
	for i := 0; i < len(ids)-1; i++ {
		for j := i + 1; j < len(ids); j++ {
			if ids[i] > ids[j] {
				ids[i], ids[j] = ids[j], ids[i]
			}
		}
	}
	for _, id := range ids {
		out = append(out, c.LLMProfiles[id].Public())
	}
	return out
}
