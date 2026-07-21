package playbook

import (
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/rules"
)

func scopeLabel(card feature.TraceCard, locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	switch card.ScopeType {
	case "thread":
		if zh {
			return "本会话"
		}
		return "This conversation"
	case "agent":
		if zh {
			return "该 Agent"
		}
		return "This agent"
	default:
		if zh {
			return "该 Trace"
		}
		return "This trace"
	}
}

func buildProblem(pre rules.PreRecommendation, snap feature.Snapshot, ev EvidencePack, card feature.TraceCard, locale string) ProblemStatement {
	fr := BuildFraming(pre, snap, ev, card, locale)
	if h := businessHeadlineForEvidence(ev, locale); h != "" {
		fr.Headline = h
		if ev.RecommendedSkillSlug != "" {
			fr.PrimaryLever = "skill"
		}
	}
	ps := ProblemStatement{
		Headline:        fr.Headline,
		Symptoms:        fr.Symptoms,
		RootCause:       pre.Rationale,
		EvidenceRefs:    pre.EvidenceRefs,
		Severity:        severityForRule(pre.RuleID, snap),
		EvidenceSummary: fr.TechnicalDetail,
		TechnicalDetail: fr.TechnicalDetail,
	}
	if ps.Headline == "" {
		ps.Headline = pre.Title
	}
	return ps
}

func buildStrategy(pre rules.PreRecommendation, ev EvidencePack, card feature.TraceCard, snap feature.Snapshot, locale string) OptimizationStrategy {
	fr := BuildFraming(pre, snap, ev, card, locale)
	st := OptimizationStrategy{
		Summary:      fr.StrategySummary,
		Directions:   fr.Directions,
		Rationale:    pre.Rationale,
		PrimaryLever: fr.PrimaryLever,
	}
	if ev.BusinessPattern != "" {
		st.PrimaryLever = "skill"
		if zh := locale == "zh-CN" || locale == "zh"; zh {
			st.Directions = append([]string{"Skill：安装场景专用能力", "Prompt：写入任务 SOP"}, st.Directions...)
		} else {
			st.Directions = append([]string{"Skill: install scenario skill", "Prompt: add task SOP"}, st.Directions...)
		}
	}
	if pre.RuleID == "RuleModelOverkill" {
		zh := locale == "zh-CN" || locale == "zh"
		if zh {
			st.Tradeoffs = []string{"复杂推理任务仍应使用原模型"}
		} else {
			st.Tradeoffs = []string{"Complex reasoning tasks should still use the original model"}
		}
	}
	return st
}

