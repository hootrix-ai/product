package turn

import "strings"

// ContextObservation summarizes Stage-1 (overview) output for progressive context decisions.
type ContextObservation struct {
	Scoped              bool
	OverviewPresent     bool
	OverviewTruncated   bool
	HasActionableIssues bool
	Intent              string
}

// ContextNeed is the progressive prefetch decision after an observation stage.
type ContextNeed struct {
	Knowledge     bool
	Skills        bool
	KnowledgeConf float32
	SkillsConf    float32
}

func (n ContextNeed) NeedsLLMJudge(llmEnabled bool) bool {
	if !llmEnabled {
		return false
	}
	const threshold float32 = 0.75
	return n.KnowledgeConf < threshold || n.SkillsConf < threshold
}

// JudgeContextNeed decides whether to fetch knowledge and trace skill hints after overview.
func JudgeContextNeed(c Context, userMsg string, obs ContextObservation) ContextNeed {
	intent := obs.Intent
	if intent == "" {
		intent = ResolveIntent(c, userMsg)
	}
	return ContextNeed{
		Knowledge:     prefetchKnowledgeNeed(c, userMsg, intent, obs),
		Skills:        prefetchSkillsNeed(c, userMsg, intent, obs),
		KnowledgeConf: prefetchKnowledgeConfidence(c, userMsg, intent, obs),
		SkillsConf:    prefetchSkillsConfidence(c, userMsg, intent, obs),
	}
}

func prefetchKnowledgeNeed(c Context, userMsg, intent string, obs ContextObservation) bool {
	if IsCreateSkillIntent(intent) || IsSkillCreationQuestion(userMsg) {
		return true
	}
	if messageNeedsProductKnowledge(userMsg) {
		return true
	}
	if intentRequiresSkillTools(intent) || intentRequiresPluginTools(intent) {
		return true
	}
	lower := stringsToLowerTrim(userMsg)
	if IsSkillDiscoveryPhrase(lower) || IsPluginDiscoveryPhrase(lower) {
		return true
	}
	if messageContainsHTTPURL(userMsg) {
		return true
	}
	if c.Scoped() && isObservabilityOnlyQuery(userMsg) {
		return false
	}
	return false
}

func prefetchKnowledgeConfidence(c Context, userMsg, intent string, obs ContextObservation) float32 {
	if prefetchKnowledgeNeed(c, userMsg, intent, obs) {
		return 1.0
	}
	if c.Scoped() && isObservabilityOnlyQuery(userMsg) {
		return 0.95
	}
	if !c.Scoped() && !messageNeedsProductKnowledge(userMsg) {
		return 0.9
	}
	return 0.5
}

func prefetchSkillsNeed(c Context, userMsg, intent string, obs ContextObservation) bool {
	if !obs.Scoped || !obs.OverviewPresent {
		return false
	}
	if intentRequiresSkillTools(intent) || isDeepAnalysisIntent(intent) {
		return true
	}
	if !obs.HasActionableIssues {
		return false
	}
	if isObservabilityOnlyQuery(userMsg) {
		return false
	}
	if asksSkillOrOptimization(userMsg) {
		return true
	}
	return false
}

func prefetchSkillsConfidence(c Context, userMsg, intent string, obs ContextObservation) float32 {
	if prefetchSkillsNeed(c, userMsg, intent, obs) {
		return 1.0
	}
	if !obs.Scoped || !obs.HasActionableIssues {
		return 0.95
	}
	if isObservabilityOnlyQuery(userMsg) {
		return 0.9
	}
	return 0.55
}

func isObservabilityOnlyQuery(msg string) bool {
	lower := stringsToLowerTrim(msg)
	if lower == "" {
		return false
	}
	phrases := []string{
		"timeout", "timed out", "time out", "slow", "latency", "p95", "p99", "bottleneck",
		"failed", "failure", "error", "exception", "stack trace",
		"超时", "卡住", "挂了", "报错", "失败", "为什么", "为何", "怎么慢", "变慢",
		"why is", "why did", "what failed", "what went wrong",
	}
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return !messageNeedsProductKnowledge(msg)
		}
	}
	hasTrace := strings.Contains(lower, "trace") || strings.Contains(lower, "span") || strings.Contains(lower, "链路")
	if hasTrace && !messageNeedsProductKnowledge(msg) {
		return true
	}
	return false
}

func asksSkillOrOptimization(msg string) bool {
	lower := stringsToLowerTrim(msg)
	phrases := []string{
		"skill", "skills", "技能", "install", "安装", "clawhub", "optimize", "优化",
		"improve", "fix", "修复", "recommend", "推荐", "plugin", "插件",
	}
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

// IsObservabilityQuery reports trace debugging phrasing (timeout, errors, latency) without product doc intent.
func IsObservabilityQuery(msg string) bool {
	return isObservabilityOnlyQuery(msg)
}
