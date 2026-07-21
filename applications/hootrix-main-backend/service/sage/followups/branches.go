package followups

import (
	"hootrix-main-backend/service/sage/tools"
	"hootrix-main-backend/service/sage/turn"
)

type branchID string

const (
	branchTrace        branchID = "trace"
	branchMetrics      branchID = "metrics"
	branchDeployment   branchID = "deployment"
	branchCost         branchID = "cost"
	branchBehavior     branchID = "behavior"
	branchAnalysis     branchID = "analysis"
	branchSimilarTrace branchID = "similar_trace"
)

type branchSpec struct {
	id                branchID
	priority          int
	scopedOnly        bool
	unscopedOnly      bool
	satisfyingTools   []string
	satisfyingChecked []string
}

func branchCatalog(scoped bool) []branchSpec {
	all := []branchSpec{
		{
			id: branchTrace, priority: 10,
			satisfyingTools:   []string{tools.NameReadSpan, tools.NameScan, tools.NameSearch, tools.NameTraceCard, tools.NameTopTraces},
			satisfyingChecked: []string{"trace"},
		},
		{
			id: branchMetrics, priority: 20,
			satisfyingTools:   []string{tools.NameErrorSummary, tools.NameLatencyStats},
			satisfyingChecked: []string{"metrics", "errors", "latency"},
		},
		{
			id: branchDeployment, priority: 25,
			satisfyingTools:   []string{tools.NameFindTracesByMetadata},
			satisfyingChecked: []string{"deployment", "metadata"},
		},
		{
			id: branchCost, priority: 30, unscopedOnly: true,
			satisfyingTools:   []string{tools.NameDailyCost, tools.NameTopTraces},
			satisfyingChecked: []string{"workspace", "cost"},
		},
		{
			id: branchBehavior, priority: 35,
			satisfyingTools:   []string{tools.NameBehaviorDelta},
			satisfyingChecked: []string{"behavior"},
		},
		{
			id: branchAnalysis, priority: 40, scopedOnly: true,
			satisfyingTools:   []string{tools.NameDeepAnalysis},
			satisfyingChecked: []string{"analysis"},
		},
		{
			id: branchSimilarTrace, priority: 15, scopedOnly: true,
			satisfyingTools: []string{tools.NameTopTraces, tools.NameFindTracesByMetadata},
		},
	}
	var out []branchSpec
	for _, b := range all {
		if b.scopedOnly && !scoped {
			continue
		}
		if b.unscopedOnly && scoped {
			continue
		}
		out = append(out, b)
	}
	return out
}

func toolSatisfiesBranch(toolName string, spec branchSpec) bool {
	for _, t := range spec.satisfyingTools {
		if t == toolName {
			return true
		}
	}
	return false
}

func checkedSatisfiesBranch(cat string, spec branchSpec) bool {
	for _, c := range spec.satisfyingChecked {
		if c == cat {
			return true
		}
	}
	return false
}

func branchChip(id branchID, locale string, c turn.Context) (label, message, intent string, ok bool) {
	zh := locale == "zh-CN" || locale == "zh"
	traceHint := c.TraceID
	if traceHint == "" {
		traceHint = "当前 scope"
	}
	switch id {
	case branchMetrics:
		if zh {
			return "查看 Metrics", "当前 scope 的 P95 延迟和 top errors 是什么？", "latency", true
		}
		return "Check Metrics", "What are the P95 latency and top errors in this scope?", "latency", true
	case branchDeployment:
		if zh {
			return "查看 Deployment", "有没有 deployment 或 metadata 标签相关的 trace？", "top", true
		}
		return "Check Deployment", "Are there traces tagged with deployment or metadata labels?", "top", true
	case branchSimilarTrace:
		if zh {
			return "Similar Trace", "有没有 token 或 cost 相近的相似 trace？", "top", true
		}
		return "Similar Trace", "Are there similar traces with comparable token or cost usage?", "top", true
	case branchTrace:
		if c.Scoped() {
			if zh {
				return "展开 Trace", "当前 trace 里哪些 span 的 input token 最高？", "read_span", true
			}
			return "Expand Trace", "Which spans have the highest input tokens in this trace?", "read_span", true
		}
		if zh {
			return "查看 Top Trace", "workspace 里 token 或 cost 最高的 trace 有哪些？", "top", true
		}
		return "Top Traces", "Which traces have the highest token or cost usage in the workspace?", "top", true
	case branchCost:
		if zh {
			return "查看 Cost", "最近几天的 daily token spend 趋势如何？", "daily_cost", true
		}
		return "Check Cost", "How has daily token spend trended over the recent window?", "daily_cost", true
	case branchBehavior:
		if zh {
			return "Tool 变化", "最近 tool 调用分布相对上一窗口有什么变化？", "behavior_delta", true
		}
		return "Tool Drift", "How has tool-call distribution changed vs the previous window?", "behavior_delta", true
	case branchAnalysis:
		if zh {
			return "深度分析", traceHint + " 是否需要跑一次深度分析并给出优化建议？", "deep_analysis", true
		}
		return "Deep Analysis", "Should we run deep analysis on " + traceHint + " for optimization recommendations?", "deep_analysis", true
	default:
		return "", "", "", false
	}
}

func chipForToolHint(toolName, locale string, c turn.Context) (label, message, intent string, ok bool) {
	switch toolName {
	case tools.NameErrorSummary, tools.NameLatencyStats:
		return branchChip(branchMetrics, locale, c)
	case tools.NameFindTracesByMetadata:
		return branchChip(branchDeployment, locale, c)
	case tools.NameTopTraces:
		if c.Scoped() {
			return branchChip(branchSimilarTrace, locale, c)
		}
		return branchChip(branchTrace, locale, c)
	case tools.NameReadSpan, tools.NameScan, tools.NameSearch, tools.NameTraceCard:
		return branchChip(branchTrace, locale, c)
	case tools.NameDailyCost:
		return branchChip(branchCost, locale, c)
	case tools.NameBehaviorDelta:
		return branchChip(branchBehavior, locale, c)
	case tools.NameDeepAnalysis:
		return branchChip(branchAnalysis, locale, c)
	default:
		return "", "", "", false
	}
}
