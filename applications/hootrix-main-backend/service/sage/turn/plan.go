package turn

// AgentMode selects which turn pipeline branch runs after ROUTER.
type AgentMode string

const (
	ModeFastChat   AgentMode = "fast_chat"
	ModeReport     AgentMode = "report"
	ModeInline     AgentMode = "inline"
	ModeStructured AgentMode = "structured"
	ModeAgentic    AgentMode = "agentic"
)

// IsReportMode reports whether the plan uses the unified agent runtime in report mode.
func IsReportMode(plan ExecutionPlan) bool {
	return plan.Mode == ModeReport || plan.Complexity == ComplexityDeepAnalysis
}

// ExecutionPlan is the cost-aware ROUTER output consumed by all downstream runtime phases.
type ExecutionPlan struct {
	Mode         AgentMode
	Complexity   TaskComplexity
	ResponseKind ResponseKind
	OutputStyle  OutputStyle

	NeedEvidence  bool
	NeedReport    bool
	NeedFollowups bool
	NeedCitations bool
	NeedPlanner   bool

	NeedPrefetch bool
	MaxRounds    int
	ToolBudget   int
	AllowWeb     bool

	Execution      ExecutionSpec
	ExecutionBatch []ExecutionSpec

	// NeedSynthesizer is deprecated: use NeedEvidence || NeedReport. Kept for telemetry compatibility.
	NeedSynthesizer bool
	Confidence      float32
}

// ScopeSignals carries prefetch sizing used for inline vs agentic decisions.
type ScopeSignals struct {
	Present         bool
	Truncated       bool
	EstimatedTokens int
}

// RouteInput holds turn inputs for routing (no runtime deps).
type RouteInput struct {
	LLMEnabled             bool
	HistoryLen             int
	AgenticThresholdTokens int
}

const (
	defaultAgenticThreshold = 50_000
	defaultToolBudget       = 150_000
)

func agenticThreshold(in RouteInput) int {
	if in.AgenticThresholdTokens > 0 {
		return in.AgenticThresholdTokens
	}
	return defaultAgenticThreshold
}

// Plan returns an early execution plan before prefetch (fast_chat / report are terminal).
func Plan(c Context, userMsg string, in RouteInput) ExecutionPlan {
	if routeFastChat(c, userMsg) {
		return planFastChat()
	}
	intent := ResolveIntent(c, userMsg)
	if isDeepAnalysisIntent(intent) && c.Scoped() {
		return planDeepAnalysis()
	}
	complexity := ResolveComplexity(c, userMsg, intent, ScopeSignals{}, in)
	if complexity == ComplexityConversational {
		return finishPlan(ExecutionPlan{
			Mode:         ModeInline,
			Complexity:   ComplexityConversational,
			NeedPrefetch: true,
			AllowWeb:     messageContainsHTTPURL(userMsg),
			Confidence:   0.5,
		}, c, userMsg, intent)
	}
	return buildPlanFromComplexity(complexity, c, userMsg, intent, ScopeSignals{}, in)
}

// RefinePlan completes the plan after prefetch and scope sizing.
func RefinePlan(c Context, userMsg string, in RouteInput, signals ScopeSignals) ExecutionPlan {
	if routeFastChat(c, userMsg) {
		return planFastChat()
	}
	intent := ResolveIntent(c, userMsg)
	if isDeepAnalysisIntent(intent) && c.Scoped() {
		return planDeepAnalysis()
	}
	complexity := ResolveComplexity(c, userMsg, intent, signals, in)
	if complexity == ComplexityConversational {
		if !in.LLMEnabled {
			return planInline(0.95, c, userMsg, intent)
		}
		return planInline(inlineConfidence(signals, in), c, userMsg, intent)
	}
	return buildPlanFromComplexity(complexity, c, userMsg, intent, signals, in)
}

func buildPlanFromComplexity(complexity TaskComplexity, c Context, userMsg, intent string, signals ScopeSignals, in RouteInput) ExecutionPlan {
	spec, hasSpec := ExecutionSpecForIntent(c, userMsg, intent)
	complexity = escalateComplexity(complexity, hasSpec)

	switch complexity {
	case ComplexityWorkspaceAudit:
		if looksLikeTokenCostInvestigation(c, userMsg) {
			return planTokenCostInvestigation(c, userMsg, intent)
		}
		return planWorkspaceAudit(c, userMsg, intent)
	case ComplexityStructured:
		p := ExecutionPlan{
			Mode:         ModeStructured,
			Complexity:   ComplexityStructured,
			NeedPrefetch: true,
			NeedPlanner:  false,
			MaxRounds:    1,
			ToolBudget:   defaultToolBudget,
			Confidence:   0.9,
			AllowWeb:     messageContainsHTTPURL(userMsg),
		}
		if hasSpec {
			p.Execution = spec
		}
		return finishPlan(p, c, userMsg, intent)
	case ComplexityInvestigate:
		conf := float32(0.85)
		if signals.Truncated || signals.EstimatedTokens >= agenticThreshold(in) {
			conf = 0.95
		}
		p := ExecutionPlan{
			Mode:         ModeAgentic,
			Complexity:   ComplexityInvestigate,
			NeedPrefetch: true,
			NeedPlanner:  true,
			MaxRounds:    MaxInvestigateRounds,
			ToolBudget:   defaultToolBudget,
			Confidence:   conf,
			AllowWeb:     messageContainsHTTPURL(userMsg) || messageNeedsProductKnowledge(userMsg),
		}
		if hasSpec {
			p.Execution = spec
		}
		return finishPlan(p, c, userMsg, intent)
	case ComplexityDeepAnalysis:
		return planDeepAnalysis()
	default:
		return planInline(inlineConfidence(signals, in), c, userMsg, intent)
	}
}

