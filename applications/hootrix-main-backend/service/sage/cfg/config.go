package cfg

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config Sage agent configuration (env: SAGE_*; legacy ANALYSIS_* still accepted).
type Config struct {
	LLMBaseURL   string
	LLMAPIKey    string
	LLMModel     string
	LLMMaxTokens int

	LLMDefaultID string
	LLMProfiles  map[string]LLMProfile
	LLMFallbacks []string

	CollectorBaseURL     string
	CollectorInternalTok string
	CollectorInsecureTLS bool

	WorkerEnabled bool

	// AgenticToolsThresholdTokens: scoped traces below this size use inline (no tool loop).
	AgenticToolsThresholdTokens int

	ClawHubRegistry      string
	ClawHubToken         string
	ClawHubSearchLimit   int
	ClawHubCacheTTL      time.Duration
	CatalogMinConfidence float64

	KnowledgeEnabled      bool
	KnowledgeBaseURL      string
	KnowledgeInternalToken string
	KnowledgeTopK         int
	KnowledgeAutoRetrieve bool
}

func LoadConfig() Config {
	maxTok := 4096
	if v := envFirst("SAGE_LLM_MAX_TOKENS", "ANALYSIS_LLM_MAX_TOKENS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxTok = n
		}
	}
	profiles, defaultID := loadProfiles(maxTok)
	globalFallbacks := parseProfileIDs(envFirst("SAGE_LLM_FALLBACKS", "ANALYSIS_LLM_FALLBACKS"))
	cfg := Config{
		LLMBaseURL:           strings.TrimRight(strings.TrimSpace(envFirst("SAGE_LLM_BASE_URL", "ANALYSIS_LLM_BASE_URL")), "/"),
		LLMAPIKey:            strings.TrimSpace(envFirst("SAGE_LLM_API_KEY", "ANALYSIS_LLM_API_KEY")),
		LLMModel:             fallback(envFirst("SAGE_LLM_MODEL", "ANALYSIS_LLM_MODEL"), "gpt-4o-mini"),
		LLMMaxTokens:         maxTok,
		LLMDefaultID:         defaultID,
		LLMProfiles:          profiles,
		LLMFallbacks:         globalFallbacks,
		CollectorBaseURL:     strings.TrimRight(strings.TrimSpace(envFirst("SAGE_COLLECTOR_BASE_URL", "ANALYSIS_COLLECTOR_BASE_URL")), "/"),
		CollectorInternalTok: strings.TrimSpace(envFirst("SAGE_COLLECTOR_INTERNAL_TOKEN", "ANALYSIS_COLLECTOR_INTERNAL_TOKEN")),
		CollectorInsecureTLS: envBool("SAGE_COLLECTOR_INSECURE_TLS", "ANALYSIS_COLLECTOR_INSECURE_TLS"),
		WorkerEnabled:        envBool("SAGE_WORKER_ENABLED", "ANALYSIS_WORKER_ENABLED"),
		AgenticToolsThresholdTokens: loadAgenticToolsThreshold(),
		ClawHubRegistry:             fallback(envFirst("SAGE_CLAWHUB_REGISTRY"), "https://clawhub.ai"),
		ClawHubToken:                envFirst("SAGE_CLAWHUB_TOKEN"),
		ClawHubSearchLimit:          loadIntDefault("SAGE_CLAWHUB_SEARCH_LIMIT", 5),
		ClawHubCacheTTL:             loadDurationHours("SAGE_CLAWHUB_CACHE_TTL_HOURS", 24),
		CatalogMinConfidence:        loadFloatDefault("SAGE_CATALOG_MIN_CONFIDENCE", 0.5),
		KnowledgeEnabled:            !envBoolFalse("SAGE_KNOWLEDGE_ENABLED"),
		KnowledgeBaseURL:            strings.TrimRight(strings.TrimSpace(envFirst("SAGE_KNOWLEDGE_BASE_URL", "KNOWLEDGE_BASE_URL")), "/"),
		KnowledgeInternalToken:      strings.TrimSpace(envFirst("SAGE_KNOWLEDGE_INTERNAL_TOKEN", "KNOWLEDGE_INTERNAL_TOKEN")),
		KnowledgeTopK:               loadIntDefault("SAGE_KNOWLEDGE_TOP_K", 5),
		KnowledgeAutoRetrieve:       !envBoolFalse("SAGE_KNOWLEDGE_AUTO_RETRIEVE"),
	}
	if def, err := cfg.DefaultProfile(); err == nil {
		cfg.LLMBaseURL = def.BaseURL
		cfg.LLMAPIKey = def.APIKey
		cfg.LLMModel = def.Model
	}
	return cfg
}

func (c Config) LLMEnabled() bool {
	if len(c.LLMProfiles) > 0 {
		for _, p := range c.LLMProfiles {
			if p.Enabled() {
				return true
			}
		}
	}
	return c.LLMAPIKey != "" && c.LLMBaseURL != ""
}

func (c Config) CollectorEnabled() bool {
	return c.CollectorBaseURL != "" && c.CollectorInternalTok != ""
}

func (c Config) KnowledgeServiceEnabled() bool {
	return c.KnowledgeEnabled && strings.TrimSpace(c.KnowledgeBaseURL) != ""
}

func envFirst(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

func envBool(keys ...string) bool {
	for _, k := range keys {
		v := strings.TrimSpace(os.Getenv(k))
		if v == "1" || strings.EqualFold(v, "true") {
			return true
		}
	}
	return false
}

func envBoolFalse(key string) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "0" || strings.EqualFold(v, "false") {
		return true
	}
	return false
}

func fallback(v, def string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	return v
}

func loadIntDefault(key string, def int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}

func loadFloatDefault(key string, def float64) float64 {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil && n > 0 {
			return n
		}
	}
	return def
}

func loadDurationHours(key string, defHours int) time.Duration {
	h := loadIntDefault(key, defHours)
	return time.Duration(h) * time.Hour
}
