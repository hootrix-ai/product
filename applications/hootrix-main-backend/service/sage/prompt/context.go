package prompt

import (
	"strings"

	"hootrix-main-backend/service/sage/turn"
)

// LoopState carries agent-loop execution status (updated each iteration).
type LoopState struct {
	Iteration       int      // 1-based display; 0 = not in loop
	MaxIterations   int
	RemainingBudget int      // remaining tool-output budget (chars); 0 = unknown
	MaxBudget       int      // total tool-output budget cap
	CompletedSteps  []string // finished subgoals / checked categories
	PendingSteps    []string // open questions / remaining subgoals
	FailureCount    int      // duplicate or failed tool calls
}

// StepContext carries per-step dynamic information for the current Think call.
type StepContext struct {
	RetrievedDocs   string   // knowledge or doc retrieval block
	PreviousActions []string // recent tool actions (name + summary)
	PlanBlock       string   // formatted Goal + Strategy plan
	NextObjective   string   // active step objective
}

// Context carries dynamic inputs for layered prompt composition.
type Context struct {
	Locale string

	// Page scope label (trace_detail, thread_detail, agent_detail, general).
	ScopeKind string
	// Human-readable scope summary for the system prompt footer.
	ScopeSummary string

	Mode    turn.AgentMode
	Intent  string
	UserMsg string
	Scoped  bool

	MaxRounds  int // session limit (runtime)
	ToolBudget int // session tool-output budget cap (runtime)

	// Agent loop: include tool catalog and operational hints.
	Agentic bool

	NeedChart            bool
	NeedSuggestions      bool
	NeedAnalysisFormat   bool
	NeedProductExplainer bool

	// Optional evidence-boundary facts (trace_id, thread_key, page data).
	ScopeFacts string

	OverviewTier          string
	OverviewTruncated     bool
	OverviewEstimatedToks int

	// Workspace filter (OpenClaw, Hermes-Agent, …) — scopes domain expert persona.
	WorkspaceName string

	// CurrentTime is injected into the runtime layer (RFC3339 or human-readable).
	CurrentTime string

	// KnownObservations are confirmed findings surfaced in the runtime layer.
	KnownObservations []string

	// Loop layer — agent execution state (changes each iteration).
	Loop LoopState

	// Step context layer — current-step observations, plan, scratchpad.
	Step StepContext
}

// NeedsChartForIntent reports whether the routed intent benefits from chart output hints.
func NeedsChartForIntent(intent string) bool {
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "daily_cost", "cost", "top_traces", "top", "behavior_delta", "drift":
		return true
	default:
		return false
	}
}

// NeedsChart reports whether the user message likely requests a chart.
func NeedsChart(userMsg string) bool {
	lower := strings.ToLower(strings.TrimSpace(userMsg))
	if lower == "" {
		return false
	}
	keys := []string{
		"chart", "graph", "plot", "visualiz", "pie chart", "bar chart",
		"趋势", "图表", "可视化", "占比", "分布", "折线", "柱状", "饼图", "breakdown",
	}
	for _, k := range keys {
		if strings.Contains(lower, k) {
			return true
		}
	}
	return false
}

// NeedsAnalysisFormat reports whether structured Conclusion/Evidence/Recommendations apply.
func NeedsAnalysisFormat(intent, userMsg string, scoped bool) bool {
	intent = strings.TrimSpace(strings.ToLower(intent))
	if isInformationalQuestion(userMsg) {
		return false
	}
	switch intent {
	case "deep_analysis", "analyze", "improve", "analysis",
		"behavior_delta", "drift", "read_span", "span":
		return true
	case "create_skill", "skill_discovery", "skills", "plugin_discovery", "plugins":
		return false
	default:
		if scoped && looksLikeAnalysisQuestion(userMsg) {
			return true
		}
		return false
	}
}

// NeedsProductExplainer reports OpenClaw/ClawHub product doc Q&A (including scoped follow-ups).
func NeedsProductExplainer(userMsg string, scoped bool) bool {
	if scoped && !isInformationalQuestion(userMsg) {
		return false
	}
	return isInformationalQuestion(userMsg) && turn.MessageNeedsProductKnowledge(userMsg)
}

// NeedsSuggestions reports whether composer-chip suggestion rules should load.
func NeedsSuggestions(mode turn.AgentMode, needAnalysis bool) bool {
	if needAnalysis {
		return true
	}
	return mode == turn.ModeReport || mode == turn.ModeAgentic
}

func isInformationalQuestion(userMsg string) bool {
	lower := strings.ToLower(strings.TrimSpace(userMsg))
	if lower == "" {
		return false
	}
	prefixes := []string{
		"什么是", "什么叫", "是什么", "是做什么", "是干什么的", "做什么的", "干什么",
		"what is", "what are", "what does", "define ", "explain what",
		"how do i install", "如何安装", "怎么安装",
		"如何创建", "怎么创建", "怎样创建", "如何编写", "怎么编写",
		"how to create", "how do i create", "how to write", "how do i write",
		"你是谁", "你是做什么", "介绍一下你", "你能做什么", "你能帮我什么",
		"who are you", "what are you", "introduce yourself", "what can you do",
	}
	if turn.IsProductGuideQuestion(userMsg) {
		return true
	}
	for _, p := range prefixes {
		if strings.HasPrefix(lower, p) || strings.Contains(lower, p) {
			return true
		}
	}
	if strings.HasSuffix(lower, "?") || strings.HasSuffix(lower, "？") {
		if strings.Contains(lower, "什么是") || strings.Contains(lower, "what is") ||
			strings.Contains(lower, "你是谁") || strings.Contains(lower, "who are you") {
			return true
		}
	}
	return false
}

// IsInformationalQuestion reports product/identity questions that should not use evidence-report format.
func IsInformationalQuestion(userMsg string) bool {
	return isInformationalQuestion(userMsg)
}

func looksLikeAnalysisQuestion(userMsg string) bool {
	lower := strings.ToLower(strings.TrimSpace(userMsg))
	keys := []string{
		"why", "root cause", "bottleneck", "slow", "error", "failed", "cost", "token",
		"top", "compare", "analyze", "optimiz", "latency", "p95", "drift",
		"为什么", "根因", "瓶颈", "慢", "错误", "失败", "花费", "消耗", "对比", "分析", "优化", "延迟",
	}
	for _, k := range keys {
		if strings.Contains(lower, k) {
			return true
		}
	}
	return false
}
