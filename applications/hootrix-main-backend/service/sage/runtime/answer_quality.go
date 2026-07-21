package runtime

import (
	"strings"
	"unicode/utf8"

	"hootrix-main-backend/service/sage/turn"
)

// isIntentOnlyAnswer detects plan/preamble text without substantive analysis.
func isIntentOnlyAnswer(content string) bool {
	text := strings.TrimSpace(sanitizeAssistantAnswer(content))
	if text == "" {
		return true
	}
	if strings.Contains(text, "## ") {
		return false
	}
	lower := strings.ToLower(text)

	planningMarkers := []string{
		"用户问的是", "用户想了解", "用户想要", "根据上下文", "这意味着",
		"页面数据", "当前 scope", "current scope",
		"the user is asking", "based on the context", "this means the user",
		"i need to check", "i need to look", "i need to fetch", "i need to get",
		"我需要查看", "我需要获取", "我需要先", "让我先获取", "让我先查看", "让我先看看",
		"看看有哪些", "先看看有哪些", "来获取工作区", "来分析运行",
	}
	for _, p := range planningMarkers {
		if strings.Contains(lower, p) || strings.Contains(text, p) {
			return true
		}
	}

	intentPrefixes := []string{
		"我来", "我将", "我会", "我需要", "让我", "首先", "先",
		"i will", "i'll", "let me", "i need to", "first i",
	}
	for _, p := range intentPrefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}

	intentAnywhere := []string{
		"我需要", "让我先", "让我来", "我将先",
		"i need to", "let me first", "let me start",
	}
	for _, p := range intentAnywhere {
		if strings.Contains(lower, p) {
			return true
		}
	}

	// Long prose without Markdown sections is still planning/meta commentary, not a final answer.
	if utf8.RuneCountInString(text) > 600 {
		return false
	}
	return false
}

func toolExecutionNudge(locale, userMsg string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "不要只描述计划，也不要在正文里写 FunctionCall / DSML / tool_call 等伪语法。请通过 native tool calling 接口立即调用相关工具（如 get_top_traces、read_span、scan、search），然后输出含 ## 主要发现、## 结论、## 建议 的 Markdown 分析。"
	}
	return "Do not only describe a plan, and never write FunctionCall / DSML / tool_call markup in message text. Use the native tool-calling API now (e.g. get_top_traces, read_span, scan, search), then reply with Markdown including ## Key findings, ## Conclusion, and ## Recommendations."
}

func requiresToolExecution(userMsg string) bool {
	return turn.RequiresToolExecution(userMsg)
}