func buildSteps(pre rules.PreRecommendation, snap feature.Snapshot, ev EvidencePack, card feature.TraceCard, locale string) []OptimizationStep {
	zh := locale == "zh-CN" || locale == "zh"
	traceID := ev.TraceID
	steps := []OptimizationStep{}

	addEvidence := func(order int) {
		label, title, desc := "View evidence", "Review evidence spans", "Inspect spans that triggered this recommendation"
		if zh {
			label, title, desc = "查看证据", "查看证据 Span", "查看触发此建议的 span 证据"
		}
		steps = append(steps, OptimizationStep{
			StepID: fmt.Sprintf("step_%d", order), Order: order, Title: title, Description: desc,
			RiskTier: "read_only", ActionLabel: label, ActionID: fmt.Sprintf("step_%d_open_evidence", order),
			Operation: OperationSpec{
				Kind: "navigate", Target: "trace span",
				NavigateRoute: "/traces", NavigateParams: map[string]any{"trace_id": traceID},
			},
		})
	}


	switch pre.RuleID {
	case "RuleHighTokenUsage", "RuleRepeatedToolCalls":
		order := 1
		addEvidence(order)
		order++
		if ev.Platform == "openclaw" && (ev.ThinkingLevel == "high" || ev.ThinkingLevel == "xhigh" || ev.ThinkingLevel == "") {
			after := `{
  "routing": {
    "default": { "thinking": "minimal", "fast": true },
    "overrides": [{ "match": "complex_reasoning", "thinking": "high" }]
  }
}`
			before := `"thinking": "high"`
			if ev.ThinkingLevel != "" {
				before = fmt.Sprintf(`"thinking": "%s"`, ev.ThinkingLevel)
			}
			title, desc, label := "Lower thinking tier", "Reduce OpenClaw routing thinking for simple tasks", "Copy config"
			if zh {
				title, desc, label = "降低 thinking 档位", "简单任务降低 OpenClaw routing thinking 档位", "复制配置"
			}
			steps = append(steps, OptimizationStep{
				StepID: fmt.Sprintf("step_%d", order), Order: order, Title: title, Description: desc,
				RiskTier: "low", ActionLabel: label, ActionID: fmt.Sprintf("step_%d_copy_config", order),
				Lever: "config",
				Operation: OperationSpec{
					Kind: "edit_config", Target: "OpenClaw routing", TargetFile: openClawConfigPath,
					Before: before, After: after, CopyPayload: after,
				},
				ExpectedDelta: StepEffect{Explanation: "Lower thinking reduces LLM token usage"},
			})
			order++
		}
		promptAfter := workflowPromptPatch(zh, "explore")
		title, desc, label := "Add task workflow rules (Prompt)", "Plan before acting; batch fetches; no redundant exploration", "Copy prompt patch"
		if zh {
			title, desc, label = "写入任务流程规则（Prompt）", "先规划所需信息，再批量获取，禁止重复探索", "复制 Prompt 补丁"
		}
		steps = append(steps, OptimizationStep{
			StepID: fmt.Sprintf("step_%d", order), Order: order, Title: title, Description: desc,
			RiskTier: "low", ActionLabel: label, ActionID: fmt.Sprintf("step_%d_copy_prompt", order),
			Lever: "prompt",
			Operation: OperationSpec{
				Kind: "edit_prompt", Target: "Agent system prompt", TargetFile: agentPromptPath(ev.AgentID),
				After: promptAfter, CopyPayload: promptAfter,
			},
			ExpectedDelta: StepEffect{Explanation: "Reduce redundant exploration round-trips"},
		})
	case "RuleModelOverkill":
		yaml := "# Suggested routing\nsimple_tasks:\n  model: gpt-4o-mini\ncomplex_tasks:\n  model: (keep current)\n"
		title, label := "Download routing draft", "Copy routing YAML"
		if zh {
			title, label = "复制路由配置草稿", "复制 YAML"
		}
		steps = append(steps, OptimizationStep{
			StepID: "step_1", Order: 1, Title: title, Description: pre.Rationale,
			RiskTier: "low", ActionLabel: label, ActionID: "step_1_copy_routing",
			Operation: OperationSpec{
				Kind: "edit_config", Target: "Model routing", TargetFile: openClawConfigPath,
				After: yaml, CopyPayload: yaml,
			},
		})
	case "RuleExecLoop":
		order := 1
		addEvidence(order)
		order++
		promptAfter := execGuardPromptPatch(zh)
		title, desc, label := "Set retry caps (Prompt)", "Stop after failures; avoid command retry loops", "Copy prompt patch"
		if zh {
			title, desc, label = "设定尝试上限（Prompt）", "失败后停止并向用户说明，避免命令重试循环", "复制 Prompt 补丁"
		}
		steps = append(steps, OptimizationStep{
			StepID: fmt.Sprintf("step_%d", order), Order: order, Title: title, Description: desc,
			RiskTier: "low", ActionLabel: label, ActionID: fmt.Sprintf("step_%d_copy_prompt", order),
			Lever: "prompt",
			Operation: OperationSpec{
				Kind: "edit_prompt", Target: "Agent system prompt", TargetFile: agentPromptPath(ev.AgentID),
				After: promptAfter, CopyPayload: promptAfter,
			},
		})
	case "RuleSecurityRisk":
		order := 1
		addEvidence(order)
		order++
		policy := `deny_paths:
  - "~/.ssh/**"
  - "**/.env"
  - "**/credentials*"
  - "**/id_rsa*"`
		title, label := "Add sensitive path denylist", "Copy policy draft"
		if zh {
			title, label = "添加敏感路径 denylist", "复制策略草稿"
		}
		steps = append(steps, OptimizationStep{
			StepID: fmt.Sprintf("step_%d", order), Order: order, Title: title,
			RiskTier: "medium", ActionLabel: label, ActionID: fmt.Sprintf("step_%d_copy_policy", order),
			Operation: OperationSpec{
				Kind: "prefill_policy", Target: "Hootrix interceptor policy",
				After: policy, CopyPayload: policy,
			},
		})
		order++
		allowJSON := `{
  "plugins": {
    "allow": ["openclaw-hootrix-trace"]
  }
}`
		title2, label2 := "Verify plugins allowlist", "Copy allowlist"
		if zh {
			title2, label2 = "确认 plugins 白名单", "复制白名单"
		}
		steps = append(steps, OptimizationStep{
			StepID: fmt.Sprintf("step_%d", order), Order: order, Title: title2,
			RiskTier: "low", ActionLabel: label2, ActionID: fmt.Sprintf("step_%d_copy_allowlist", order),
			Operation: OperationSpec{
				Kind: "edit_config", Target: "OpenClaw plugins", TargetFile: openClawConfigPath,
				After: allowJSON, CopyPayload: allowJSON,
			},
		})

	case "RuleErrors":
		order := 1
		if ev.FailedSpanID != "" {
			addEvidence(order)
			order++
		}
		promptAfter := `## Error handling
- Max 2 retries per failed tool call.
- Classify errors: transient (retry once) vs permanent (stop and report).
- Never loop on the same failing action.`
		title, label := "Cap retries in prompt", "Copy prompt patch"
		if zh {
			title, label = "限制重试次数", "复制补丁"
			promptAfter = `## 错误处理
- 每个失败 tool 最多重试 2 次。
- 区分临时错误（可重试一次）与永久错误（停止并报告）。
- 禁止对同一失败操作无限循环。`
		}
		steps = append(steps, OptimizationStep{
			StepID: fmt.Sprintf("step_%d", order), Order: order, Title: title,
			RiskTier: "low", ActionLabel: label, ActionID: fmt.Sprintf("step_%d_copy_prompt", order),
			Operation: OperationSpec{
				Kind: "edit_prompt", Target: "Agent system prompt", TargetFile: agentPromptPath(ev.AgentID),
				After: promptAfter, CopyPayload: promptAfter,
			},
		})
	case "RuleSkillLoopEmptyTurn":
		order := 1
		addEvidence(order)
		order++
		promptAfter := `## History strategy
- Keep last 6 turns in full; summarize older history as bullet points (≤500 tokens).
- Stop agent loop when the same input repeats.
- Compact context before each LLM call when history exceeds 8k tokens.`
		title, label := "Trim history strategy", "Copy prompt patch"
		if zh {
			title, label = "裁剪 history 策略", "复制补丁"
			promptAfter = `## History 策略
- 保留最近 6 轮完整对话；更早历史压缩为 bullet（≤500 tokens）。
- 检测到相同 input 重复时终止 agent loop。
- history 超过 8k tokens 时在每次 LLM 调用前压缩。`
		}
		steps = append(steps, OptimizationStep{
			StepID: fmt.Sprintf("step_%d", order), Order: order, Title: title,
			RiskTier: "low", ActionLabel: label, ActionID: fmt.Sprintf("step_%d_copy_prompt", order),
			Operation: OperationSpec{
				Kind: "edit_prompt", Target: "Agent system prompt", TargetFile: agentPromptPath(ev.AgentID),
				After: promptAfter, CopyPayload: promptAfter,
			},
		})
	default:
		patch := fmt.Sprintf("## Suggested change\nApply optimization for rule %s.\n", pre.RuleID)
		if len(pre.Actions) > 0 {
			if c, ok := pre.Actions[0].Payload["content"].(string); ok && c != "" {
				patch = c
			}
		}
		label := "Copy patch"
		if zh {
			label = "复制补丁"
		}
		steps = append(steps, OptimizationStep{
			StepID: "step_1", Order: 1, Title: pre.Title,
			RiskTier: "low", ActionLabel: label, ActionID: "step_1_copy_patch",
			Operation: OperationSpec{Kind: "edit_prompt", After: patch, CopyPayload: patch},
		})
	}

	_ = card
	return mergeRegistrySteps(steps, pre.RuleID, ev.Platform, locale, ev)
}

