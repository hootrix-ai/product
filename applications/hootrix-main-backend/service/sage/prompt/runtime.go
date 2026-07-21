package prompt

import (
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/turn"
)

func runtimePrompt(c Context) string {
	if zh(c.Locale) {
		return runtimePromptZH(c)
	}
	return runtimePromptEN(c)
}

func hasRuntimeContent(c Context) bool {
	return c.Mode != "" || c.MaxRounds > 0 || c.ToolBudget > 0 ||
		c.OverviewTier != "" || strings.TrimSpace(c.ScopeFacts) != "" ||
		c.ScopeKind != "" || strings.TrimSpace(c.ScopeSummary) != "" ||
		c.Agentic || len(c.KnownObservations) > 0 ||
		strings.TrimSpace(c.CurrentTime) != ""
}

func runtimePromptEN(c Context) string {
	var parts []string
	if ws := workspaceBlockEN(c); ws != "" {
		parts = append(parts, ws)
	}
	if exec := executionBlockEN(c); exec != "" {
		parts = append(parts, exec)
	}
	if obs := knownObservationsBlockEN(c.KnownObservations); obs != "" {
		parts = append(parts, obs)
	}
	if c.Agentic {
		if tools := agentToolCatalogEN(c.WorkspaceName); tools != "" {
			parts = append(parts, tools)
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

func runtimePromptZH(c Context) string {
	var parts []string
	if ws := workspaceBlockZH(c); ws != "" {
		parts = append(parts, ws)
	}
	if exec := executionBlockZH(c); exec != "" {
		parts = append(parts, exec)
	}
	if obs := knownObservationsBlockZH(c.KnownObservations); obs != "" {
		parts = append(parts, obs)
	}
	if c.Agentic {
		if tools := agentToolCatalogZH(c.WorkspaceName); tools != "" {
			parts = append(parts, tools)
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

func workspaceBlockEN(c Context) string {
	expert := workspaceExpertFor(c.WorkspaceName)
	scope := scopeDisplayEN(c)
	var b strings.Builder
	b.WriteString("Workspace\n\n")
	b.WriteString("Domain focus:\n")
	b.WriteString(expert.DomainEN)
	b.WriteString("\n\nWorkspace boundary:\n")
	b.WriteString(expert.BoundaryEN)
	b.WriteString("\n\nCurrent scope:\n")
	b.WriteString(scope)
	b.WriteString("\n\nScope may be empty or refer to a trace, thread, or other runtime object. Scope provides context only; it does not mean the user wants scope analysis.")
	return strings.TrimSpace(b.String())
}

func workspaceBlockZH(c Context) string {
	expert := workspaceExpertFor(c.WorkspaceName)
	scope := scopeDisplayZH(c)
	var b strings.Builder
	b.WriteString("工作区\n\n")
	b.WriteString("领域范围：\n")
	b.WriteString(expert.DomainZH)
	b.WriteString("\n\n工作区边界：\n")
	b.WriteString(expert.BoundaryZH)
	b.WriteString("\n\n当前 Scope：\n")
	b.WriteString(scope)
	b.WriteString("\n\nScope 可能为空，也可能对应 Trace、Thread 或其他运行对象。Scope 仅提供上下文，不代表用户一定希望分析 Scope。")
	return strings.TrimSpace(b.String())
}

func scopeDisplayEN(c Context) string {
	if s := strings.TrimSpace(c.ScopeSummary); s != "" {
		return s
	}
	if s := strings.TrimSpace(c.ScopeKind); s != "" {
		return s
	}
	return "general (no trace/thread selected)"
}

func scopeDisplayZH(c Context) string {
	if s := strings.TrimSpace(c.ScopeSummary); s != "" {
		return s
	}
	if s := scopeLabelZH(c.ScopeKind); s != "" {
		return s
	}
	return "通用（无 trace/thread 选中）"
}

func executionBlockEN(c Context) string {
	var b strings.Builder
	b.WriteString("Runtime\n")
	if t := strings.TrimSpace(c.CurrentTime); t != "" {
		b.WriteString(fmt.Sprintf("- Current time: %s\n", t))
	}
	if c.Mode != "" {
		b.WriteString(fmt.Sprintf("- Mode: %s\n", c.Mode))
	} else {
		b.WriteString("- Mode: chat\n")
	}
	if c.MaxRounds > 0 {
		b.WriteString(fmt.Sprintf("- Max tool rounds: %d\n", c.MaxRounds))
	}
	if c.ToolBudget > 0 {
		b.WriteString(fmt.Sprintf("- Tool output budget cap: %d chars\n", c.ToolBudget))
	}
	if c.Agentic {
		b.WriteString("- Working memory: enabled\n")
	}
	if c.OverviewTier != "" {
		b.WriteString(fmt.Sprintf("- Overview: tier=%s truncated=%v", c.OverviewTier, c.OverviewTruncated))
		if c.OverviewEstimatedToks > 0 {
			b.WriteString(fmt.Sprintf(" ~%d tokens", c.OverviewEstimatedToks))
		}
		b.WriteString("\n")
	}
	if facts := strings.TrimSpace(c.ScopeFacts); facts != "" {
		b.WriteString("\nEvidence boundary:\n")
		b.WriteString(facts)
		b.WriteString("\n")
	}
	out := strings.TrimSpace(b.String())
	if out == "Runtime" {
		return ""
	}
	return out
}

func executionBlockZH(c Context) string {
	var b strings.Builder
	b.WriteString("运行环境\n")
	if t := strings.TrimSpace(c.CurrentTime); t != "" {
		b.WriteString(fmt.Sprintf("- 当前时间：%s\n", t))
	}
	if c.Mode != "" {
		b.WriteString(fmt.Sprintf("- 模式：%s\n", modeLabelZH(c.Mode)))
	} else {
		b.WriteString("- 模式：对话\n")
	}
	if c.MaxRounds > 0 {
		b.WriteString(fmt.Sprintf("- 最大工具轮次：%d\n", c.MaxRounds))
	}
	if c.ToolBudget > 0 {
		b.WriteString(fmt.Sprintf("- 工具输出预算上限：%d 字符\n", c.ToolBudget))
	}
	if c.Agentic {
		b.WriteString("- 工作记忆：已启用\n")
	}
	if c.OverviewTier != "" {
		b.WriteString(fmt.Sprintf("- Overview：tier=%s truncated=%v", c.OverviewTier, c.OverviewTruncated))
		if c.OverviewEstimatedToks > 0 {
			b.WriteString(fmt.Sprintf(" ~%d tokens", c.OverviewEstimatedToks))
		}
		b.WriteString("\n")
	}
	if facts := strings.TrimSpace(c.ScopeFacts); facts != "" {
		b.WriteString("\n证据边界：\n")
		b.WriteString(facts)
		b.WriteString("\n")
	}
	out := strings.TrimSpace(b.String())
	if out == "运行环境" {
		return ""
	}
	return out
}

func knownObservationsBlockEN(obs []string) string {
	if len(obs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Known observations\n")
	for _, o := range obs {
		b.WriteString("- ")
		b.WriteString(o)
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func knownObservationsBlockZH(obs []string) string {
	if len(obs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("已知观察\n")
	for _, o := range obs {
		b.WriteString("- ")
		b.WriteString(o)
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func agentToolCatalogEN(workspaceName string) string {
	var knowledgeDesc string
	if NormalizeWorkspaceName(workspaceName) == "Hermes-Agent" {
		knowledgeDesc = "Hermes-Agent docs (vector search)"
	} else {
		knowledgeDesc = "OpenClaw docs and ClawHub pages (vector search)"
	}

	var skillsDesc string
	if NormalizeWorkspaceName(workspaceName) == "Hermes-Agent" {
		skillsDesc = " (Hermes-Agent plugin catalog)"
	} else {
		skillsDesc = ": ClawHub catalog"
	}

	return fmt.Sprintf(`Available tools
- scan: path-query cached trace/thread/span JSON
- search: keyword search in cached scope JSON
- read_span: expand a span from cached scope data
- search_knowledge: %s
- search_skills / search_plugins%s
- fetch_url: public HTTP(S) pages
- get_top_traces, get_daily_cost, get_behavior_delta, get_error_summary, get_latency_stats, find_traces_by_metadata: workspace trends

Tool invocation
- Call tools only through the native tool-calling API.
- Never write FunctionCall / tool_call / DSML / invoke markup in assistant message text.`, knowledgeDesc, skillsDesc)
}

func agentToolCatalogZH(workspaceName string) string {
	var knowledgeDesc string
	if NormalizeWorkspaceName(workspaceName) == "Hermes-Agent" {
		knowledgeDesc = "Hermes-Agent 文档（向量检索）"
	} else {
		knowledgeDesc = "OpenClaw 文档与 ClawHub 页面（向量检索）"
	}

	var skillsDesc string
	if NormalizeWorkspaceName(workspaceName) == "Hermes-Agent" {
		skillsDesc = "（Hermes-Agent 插件目录）"
	} else {
		skillsDesc = "：ClawHub 目录"
	}

	return fmt.Sprintf(`可用工具
- scan：对已缓存 trace/thread/span JSON 做路径查询
- search：在当前 scope 缓存 JSON 中关键词搜索
- read_span：从缓存 scope 数据展开 Span
- search_knowledge：%s
- search_skills / search_plugins%s
- fetch_url：公开 HTTP(S) 页面
- get_top_traces、get_daily_cost、get_behavior_delta、get_error_summary、get_latency_stats、find_traces_by_metadata：跨 workspace 趋势分析

工具调用
- 只能通过 native tool calling 接口调用工具。
- 禁止在 assistant 正文里写 FunctionCall / tool_call / DSML / invoke 等伪语法。`, knowledgeDesc, skillsDesc)
}

func modeLabelZH(mode turn.AgentMode) string {
	switch mode {
	case turn.ModeFastChat:
		return "快速对话"
	case turn.ModeInline:
		return "内联回答"
	case turn.ModeAgentic:
		return "调查"
	case turn.ModeReport:
		return "报告"
	default:
		return string(mode)
	}
}
