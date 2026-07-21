package tools

// Definition is the single source of truth for tool ranking metadata.
// Specs live in specs_*.go; handlers live in runtime/tools.go.
type Definition struct {
	Name       string
	Family     Family
	ScopedOnly bool
	Keywords   []string
	// NeedsCache: scan/search require a cached trace/span entity first.
	NeedsCache bool
}

func definitions() []Definition {
	return []Definition{
		{Name: NameTopTraces, Family: FamilyCollector, Keywords: []string{"top", "trace", "token", "cost", "最高", "最多"}},
		{Name: NameDailyCost, Family: FamilyCollector, Keywords: []string{"daily", "cost", "spend", "花费", "每日", "每天"}},
		{Name: NameBehaviorDelta, Family: FamilyCollector, Keywords: []string{"delta", "drift", "behavior", "漂移", "变化"}},
		{Name: NameFindTracesByMetadata, Family: FamilyCollector, Keywords: []string{"metadata", "tag", "deploy", "标签"}},
		{Name: NameErrorSummary, Family: FamilyCollector, Keywords: []string{"error", "fail", "timeout", "exception", "失败", "报错", "超时", "错误"}},
		{Name: NameLatencyStats, Family: FamilyCollector, Keywords: []string{"latency", "slow", "p95", "p99", "bottleneck", "慢", "延迟"}},
		{Name: NameReadSpan, Family: FamilyCollector, ScopedOnly: true, Keywords: []string{"span", "read", "detail", "input", "output"}},
		{Name: NameScan, Family: FamilyScope, ScopedOnly: true, NeedsCache: true, Keywords: []string{"scan", "path", "jq", "truncated"}},
		{Name: NameSearch, Family: FamilyScope, ScopedOnly: true, NeedsCache: true, Keywords: []string{"search", "keyword", "pattern", "搜索"}},
		{Name: NameTraceCard, Family: FamilyScope, ScopedOnly: true, Keywords: []string{"trace", "card", "summary", "overview"}},
		{Name: NameDeepAnalysis, Family: FamilyAnalysis, ScopedOnly: true, Keywords: []string{"deep", "analysis", "optimize", "深度", "优化", "analyze"}},
		{Name: NameSearchSkills, Family: FamilyDiscovery, Keywords: []string{"skill", "skills", "clawhub", "技能", "install"}},
		{Name: NameSearchPlugins, Family: FamilyDiscovery, Keywords: []string{"plugin", "plugins", "插件", "channel"}},
		{Name: NameSearchKnowledge, Family: FamilyKnowledge, Keywords: []string{"doc", "docs", "openclaw", "knowledge", "文档", "安装", "配置"}},
		{Name: NameFetchURL, Family: FamilyKnowledge, Keywords: []string{"http", "https", "fetch", "url", "web"}},
	}
}

func definitionByName() map[string]Definition {
	out := make(map[string]Definition, len(definitions()))
	for _, d := range definitions() {
		out[d.Name] = d
	}
	return out
}