func escalateComplexity(complexity TaskComplexity, hasSpec bool) TaskComplexity {
	if complexity == ComplexityStructured && !hasSpec {
		return ComplexityInvestigate
	}
	return complexity
}

func finishPlan(base ExecutionPlan, c Context, userMsg, intent string) ExecutionPlan {
	p := base
	switch p.Complexity {
	case ComplexityDeepAnalysis, ComplexityInvestigate, ComplexityWorkspaceAudit:
		p.NeedEvidence = ComplexityNeedsEvidence(p.Complexity)
	case ComplexityStructured, ComplexityConversational:
		p.NeedEvidence = false
		p.NeedReport = false
	}

	switch p.Mode {
	case ModeReport:
		p.ResponseKind = ResponseReport
		p.OutputStyle = OutputStyleReportLongform
		p.NeedReport = true
		p.NeedEvidence = false
	case ModeFastChat, ModeInline, ModeStructured:
		p.ResponseKind = ResponseDirect
		p.OutputStyle = OutputStyleProse
		if p.Mode == ModeStructured || (p.Mode == ModeInline && isInformationalProductTurn(c, userMsg)) {
			p.OutputStyle = OutputStyleStructuredMarkdown
		}
		p.NeedEvidence = false
		p.NeedReport = false
	case ModeAgentic:
		p.OutputStyle = OutputStyleStructuredMarkdown
		if p.NeedEvidence {
			p.ResponseKind = ResponseEvidence
		} else {
			p.ResponseKind = ResponseDirect
			p.NeedEvidence = false
		}
		p.NeedReport = false
	default:
		p.ResponseKind = ResponseDirect
		p.OutputStyle = OutputStyleProse
		p.NeedEvidence = false
		p.NeedReport = false
	}
	p.NeedFollowups = p.Mode != ModeFastChat && !isIdentityQuestionTurn(userMsg)
	p.NeedCitations = p.NeedEvidence || p.NeedReport
	p.NeedSynthesizer = p.NeedEvidence || p.NeedReport
	return p
}

func planFastChat() ExecutionPlan {
	return finishPlan(ExecutionPlan{
		Mode:         ModeFastChat,
		Complexity:   ComplexityConversational,
		NeedPrefetch: false,
		MaxRounds:    0,
		ToolBudget:   0,
		AllowWeb:     false,
		Confidence:   1.0,
	}, Context{}, "", "chat")
}

func planDeepAnalysis() ExecutionPlan {
	return finishPlan(ExecutionPlan{
		Mode:         ModeReport,
		Complexity:   ComplexityDeepAnalysis,
		NeedPrefetch: true,
		NeedPlanner:  true,
		MaxRounds:    MaxDeepAnalysisRounds,
		ToolBudget:   defaultToolBudget,
		AllowWeb:     false,
		Confidence:   1.0,
	}, Context{}, "", "deep_analysis")
}

func isInformationalProductTurn(c Context, userMsg string) bool {
	return isInformationalQuestionTurn(userMsg) && messageNeedsProductKnowledge(userMsg)
}

func planInline(confidence float32, c Context, userMsg, intent string) ExecutionPlan {
	return finishPlan(ExecutionPlan{
		Mode:         ModeInline,
		Complexity:   ComplexityConversational,
		NeedPrefetch: true,
		MaxRounds:    0,
		ToolBudget:   0,
		AllowWeb:     false,
		Confidence:   confidence,
	}, c, userMsg, intent)
}

func inlineConfidence(signals ScopeSignals, in RouteInput) float32 {
	if !signals.Present {
		return 0.7
	}
	if signals.Truncated || signals.EstimatedTokens >= agenticThreshold(in) {
		return 0.6
	}
	return 0.9
}

// Deprecated: MaxReportRounds aliases MaxDeepAnalysisRounds for compatibility.
const MaxReportRounds = MaxDeepAnalysisRounds
