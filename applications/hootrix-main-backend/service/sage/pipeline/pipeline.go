package pipeline

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/cfg"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/playbook"
	"hootrix-main-backend/service/sage/rules"
)

func makeQuery(in Input) url.Values {
	q := url.Values{}
	if in.TraceID != "" {
		q.Set("trace_id", in.TraceID)
	}
	if in.ThreadKey != "" {
		q.Set("thread_key", in.ThreadKey)
	}
	if in.AgentID != "" {
		q.Set("agent_id", in.AgentID)
	}
	return q
}

// Pipeline maps to Eino Compose Graph nodes (fetch → feature → rules → llm → validate).
type Pipeline struct {
	cfg       cfg.Config
	collector *collector.Client
	rules     *rules.Engine
	llm       *llm.Client
	catalog   *catalog.Resolver
}

type Input struct {
	OwnerUserID    string
	Query          collector.FeatureBundle // pre-fetched bundle optional; if empty TraceID used
	TraceID        string
	ThreadKey      string
	AgentID        string
	Locale         string
	ModelProfileID string
}

type Output struct {
	Snapshot      feature.Snapshot
	Bundle        *collector.FeatureBundle
	Card          feature.TraceCard
	Pre           []rules.PreRecommendation
	Hints         catalog.Hints
	Reports       map[string]playbook.AgentOptimizationReport
	Analysis      *llm.AnalysisOutput
	RawLLM        string
	LLMUsage      llm.UsageMeta
}

func NewPipeline(c cfg.Config) *Pipeline {
	return &Pipeline{
		cfg:       c,
		collector: collector.NewClient(c),
		rules:     rules.NewEngine(),
		llm:       llm.NewClient(c),
		catalog:   catalog.NewResolver(c, resource.Redis),
	}
}

func (p *Pipeline) Run(ctx context.Context, in Input, bundle *collector.FeatureBundle) (*Output, error) {
	if bundle == nil && p.collector != nil {
		q := makeQuery(in)
		var err error
		bundle, err = p.collector.FeatureBundle(ctx, in.OwnerUserID, q)
		if err != nil {
			return nil, err
		}
	}
	snap := feature.Extract(bundle)
	card := feature.BuildTraceCard(bundle, snap)
	hints := p.catalog.ResolveAll(ctx, bundle, snap, in.ModelProfileID)
	pre := p.rules.Evaluate(snap, bundle, hints)
	locale := in.Locale
	if locale == "" {
		locale = "zh-CN"
	}
	reports := playbook.BuildAll(pre, snap, card, bundle, locale, hints)
	draftPlaybooks := playbook.DraftPlaybooksForLLM(reports)
	analysis, raw, usage, err := p.llm.Analyze(ctx, in.ModelProfileID, snap, card, pre, draftPlaybooks, in.Locale)
	if err != nil {
		analysis = llmDegrade(pre)
	}
	analysis = normalizeAnalysis(analysis, pre)
	analysis = validateAnalysis(analysis)
	return &Output{Snapshot: snap, Bundle: bundle, Card: card, Pre: pre, Hints: hints, Reports: reports, Analysis: analysis, RawLLM: raw, LLMUsage: usage}, nil
}

func validateAnalysis(analysis *llm.AnalysisOutput) *llm.AnalysisOutput {
	if analysis == nil {
		return analysis
	}
	validated := make([]llm.EnrichedRecommendation, 0, len(analysis.Recommendations))
	for _, r := range analysis.Recommendations {
		title := strings.TrimSpace(r.Title)
		if title == "" {
			continue
		}
		if r.Confidence < 0 {
			r.Confidence = 0
		}
		if r.Confidence > 1 {
			r.Confidence = 1
		}
		r.Title = title
		validated = append(validated, r)
	}
	analysis.Recommendations = validated
	analysis.SafetyFlags = mergeSafetyFlags(analysis.SafetyFlags, nil)
	return analysis
}

func normalizeAnalysis(analysis *llm.AnalysisOutput, pre []rules.PreRecommendation) *llm.AnalysisOutput {
	if analysis == nil {
		return llmDegrade(pre)
	}
	if len(analysis.Recommendations) == 0 && len(pre) > 0 {
		fallback := llmDegrade(pre)
		analysis.Recommendations = fallback.Recommendations
		analysis.SafetyFlags = mergeSafetyFlags(analysis.SafetyFlags, fallback.SafetyFlags)
	}
	if analysis.Recommendations == nil {
		analysis.Recommendations = []llm.EnrichedRecommendation{}
	}
	return analysis
}

func mergeSafetyFlags(existing, extra []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(existing)+len(extra))
	for _, f := range append(existing, extra...) {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if _, ok := seen[f]; ok {
			continue
		}
		seen[f] = struct{}{}
		out = append(out, f)
	}
	return out
}

func llmDegrade(pre []rules.PreRecommendation) *llm.AnalysisOutput {
	out := &llm.AnalysisOutput{SafetyFlags: []string{"llm_degraded"}}
	for _, p := range pre {
		out.Recommendations = append(out.Recommendations, llm.EnrichedRecommendation{
			Type: p.Type, Pillar: p.Pillar, Category: p.Category, Title: p.Title, Rationale: p.Rationale,
			Confidence: p.Confidence, EvidenceRefs: p.EvidenceRefs, MetricsBefore: p.MetricsBefore,
			EstAfter: p.EstAfter, Actions: p.Actions,
		})
	}
	return out
}

func SnapshotJSON(s feature.Snapshot) string {
	b, _ := json.Marshal(s)
	return string(b)
}
