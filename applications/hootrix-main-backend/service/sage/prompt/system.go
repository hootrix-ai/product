package prompt

import (
	_ "embed"
	"strings"
)

//go:embed prompt_md/sage_system_zh.md
var systemPromptZHContent string

//go:embed prompt_md/sage_system_en.md
var systemPromptENContent string

func systemPrompt(c Context) string {
	if zh(c.Locale) {
		return systemPromptZH(c)
	}
	return systemPromptEN(c)
}

func systemPromptEN(c Context) string {
	expert := workspaceExpertFor(c.WorkspaceName)
	content := replacePlaceholders(systemPromptENContent, map[string]string{
		"{{expert_name}}": expert.DisplayName,
		"{{workspace}}":   c.WorkspaceName,
	})
	return content
}

func systemPromptZH(c Context) string {
	expert := workspaceExpertFor(c.WorkspaceName)
	content := replacePlaceholders(systemPromptZHContent, map[string]string{
		"{{expert_name}}": expert.DisplayName,
		"{{workspace}}":   c.WorkspaceName,
	})
	return content
}

func replacePlaceholders(content string, replacements map[string]string) string {
	result := content
	for placeholder, value := range replacements {
		result = strings.ReplaceAll(result, placeholder, value)
	}
	return result
}

func scopeLabelZH(kind string) string {
	switch kind {
	case "trace_detail":
		return "Trace 详情"
	case "thread_detail":
		return "Thread 详情"
	case "agent_detail":
		return "Agent 详情"
	default:
		return "工作区通用（未选中 trace/thread）"
	}
}

func zh(locale string) bool {
	return locale == "zh-CN" || locale == "zh"
}
