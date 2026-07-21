package catalog

import (
	"context"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"hootrix-main-backend/service/sage/cfg"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

type Resolver struct {
	cfg      cfg.Config
	clawhub  *ClawHubClient
	cache    *Cache
	picker   *picker
	searchN  int
	minConf  float64
	breaker  *circuitBreaker
}

func NewResolver(c cfg.Config, rdb *redis.Client) *Resolver {
	var cache *Cache
	if rdb != nil {
		cache = NewCache(rdb, c.ClawHubCacheTTL)
	}
	return &Resolver{
		cfg:     c,
		clawhub: NewClawHubClient(c.ClawHubRegistry, c.ClawHubToken),
		cache:   cache,
		picker:  newPicker(c),
		searchN: c.ClawHubSearchLimit,
		minConf: c.CatalogMinConfidence,
		breaker: newCircuitBreaker(5, 5*time.Minute),
	}
}

// ResolveAll resolves skill and plugin recommendations for a trace.
func (r *Resolver) ResolveAll(ctx context.Context, bundle *collector.FeatureBundle, snap feature.Snapshot, profileID string) Hints {
	in := buildResolveInput(bundle, snap)
	hints := Hints{}
	if in.TraceText == "" {
		return hints
	}
	hints.Skill = r.ResolveSkill(ctx, in, profileID)
	if stringsEqualFold(in.Platform, "openclaw") && !hasHootrixTracePlugin(bundle) {
		hints.Plugin = r.ResolvePlugin(ctx, in, profileID)
	}
	return hints
}

// FallbackHints uses only embedded YAML catalogs (no network/LLM).
func FallbackHints(bundle *collector.FeatureBundle, snap feature.Snapshot) Hints {
	in := buildResolveInput(bundle, snap)
	hints := Hints{}
	if in.TraceText != "" {
		hints.Skill = skillFromFallback(in.TraceText, in.SkillHist)
		if stringsEqualFold(in.Platform, "openclaw") && !hasHootrixTracePlugin(bundle) {
			hints.Plugin = pluginFromFallback(in.TraceText, in.Installed)
		}
	}
	return hints
}

func (r *Resolver) ResolveSkill(ctx context.Context, in ResolveInput, profileID string) *ResolveResult {
	if in.TraceText == "" {
		return nil
	}
	query := BuildSearchQuery(in.TraceText)
	if query == "" {
		return skillFromFallback(in.TraceText, in.SkillHist)
	}
	if r.breaker != nil && r.breaker.Open() {
		return skillFromFallback(in.TraceText, in.SkillHist)
	}
	candidates, fromAPI := r.search(ctx, KindSkill, query, func(ctx context.Context) ([]Candidate, error) {
		return r.clawhub.SearchSkills(ctx, query, r.searchN)
	})
	candidates = filterSkillCandidates(candidates, in.SkillHist)
	if len(candidates) == 0 {
		if fromAPI {
			r.breaker.Fail()
		}
		return skillFromFallback(in.TraceText, in.SkillHist)
	}
	if fromAPI {
		r.breaker.Success()
	}
	picked, pick, _ := r.picker.pick(ctx, profileID, in.TraceText, KindSkill, candidates)
	source := SourceClawHub
	if r.picker != nil && r.cfg.LLMEnabled() {
		source = SourceClawHubLLM
	}
	res := candidateToSkillResult(*picked, source, pick.Confidence, pick.Rationale)
	if !res.OK(r.minConf) {
		return skillFromFallback(in.TraceText, in.SkillHist)
	}
	return res
}

func (r *Resolver) ResolvePlugin(ctx context.Context, in ResolveInput, profileID string) *ResolveResult {
	if in.TraceText == "" || !stringsEqualFold(in.Platform, "openclaw") {
		return nil
	}
	query := BuildSearchQuery(in.TraceText)
	if query == "" {
		return pluginFromFallback(in.TraceText, in.Installed)
	}
	if r.breaker != nil && r.breaker.Open() {
		return pluginFromFallback(in.TraceText, in.Installed)
	}
	candidates, fromAPI := r.search(ctx, KindPlugin, query, func(ctx context.Context) ([]Candidate, error) {
		return r.clawhub.SearchPackages(ctx, query, r.searchN)
	})
	candidates = filterPluginCandidates(candidates, in.Installed)
	if len(candidates) == 0 {
		if fromAPI {
			r.breaker.Fail()
		}
		return pluginFromFallback(in.TraceText, in.Installed)
	}
	if fromAPI {
		r.breaker.Success()
	}
	picked, pick, _ := r.picker.pick(ctx, profileID, in.TraceText, KindPlugin, candidates)
	source := SourceClawHub
	if r.picker != nil && r.cfg.LLMEnabled() {
		source = SourceClawHubLLM
	}
	res := candidateToPluginResult(*picked, source, pick.Confidence, pick.Rationale)
	if !res.OK(r.minConf) {
		return pluginFromFallback(in.TraceText, in.Installed)
	}
	return res
}

func (r *Resolver) search(ctx context.Context, kind Kind, query string, fn func(context.Context) ([]Candidate, error)) ([]Candidate, bool) {
	if r.cache != nil {
		if cached, ok := r.cache.Get(ctx, kind, query); ok && len(cached) > 0 {
			return cached, true
		}
	}
	items, err := fn(ctx)
	if err != nil {
		return nil, false
	}
	if r.cache != nil && len(items) > 0 {
		r.cache.Set(ctx, kind, query, items)
	}
	return items, true
}

func buildResolveInput(bundle *collector.FeatureBundle, snap feature.Snapshot) ResolveInput {
	in := ResolveInput{
		TraceText: feature.TraceUserText(bundle),
		SkillHist: copyIntMap(snap.SkillCallHist),
		Installed: map[string]bool{},
	}
	if bundle != nil {
		for _, tr := range bundle.Traces {
			meta := tr.MetadataJSON
			if containsFold(meta, "openclaw") {
				in.Platform = "openclaw"
			}
			if containsFold(meta, "hootrix") || containsFold(meta, "openclaw-hootrix-trace") {
				in.Installed[stringsToLower("@hootrix/openclaw-hootrix-trace")] = true
			}
		}
	}
	return in
}

func hasHootrixTracePlugin(bundle *collector.FeatureBundle) bool {
	if bundle == nil {
		return false
	}
	for _, tr := range bundle.Traces {
		if containsFold(tr.MetadataJSON, "openclaw-hootrix-trace") || containsFold(tr.MetadataJSON, "hootrix-trace") {
			return true
		}
	}
	return false
}

func copyIntMap(m map[string]int) map[string]int {
	if m == nil {
		return map[string]int{}
	}
	out := map[string]int{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

func stringsEqualFold(a, b string) bool {
	return len(a) > 0 && len(b) > 0 && equalFoldASCII(a, b)
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

func containsFold(s, sub string) bool {
	return len(s) > 0 && len(sub) > 0 && indexFold(s, sub) >= 0
}

func indexFold(s, sub string) int {
	ls, lsub := len(s), len(sub)
	if lsub == 0 || lsub > ls {
		return -1
	}
	for i := 0; i <= ls-lsub; i++ {
		match := true
		for j := 0; j < lsub; j++ {
			ca, cb := s[i+j], sub[j]
			if ca >= 'A' && ca <= 'Z' {
				ca += 'a' - 'A'
			}
			if cb >= 'A' && cb <= 'Z' {
				cb += 'a' - 'A'
			}
			if ca != cb {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func stringsToLower(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}

type circuitBreaker struct {
	mu        sync.Mutex
	failures  int
	threshold int
	openUntil time.Time
	cooldown  time.Duration
}

func newCircuitBreaker(threshold int, cooldown time.Duration) *circuitBreaker {
	return &circuitBreaker{threshold: threshold, cooldown: cooldown}
}

func (cb *circuitBreaker) Fail() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures++
	if cb.failures >= cb.threshold {
		cb.openUntil = time.Now().Add(cb.cooldown)
		cb.failures = 0
	}
}

func (cb *circuitBreaker) Success() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures = 0
	cb.openUntil = time.Time{}
}

func (cb *circuitBreaker) Open() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return !cb.openUntil.IsZero() && time.Now().Before(cb.openUntil)
}
