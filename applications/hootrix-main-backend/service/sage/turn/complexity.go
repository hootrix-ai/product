package turn

import "strings"

// TaskComplexity classifies how much orchestration a turn needs (Router output).
type TaskComplexity string

const (
	// ComplexityConversational is prose LLM with optional prefetch — no tool graph.
	ComplexityConversational TaskComplexity = "conversational"
	// ComplexityStructured is tool + one LLM format pass (no planner/evidence).
	ComplexityStructured TaskComplexity = "structured"
	// ComplexityInvestigate is multi-step why/how analysis with evidence output.
	ComplexityInvestigate TaskComplexity = "investigate"
	// ComplexityDeepAnalysis is scoped deep report generation.
	ComplexityDeepAnalysis TaskComplexity = "deep_analysis"
)

const (
	MaxInvestigateRounds   = 5
	MaxDeepAnalysisRounds  = 15
)

// ExecutionSpec is the Router-produced tool graph for Structured turns.
type ExecutionSpec struct {
	Tool string
	Args map[string]any
}

// ResolveComplexity maps intent + message + scope signals to task complexity.
func ResolveComplexity(c Context, userMsg, intent string, signals ScopeSignals, in RouteInput) TaskComplexity {
	if isDeepAnalysisIntent(intent) && c.Scoped() {
		return ComplexityDeepAnalysis
	}
	if isProductKnowledgeAnswerTurn(userMsg, intent) {
		if IsCreateSkillIntent(intent) || IsSkillCreationQuestion(userMsg) {
			return ComplexityConversational
		}
		if intentRequiresSkillTools(intent) || intentRequiresPluginTools(intent) {
			return ComplexityStructured
		}
		return ComplexityConversational
	}
	if strings.TrimSpace(strings.ToLower(intent)) == "chat" && (isSimpleChatMessage(userMsg) || isIdentityQuestionTurn(userMsg)) {
		return ComplexityConversational
	}
	if looksLikeTokenCostInvestigation(c, userMsg) {
		return ComplexityWorkspaceAudit
	}
	if LooksLikeWorkspaceOperationalStatus(c, userMsg) {
		return ComplexityWorkspaceAudit
	}
	if looksLikeWorkspaceTraceAudit(c, userMsg) {
		return ComplexityWorkspaceAudit
	}
	if looksLikeInvestigation(userMsg) {
		if c.Scoped() && looksLikeOptimizeOrFix(userMsg) {
			return ComplexityDeepAnalysis
		}
		return ComplexityInvestigate
	}
	if c.FollowUp || IsFollowUpContinuation(userMsg) {
		if (c.Scoped() || IsAnalyticalFollowUp(userMsg)) && !isProductKnowledgeAnswerTurn(userMsg, intent) {
			return ComplexityInvestigate
		}
	}
	if base, ok := intentBaseComplexity(intent, c); ok {
		return base
	}
	if !c.Scoped() {
		if intentRequiresSkillTools(intent) || intentRequiresPluginTools(intent) {
			return ComplexityStructured
		}
		// Product "what is / what does X do" questions: prefetch docs + direct rich answer, not investigate loop.
		if !messageContainsHTTPURL(userMsg) && isInformationalQuestionTurn(userMsg) && messageNeedsProductKnowledge(userMsg) {
			return ComplexityConversational
		}
		if messageContainsHTTPURL(userMsg) {
			return ComplexityInvestigate
		}
		if messageNeedsProductKnowledge(userMsg) || IsProductConfigurationQuestion(userMsg) {
			return ComplexityConversational
		}
		return ComplexityConversational
	}
	if intentRequiresAgentic(intent) {
		return ComplexityInvestigate
	}
	if intentRequiresSkillTools(intent) {
		return ComplexityStructured
	}
	if (in.HistoryLen > 0 || IsAnalyticalFollowUp(userMsg)) && !isProductKnowledgeAnswerTurn(userMsg, intent) {
		return ComplexityInvestigate
	}
	if !signals.Present {
		return ComplexityInvestigate
	}
	if signals.Truncated || signals.EstimatedTokens >= agenticThreshold(in) {
		return ComplexityInvestigate
	}
	return ComplexityConversational
}

func intentBaseComplexity(intent string, c Context) (TaskComplexity, bool) {
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "daily_cost", "cost", "top_traces", "top":
		return ComplexityStructured, true
	case "behavior_delta", "drift":
		return ComplexityInvestigate, true
	case "read_span", "span":
		if c.Scoped() {
			return ComplexityStructured, true
		}
		return ComplexityInvestigate, true
	case "input_tokens":
		return ComplexityStructured, true
	case "skill_discovery", "skills", "plugin_discovery", "plugins":
		return ComplexityStructured, true
	default:
		return "", false
	}
}

