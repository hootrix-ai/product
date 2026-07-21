package tools

import (
	"sort"
	"strings"

	"hootrix-main-backend/service/sage/turn"
)

const maxCandidateTools = 8

// RetrieveInput carries context for tool ranking.
type RetrieveInput struct {
	Context turn.Context
	Plan    turn.ExecutionPlan
	UserMsg string
}

// RetrieveState carries loop progress for dynamic re-ranking.
type RetrieveState struct {
	CalledTools   map[string]int
	CacheSeeded   bool
	PlanToolHints []string
	AlwaysAllow   []string
}

// RankFamilies scores tool families for the query (Router-level candidates).
func RankFamilies(in RetrieveInput) []Family {
	intent := turn.ResolveIntent(in.Context, in.UserMsg)
	lower := strings.ToLower(strings.TrimSpace(in.UserMsg))
	scoped := in.Context.Scoped()

	scores := map[Family]float32{
		FamilyCollector: 2,
		FamilyScope:     1,
		FamilyKnowledge: 1,
		FamilyDiscovery: 1,
		FamilyAnalysis:  1,
	}
	if scoped {
		scores[FamilyScope] += 4
		scores[FamilyCollector] += 2
	} else {
		scores[FamilyCollector] += 5
	}

	switch intent {
	case "top_traces", "top":
		scores[FamilyCollector] += 12
	case "daily_cost", "cost":
		scores[FamilyCollector] += 12
	case "behavior_delta", "drift":
		scores[FamilyCollector] += 12
	case "read_span", "span":
		scores[FamilyCollector] += 10
		scores[FamilyScope] += 6
	case "create_skill":
		scores[FamilyKnowledge] += 14
	case "skill_discovery", "skills":
		scores[FamilyDiscovery] += 12
		scores[FamilyKnowledge] += 6
	case "plugin_discovery", "plugins":
		scores[FamilyDiscovery] += 12
		scores[FamilyKnowledge] += 4
	case "deep_analysis", "analyze", "improve", "analysis":
		scores[FamilyAnalysis] += 12
		scores[FamilyScope] += 4
	}

	if turn.IsReportMode(in.Plan) {
		scores[FamilyAnalysis] += 14
		scores[FamilyCollector] += 6
		scores[FamilyScope] += 4
		scores[FamilyDiscovery] += 4
	}

	obsQuery := turn.IsObservabilityQuery(in.UserMsg)
	if obsQuery {
		scores[FamilyCollector] += 10
		scores[FamilyScope] += 8
		scores[FamilyKnowledge] = 0
		scores[FamilyDiscovery] = 0
		scores[FamilyAnalysis] = max(scores[FamilyAnalysis]-4, 0)
	}
	if turn.MessageNeedsProductKnowledge(in.UserMsg) || strings.Contains(lower, "http://") || strings.Contains(lower, "https://") {
		scores[FamilyKnowledge] += 12
		scores[FamilyDiscovery] += 4
	}
	if in.Plan.AllowWeb {
		scores[FamilyKnowledge] += 2
	}

	type ranked struct {
		f     Family
		score float32
	}
	var list []ranked
	for f, s := range scores {
		if s <= 0 {
			continue
		}
		list = append(list, ranked{f, s})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].score == list[j].score {
			return list[i].f < list[j].f
		}
		return list[i].score > list[j].score
	})
	out := make([]Family, 0, len(list))
	for _, r := range list {
		out = append(out, r.f)
	}
	return out
}

// RankTools returns candidate tool names for the LLM (Retriever output).
func RankTools(in RetrieveInput) []string {
	return RankToolsWithState(in, RetrieveState{})
}

