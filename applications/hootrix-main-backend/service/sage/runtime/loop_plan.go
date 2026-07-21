package runtime

import (
	"context"
	"fmt"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/turn"
)

const maxPlanRevisions = 2

func (a *Agent) createAgentPlan(
	ctx context.Context,
	chatCtx turn.Context,
	userMsg string,
	execPlan turn.ExecutionPlan,
	onUsage func(llm.UsageMeta),
) (loop.AgentPlan, error) {
	if turn.IsReportMode(execPlan) {
		return a.createReportAgentPlan(ctx, chatCtx, userMsg, onUsage)
	}
	if a == nil || a.llm == nil || !a.llmWouldRun(chatCtx.ModelProfileID) {
		return loop.AgentPlan{}, fmt.Errorf("llm unavailable")
	}
	msgs := []map[string]string{
		{"role": "system", "content": agentPlanSystemPrompt(chatCtx.Locale, chatCtx.Scoped())},
		{"role": "user", "content": userMsg},
	}
	raw, usage, err := a.llm.Complete(ctx, chatCtx.ModelProfileID, msgs, 512, 0.2)
	if onUsage != nil && usage.Billable() {
		onUsage(usage)
	}
	if err != nil {
		return loop.AgentPlan{}, err
	}
	plan, err := loop.ParseAgentPlanJSON(raw)
	if err != nil {
		return loop.AgentPlan{}, err
	}
	plan.FormattedBlock = loop.FormatPlanBlock(plan, chatCtx.Locale)
	return plan, nil
}

func (a *Agent) createReportAgentPlan(
	ctx context.Context,
	chatCtx turn.Context,
	userMsg string,
	onUsage func(llm.UsageMeta),
) (loop.AgentPlan, error) {
	if a == nil || a.llm == nil || !a.llmWouldRun(chatCtx.ModelProfileID) {
		return loop.AgentPlan{}, fmt.Errorf("llm unavailable")
	}
	msgs := []map[string]string{
		{"role": "system", "content": reportPlanSystemPrompt(chatCtx.Locale, chatCtx.Scoped())},
		{"role": "user", "content": userMsg},
	}
	raw, usage, err := a.llm.Complete(ctx, chatCtx.ModelProfileID, msgs, 512, 0.2)
	if onUsage != nil && usage.Billable() {
		onUsage(usage)
	}
	if err != nil {
		return loop.AgentPlan{}, err
	}
	plan, err := loop.ParseAgentPlanJSON(raw)
	if err != nil {
		return loop.AgentPlan{}, err
	}
	plan.FormattedBlock = loop.FormatPlanBlock(plan, chatCtx.Locale)
	return plan, nil
}

func reportPlanSystemPrompt(locale string, scoped bool) string {
	scopeHint := "The user is in workspace-wide mode."
	if scoped {
		scopeHint = "The user is scoped to a trace/thread — produce a deep optimization report."
	}
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return fmt.Sprintf(`你是 Sage 的 Deep Planner（报告模式）。根据用户问题制定调查与深度分析计划，不要直接写最终报告。
%s
输出 JSON：
{"goal":"一句话报告目标","steps":[{"id":1,"description":"步骤描述","tool_hint":"可选工具名"}]}
规则：
- goal 如「产出 Trace 优化报告」「定位根因并给出可执行建议」
- 4–6 步：先按需收集证据（get_error_summary / read_span / scan / search / search_skills），倒数第二步调用 run_deep_analysis，最后一步「生成报告」（tool_hint 留空）
- tool_hint 仅用真实工具名；run_deep_analysis 必须在 scoped trace/thread 上调用一次
- 不要跳过调查直接写结论`, scopeHint)
	}
	return fmt.Sprintf(`You are Sage's Deep Planner (report mode). Produce an investigation + deep analysis plan — do not write the final report yet.
%s
Reply with JSON only:
{"goal":"one-line report goal","steps":[{"id":1,"description":"step","tool_hint":"optional tool"}]}
Rules:
- goal e.g. "Produce trace optimization report" or "Find root cause with actionable recommendations"
- 4–6 steps: gather evidence first (get_error_summary, read_span, scan, search, search_skills as needed), penultimate step must call run_deep_analysis, final step "Generate report" (empty tool_hint)
- tool_hint must be real tool names; run_deep_analysis must run once on scoped trace/thread
- do not skip investigation and jump to conclusions`, scopeHint)
}