// looksLikeInvestigation detects why/root-cause/diagnostic phrasing (not simple what lookups).
func looksLikeInvestigation(msg string) bool {
	lower := stringsToLowerTrim(msg)
	if lower == "" {
		return false
	}
	if isInformationalQuestionTurn(msg) {
		return false
	}
	phrases := []string{
		"为什么", "为何", "怎么回事", "什么原因", "根因", "原因是什么",
		"暴涨", "激增", "突然", "spike", "surged", "increased sharply",
		"why ", "why?", "why is", "why are", "why did", "root cause", "what caused",
		"timeout", "timed out", "超时", "最慢", "slowest", "bottleneck", "哪个 span", "which span",
		"怎么优化", "如何优化", "how to fix", "how to improve",
	}
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

func looksLikeOptimizeOrFix(msg string) bool {
	lower := stringsToLowerTrim(msg)
	phrases := []string{
		"优化", "改进", "修复", "怎么办", "如何解决", "怎么解决", "如何修复", "如何改进",
		"fix", "improve", "optimize", "recommend", "suggestion", "怎么处理",
	}
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

// ComplexityNeedsEvidence reports whether Finalize should run Evidence Builder.
func ComplexityNeedsEvidence(c TaskComplexity) bool {
	return c == ComplexityInvestigate || c == ComplexityWorkspaceAudit
}

func isInformationalQuestionTurn(msg string) bool {
	lower := stringsToLowerTrim(msg)
	if lower == "" {
		return false
	}
	if isIdentityQuestionTurn(msg) {
		return true
	}
	prefixes := []string{
		"什么是", "什么叫", "是什么", "是做什么", "是干什么的", "做什么的", "干什么",
		"what is", "what are", "what does", "define ", "explain what",
		"how do i install", "如何安装", "怎么安装",
		"如何创建", "怎么创建", "怎样创建", "如何编写", "怎么编写",
		"how to create", "how do i create", "how to write", "how do i write",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(lower, p) || strings.Contains(lower, p) {
			return true
		}
	}
	return IsProductGuideQuestion(msg)
}

// IsProductGuideQuestion reports install/setup/configuration guide questions (not trace investigation).
func IsProductGuideQuestion(msg string) bool {
	lower := stringsToLowerTrim(msg)
	if lower == "" {
		return false
	}
	phrases := []string{
		"安装步骤", "安装指南", "安装方法", "安装教程", "怎样安装",
		"配置步骤", "配置指南", "配置方法", "怎么配置", "如何配置", "怎样配置",
		"设置步骤", "怎么设置", "如何设置", "部署步骤", "怎么部署", "如何部署",
		"创建步骤", "创建指南", "创建方法", "创建教程", "怎样创建",
		"install steps", "installation steps", "installation guide", "install guide",
		"setup guide", "getting started", "how to install", "how to setup", "how to configure",
		"setup steps", "configure openclaw", "openclaw install",
		"how to create", "create a skill", "write a skill", "custom skill",
	}
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

// isProductKnowledgeAnswerTurn reports OpenClaw/ClawHub doc Q&A that must not use trace root-cause investigation.
func isProductKnowledgeAnswerTurn(userMsg, intent string) bool {
	if looksLikeInvestigation(userMsg) || IsAnalyticalFollowUp(userMsg) {
		return false
	}
	if isDeepAnalysisIntent(intent) {
		return false
	}
	if messageContainsHTTPURL(userMsg) {
		return false
	}
	if !messageNeedsProductKnowledge(userMsg) {
		return false
	}
	return isInformationalQuestionTurn(userMsg) || IsSkillCreationQuestion(userMsg) || IsCreateSkillIntent(intent) ||
		IsProductConfigurationQuestion(userMsg)
}

// isIdentityQuestionTurn detects meta/identity questions that should not enter investigate loops.
func isIdentityQuestionTurn(msg string) bool {
	lower := stringsToLowerTrim(msg)
	if lower == "" {
		return false
	}
	phrases := []string{
		"你是谁", "你是做什么", "介绍一下你", "你能做什么", "你能帮我什么",
		"who are you", "what are you", "introduce yourself", "what can you do",
	}
	for _, p := range phrases {
		if strings.HasPrefix(lower, p) || strings.Contains(lower, p) {
			return true
		}
	}
	return false
}
