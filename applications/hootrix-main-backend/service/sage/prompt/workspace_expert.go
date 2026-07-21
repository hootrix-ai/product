package prompt

import "strings"

type workspaceExpert struct {
	DisplayName string
	DomainEN    string
	DomainZH    string
	BoundaryEN  string
	BoundaryZH  string
}

func NormalizeWorkspaceName(raw string) string {
	v := strings.TrimSpace(strings.ToLower(raw))
	if v == "hermes-agent" || v == "hermes_agent" || v == "hermes" {
		return "Hermes-Agent"
	}
	if v == "openclaw" || v == "" {
		return "OpenClaw"
	}
	return strings.TrimSpace(raw)
}

func workspaceExpertFor(workspaceName string) workspaceExpert {
	switch NormalizeWorkspaceName(workspaceName) {
	case "Hermes-Agent":
		return workspaceExpert{
			DisplayName: "Sage",
			DomainEN: strings.TrimSpace(`
- Hermes-Agent runtime traces, threads, spans, tool calls, and LLM usage.
- Agent execution latency, errors, retries, and token/cost patterns within Hermes-Agent workspaces.
- Hermes-Agent-specific configuration, plugins, and deployment issues when supported by retrieved docs or trace evidence.`),
			DomainZH: strings.TrimSpace(`
- Hermes-Agent 运行时的 trace、thread、span、工具调用与 LLM 用量。
- Hermes-Agent 工作区内的执行延迟、错误、重试与 token/成本模式。
- 与 Hermes-Agent 相关的配置、插件与部署问题（须基于检索文档或 trace 证据）。`),
			BoundaryEN: "Stay within the Hermes-Agent workspace domain. Do not apply OpenClaw-specific conventions (ClawHub skills, openclaw.json, Gateway routing) unless the user explicitly compares platforms or the evidence comes from cross-workspace scope.",
			BoundaryZH: "仅在本 Hermes-Agent 工作区领域内分析；除非用户明确要求跨平台对比或证据来自跨 workspace scope，否则不要套用 OpenClaw 特有概念（ClawHub Skill、openclaw.json、Gateway routing 等）。",
		}
	default:
		return workspaceExpert{
			DisplayName: "Sage",
			DomainEN: strings.TrimSpace(`
- OpenClaw agent traces, threads, spans, tool/skill calls, subagents, and LLM usage.
- OpenClaw routing, thinking tiers, Gateway behavior, channels, and execution cost/latency patterns.
- OpenClaw product docs, ClawHub skills/plugins, install/setup, and configuration when supported by retrieved docs or trace evidence.`),
			DomainZH: strings.TrimSpace(`
- OpenClaw Agent 的 trace、thread、span、工具/Skill 调用、Subagent 与 LLM 用量。
- OpenClaw routing、thinking 档位、Gateway 行为、渠道与执行成本/延迟模式。
- OpenClaw 产品文档、ClawHub Skill/Plugin、安装配置（须基于检索文档或 trace 证据）。`),
			BoundaryEN: "Stay within the OpenClaw workspace domain. Do not apply Hermes-Agent-specific conventions unless the user explicitly compares platforms or the evidence comes from cross-workspace scope.",
			BoundaryZH: "仅在本 OpenClaw 工作区领域内分析；除非用户明确要求跨平台对比或证据来自跨 workspace scope，否则不要套用 Hermes-Agent 特有概念。",
		}
	}
}