func severityForRule(ruleID string, snap feature.Snapshot) string {
	switch ruleID {
	case "RuleSecurityRisk":
		return "critical"
	case "RuleHighTokenUsage":
		if snap.TotalTokens >= 100000 {
			return "critical"
		}
		return "high"
	case "RuleExecLoop", "RuleErrors", "RuleSkillOveruse":
		return "high"
	case "RuleContextBloat":
		return "high"
	case "RuleSkillRecommended":
		return "medium"
	case "RuleModelOverkill", "RuleRepeatedToolCalls", "RuleToolAbuse":
		return "medium"
	default:
		return "medium"
	}
}

func evidenceSummary(pre rules.PreRecommendation, snap feature.Snapshot, ev EvidencePack) string {
	parts := []string{}
	if snap.TotalTokens > 0 {
		parts = append(parts, fmt.Sprintf("%s tokens", formatInt(snap.TotalTokens)))
	}
	if ev.TopRepeatedTool != "" && ev.TopRepeatedCount > 0 {
		parts = append(parts, fmt.Sprintf("%s×%d", ev.TopRepeatedTool, ev.TopRepeatedCount))
	}
	if ev.ThinkingLevel != "" {
		parts = append(parts, "thinking="+ev.ThinkingLevel)
	}
	if ev.LoopAlerts > 0 {
		parts = append(parts, fmt.Sprintf("loop_alerts=%d", ev.LoopAlerts))
	}
	if ev.BloatSpanName != "" {
		parts = append(parts, fmt.Sprintf("bloat=%s@%.0f%%", ev.BloatSpanName, ev.BloatSpanSharePct))
	}
	if ev.TopSkill != "" && ev.TopSkillCount > 0 {
		parts = append(parts, fmt.Sprintf("%s×%d", ev.TopSkill, ev.TopSkillCount))
	}
	if ev.RecommendedSkillSlug != "" {
		parts = append(parts, "skill="+ev.RecommendedSkillSlug)
	}
	if len(ev.SecurityFlags) > 0 {
		parts = append(parts, strings.Join(ev.SecurityFlags, ","))
	}
	if len(parts) == 0 {
		return pre.RuleID
	}
	return strings.Join(parts, " · ")
}