// RankToolsWithState ranks tools using loop progress (dynamic re-ranking).
func RankToolsWithState(in RetrieveInput, state RetrieveState) []string {
	families := RankFamilies(in)
	familyScores := map[Family]float32{}
	for i, f := range families {
		familyScores[f] = float32(len(families)-i) + 1
	}
	scoped := in.Context.Scoped()
	allowed := toolsInFamilies(familyScores, scoped)
	if len(allowed) == 0 {
		allowed = toolsInFamilies(map[Family]float32{
			FamilyCollector: 1,
			FamilyScope:     1,
		}, scoped)
	}

	lower := strings.ToLower(strings.TrimSpace(in.UserMsg))
	byName := catalogByName()
	scores := make(map[string]float32, len(allowed))
	obsQuery := turn.IsObservabilityQuery(in.UserMsg)

	for _, name := range allowed {
		entry, ok := byName[name]
		if !ok {
			continue
		}
		if name == NameFetchURL && !in.Plan.AllowWeb {
			continue
		}
		if obsQuery && (entry.Family == FamilyDiscovery || entry.Family == FamilyKnowledge) {
			continue
		}
		if entry.NeedsCache && !state.CacheSeeded {
			continue
		}
		scores[name] = familyScores[entry.Family]
		for _, kw := range entry.Keywords {
			if kw != "" && strings.Contains(lower, strings.ToLower(kw)) {
				scores[name] += 3
			}
		}
	}

	applyErrorLatencyDisambiguation(scores, lower)
	applyTokenSpikeInvestigationBoost(scores, lower)
	applyCalledToolAdjustments(scores, state)
	applyPlanToolHints(scores, state.PlanToolHints)

	type ranked struct {
		name  string
		score float32
	}
	var list []ranked
	for name, score := range scores {
		if score <= 0 {
			continue
		}
		list = append(list, ranked{name, score})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].score == list[j].score {
			return list[i].name < list[j].name
		}
		return list[i].score > list[j].score
	})

	limit := maxCandidateTools
	if limit > len(list) {
		limit = len(list)
	}
	out := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, list[i].name)
	}
	return EnsureInList(out, state.AlwaysAllow...)
}

func applyErrorLatencyDisambiguation(scores map[string]float32, lower string) {
	hasError := containsAny(lower, "error", "fail", "timeout", "exception", "失败", "报错", "超时", "错误")
	hasLatency := containsAny(lower, "latency", "slow", "p95", "p99", "bottleneck", "慢", "延迟")
	if hasError && !hasLatency {
		if _, ok := scores[NameErrorSummary]; ok {
			scores[NameErrorSummary] += 5
		}
		if _, ok := scores[NameLatencyStats]; ok {
			scores[NameLatencyStats] -= 4
			if scores[NameLatencyStats] < 1 {
				delete(scores, NameLatencyStats)
			}
		}
	}
	if hasLatency && !hasError {
		if _, ok := scores[NameLatencyStats]; ok {
			scores[NameLatencyStats] += 5
		}
		if _, ok := scores[NameErrorSummary]; ok {
			scores[NameErrorSummary] -= 4
			if scores[NameErrorSummary] < 1 {
				delete(scores, NameErrorSummary)
			}
		}
	}
}

func applyTokenSpikeInvestigationBoost(scores map[string]float32, lower string) {
	hasWhy := containsAny(lower, "为什么", "为何", "why ", "why?", "根因", "原因", "what caused")
	hasToken := containsAny(lower, "token", "tokens", "用量", "消耗", "花费", "cost", "暴涨", "激增", "突然", "spike", "surged")
	if !hasWhy || !hasToken {
		return
	}
	for _, name := range []string{NameDailyCost, NameBehaviorDelta, NameTopTraces} {
		if _, ok := scores[name]; ok {
			scores[name] += 6
		}
	}
}

func applyCalledToolAdjustments(scores map[string]float32, state RetrieveState) {
	if len(state.CalledTools) == 0 {
		return
	}
	if state.CalledTools[NameTraceCard] > 0 || state.CalledTools[NameReadSpan] > 0 {
		if _, ok := scores[NameScan]; ok {
			scores[NameScan] += 4
		}
		if _, ok := scores[NameSearch]; ok {
			scores[NameSearch] += 4
		}
	}
	for name, count := range state.CalledTools {
		if count <= 0 {
			continue
		}
		if _, ok := scores[name]; !ok {
			continue
		}
		switch name {
		case NameTraceCard, NameReadSpan, NameScan, NameSearch:
			continue
		default:
			scores[name] -= float32(count) * 3
			if scores[name] < 1 {
				delete(scores, name)
			}
		}
	}
}

func applyPlanToolHints(scores map[string]float32, hints []string) {
	for _, hint := range hints {
		hint = strings.TrimSpace(hint)
		if hint == "" {
			continue
		}
		if _, ok := scores[hint]; ok {
			scores[hint] += 8
		}
	}
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if sub != "" && strings.Contains(s, strings.ToLower(sub)) {
			return true
		}
	}
	return false
}

func max(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
