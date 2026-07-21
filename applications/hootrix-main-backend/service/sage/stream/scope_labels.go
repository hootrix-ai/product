package stream

// StepLabelForScope returns a user-facing step label adjusted for page scope (thread vs trace).
func StepLabelForScope(locale, key, scopeKind string) string {
	switch key {
	case "fetch_scope_card":
		return scopedFetchScopeCardLabel(locale, scopeKind)
	default:
		return StepLabel(locale, key)
	}
}

// ReasoningTitleForScope returns a user-facing reasoning block title adjusted for page scope.
func ReasoningTitleForScope(locale, key, scopeKind string) string {
	switch key {
	case "trace_card":
		return scopedSummaryCardLabel(locale, scopeKind)
	default:
		return ReasoningTitle(locale, key)
	}
}

// ScopeEvidenceCheckedLabel is the working-memory "checked" label for scoped evidence tools.
func ScopeEvidenceCheckedLabel(locale, scopeKind string) string {
	zh := locale == "zh-CN" || locale == "zh"
	switch scopeKind {
	case "thread_detail":
		if zh {
			return "会话"
		}
		return "thread"
	case "trace_detail":
		if zh {
			return "消息"
		}
		return "trace"
	default:
		if zh {
			return "范围"
		}
		return "scope"
	}
}

func scopedFetchScopeCardLabel(locale, scopeKind string) string {
	zh := locale == "zh-CN" || locale == "zh"
	switch scopeKind {
	case "thread_detail":
		if zh {
			return "加载当前范围会话摘要"
		}
		return "Load scoped thread summary"
	case "trace_detail":
		if zh {
			return "加载当前范围消息摘要"
		}
		return "Load scoped trace summary"
	default:
		return StepLabel(locale, "fetch_scope_card")
	}
}

func scopedSummaryCardLabel(locale, scopeKind string) string {
	zh := locale == "zh-CN" || locale == "zh"
	switch scopeKind {
	case "thread_detail":
		if zh {
			return "会话摘要卡"
		}
		return "Thread summary card"
	case "trace_detail":
		if zh {
			return "消息摘要卡"
		}
		return "Trace summary card"
	default:
		return ReasoningTitle(locale, "trace_card")
	}
}