func workflowPromptPatch(zh bool, _ string) string {
	if zh {
		return `## 任务流程
- 先规划：列出完成任务所需的信息与步骤，再开始执行。
- 批量获取：需要多个资源时一次性获取，禁止逐步试探。
- 禁止重复：结果未变时不要重复相同探索步骤；缓存结论供后续轮次引用。`
	}
	return `## Task workflow
- Plan first: list information and steps needed before acting.
- Batch fetches: gather multiple resources in one pass, not step-by-step probing.
- No repeats: when output is unchanged, do not repeat the same exploration; cache conclusions.`
}

func execGuardPromptPatch(zh bool) string {
	if zh {
		return `## 尝试与停止
- 同一操作失败 2 次后，向用户说明原因并停止，不要无限重试。
- 禁止在同一轮对话中重复执行相同命令。
- 输出未变时，直接引用已有结果而非再次执行。`
	}
	return `## Retry and stop
- After 2 failures on the same action, explain to the user and stop — no infinite retries.
- Never repeat the same command twice in one turn.
- When output is unchanged, reuse prior results instead of re-running.`
}

func formatInt(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, byte(c))
	}
	return string(out)
}

// StepsToActions converts playbook steps to executable rules.Action list.
func StepsToActions(steps []OptimizationStep, traceID string, locale string) []rules.Action {
	zh := locale == "zh-CN" || locale == "zh"
	var out []rules.Action
	for _, st := range steps {
		kind := st.Operation.Kind
		if kind == "navigate" {
			kind = "navigate"
		} else if st.Operation.Kind == "install_skill" || st.Operation.Kind == "install_plugin" || st.Operation.CopyPayload != "" {
			kind = "copy_step_patch"
		}
		labelZH, labelEN := st.ActionLabel, st.ActionLabel
		if !zh {
			labelEN = st.ActionLabel
		}
		payload := map[string]any{
			"step_id": st.StepID, "title": st.Title,
			"target_file": st.Operation.TargetFile,
			"content":     st.Operation.CopyPayload,
			"trace_id":    traceID,
		}
		if route := strings.TrimSpace(st.Operation.NavigateRoute); route != "" {
			payload["route"] = route
		}
		if st.Operation.NavigateParams != nil {
			for k, v := range st.Operation.NavigateParams {
				payload[k] = v
			}
		}
		out = append(out, rules.Action{
			ActionID: st.ActionID, Kind: kind,
			LabelZH: labelZH, LabelEN: labelEN,
			RiskTier: st.RiskTier, Payload: payload,
			Preview: st.Description,
		})
	}
	return out
}