func agentPlanSystemPrompt(locale string, scoped bool) string {
	scopeHint := "The user is in workspace-wide mode (no scoped trace)."
	if scoped {
		scopeHint = "The user is scoped to a trace/thread; prefer trace tools (scan, read_span, get_error_summary) before workspace trends."
	}
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return fmt.Sprintf(`你是 Sage 的 Planner。根据用户问题制定执行计划，不要回答问题本身。
%s
输出 JSON：
{"goal":"一句话目标","steps":[{"id":1,"description":"步骤描述","tool_hint":"可选工具名"}]}
规则：
- goal 简洁（如「定位 Root Cause」「对比 Top Trace 成本」）
- steps 3–5 步，最后一步通常是「输出结论/建议」（tool_hint 留空）
- tool_hint 仅用已存在工具名：get_error_summary, read_span, scan, search, get_trace_card, search_knowledge, search_skills, get_top_traces 等
- 纯产品安装/文档问题可省略 trace 工具步骤`, scopeHint)
	}
	return fmt.Sprintf(`You are Sage's Planner. Produce an execution plan for the user question — do not answer it yet.
%s
Reply with JSON only:
{"goal":"one-line goal","steps":[{"id":1,"description":"step","tool_hint":"optional tool"}]}
Rules:
- keep goal concise (e.g. "Locate root cause", "Compare top trace costs")
- 3–5 steps; final step is usually "Write conclusion/recommendations" (empty tool_hint)
- tool_hint must be real tool names: get_error_summary, read_span, scan, search, get_trace_card, search_knowledge, search_skills, get_top_traces, etc.
- product install/doc questions may skip trace tool steps`, scopeHint)
}

func (s *loopState) setAgentPlan(plan loop.AgentPlan) {
	if s == nil {
		return
	}
	s.agentPlan = plan
}

func (s *loopState) evaluateAgentPlan(
	turnResult llm.ChatTurn,
	afterTools bool,
	locale string,
) (loop.AgentPlan, loop.PlanEvaluation) {
	plan := s.agentPlan
	if plan.Goal == "" || len(plan.Steps) == 0 {
		return plan, loop.PlanEvaluation{}
	}

	if afterTools && len(turnResult.ToolCalls) > 0 {
		idx := plan.ActiveStep()
		if idx >= 0 {
			plan.MarkStepRunning(idx)
			plan.MarkStepDone(idx)
		}
		s.agentPlan = plan
		return plan, loop.PlanEvaluation{Reason: "tools executed"}
	}

	content := turnResult.Content
	if loop.LooksLikeConclusion(content) && (plan.AllDataStepsDone() || plan.ActiveStep() == len(plan.Steps)-1) {
		if idx := plan.ActiveStep(); idx >= 0 {
			plan.MarkStepDone(idx)
		}
		s.agentPlan = plan
		return plan, loop.PlanEvaluation{GoalMet: true, Reason: "conclusion present"}
	}

	if !afterTools && content != "" && !loop.LooksLikeConclusion(content) {
		idx := plan.ActiveStep()
		if idx >= 0 && idx < len(plan.Steps)-1 {
			last := plan.Steps[len(plan.Steps)-1]
			lower := last.Description
			if containsAny(lower, "结论", "conclusion", "recommendation", "建议") {
				return plan, loop.PlanEvaluation{
					NeedReplan: true,
					Reason:     replanReason(locale, "missing_tools"),
				}
			}
		}
	}

	return plan, loop.PlanEvaluation{}
}

func containsAny(s string, parts ...string) bool {
	for _, p := range parts {
		if p != "" && len(s) >= len(p) {
			for i := 0; i+len(p) <= len(s); i++ {
				if s[i:i+len(p)] == p {
					return true
				}
			}
		}
	}
	return false
}

func replanReason(locale, key string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if key == "missing_tools" {
		if zh {
			return "尚未完成数据收集步骤，需继续调用工具"
		}
		return "Data-gathering steps incomplete; continue with tools"
	}
	return key
}

func (a *Agent) replanAgentPlan(
	ctx context.Context,
	chatCtx turn.Context,
	userMsg string,
	plan loop.AgentPlan,
	eval loop.PlanEvaluation,
	onUsage func(llm.UsageMeta),
) (loop.AgentPlan, error) {
	if a == nil || a.llm == nil || !a.llmWouldRun(chatCtx.ModelProfileID) {
		return plan, fmt.Errorf("llm unavailable")
	}
	if plan.Revision >= maxPlanRevisions {
		return plan, fmt.Errorf("max revisions reached")
	}
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
	sys := "Revise the agent plan as JSON with the same schema."
	if zh {
		sys = "根据评估结果修订执行计划，输出相同 JSON schema。"
	}
	user := fmt.Sprintf("Question: %s\nEvaluation: %s\nCurrent plan:\n%s", userMsg, eval.Reason, loop.FormatPlanBlock(plan, chatCtx.Locale))
	raw, usage, err := a.llm.Complete(ctx, chatCtx.ModelProfileID, []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": user},
	}, 512, 0.2)
	if onUsage != nil && usage.Billable() {
		onUsage(usage)
	}
	if err != nil {
		return plan, err
	}
	revised, err := loop.ParseAgentPlanJSON(raw)
	if err != nil {
		return plan, err
	}
	revised.Revision = plan.Revision + 1
	revised.FormattedBlock = loop.FormatPlanBlock(revised, chatCtx.Locale)
	return revised, nil
}
