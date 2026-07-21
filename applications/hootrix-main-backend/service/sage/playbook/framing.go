package playbook

import (
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/rules"
)

// UserFraming translates L1 trace signals into user-facing problem + lever language.
type UserFraming struct {
	Headline        string
	Symptoms        []string
	TechnicalDetail string
	PrimaryLever    string // prompt | config | skill | workflow | security
	StrategySummary string
	Directions      []string
}

// BuildFraming maps a rule hit to business-language framing.
func BuildFraming(pre rules.PreRecommendation, snap feature.Snapshot, ev EvidencePack, card feature.TraceCard, locale string) UserFraming {
	zh := locale == "zh-CN" || locale == "zh"
	sl := scopeLabel(card, locale)
	td := technicalDetail(pre, snap, ev)
	tm := threadMetricsFromPre(pre)

	switch pre.RuleID {
	case "RuleHighTokenUsage":
		if zh {
			return UserFraming{
				Headline:        fmt.Sprintf("%s单次任务 token 消耗偏高（约 $%.2f），上下文体积过大", sl, ev.CostUSD),
				Symptoms:        userSymptomsHighCost(zh, snap.DurationMs, ev.CostUSD),
				TechnicalDetail: td,
				PrimaryLever:    pickTokenLever(ev),
				StrategySummary: "通过 Prompt 压缩上下文、Config 调整模型档位，降低单次任务成本。",
				Directions:      leverDirections(zh, pickTokenLever(ev), ev.ThinkingLevel),
			}
		}
		return UserFraming{
			Headline:        fmt.Sprintf("%s task used excessive tokens (~$%.2f); context is too large", sl, ev.CostUSD),
			Symptoms:        userSymptomsHighCost(zh, snap.DurationMs, ev.CostUSD),
			TechnicalDetail: td,
			PrimaryLever:    pickTokenLever(ev),
			StrategySummary: "Trim context via Prompt patches and tune model routing in Config.",
			Directions:      leverDirections(zh, pickTokenLever(ev), ev.ThinkingLevel),
		}

	case "RuleRepeatedToolCalls":
		skill := ev.RecommendedSkillTitle
		if skill == "" {
			skill = ev.RecommendedSkillSlug
		}
		if skill != "" {
			if zh {
				return UserFraming{
					Headline:        fmt.Sprintf("%s任务探索路径低效，适合用专用 Skill 收敛流程", sl),
					Symptoms:        []string{"同类信息被多次获取", "任务完成前的无效往返偏多"},
					TechnicalDetail: td,
					PrimaryLever:    "skill",
					StrategySummary: fmt.Sprintf("安装 %s Skill，并在 Prompt 中规定「先规划、再批量执行」的任务流程。", skill),
					Directions:      []string{"Skill：安装专用能力，替代通用 tool 试探", "Prompt：写入任务 SOP，禁止重复探索"},
				}
			}
			return UserFraming{
				Headline:        fmt.Sprintf("%s task explores inefficiently; a dedicated Skill can streamline it", sl),
				Symptoms:        []string{"Same information fetched multiple times", "Too many round-trips before completion"},
				TechnicalDetail: td,
				PrimaryLever:    "skill",
				StrategySummary: fmt.Sprintf("Install the %s skill and add a task SOP in Prompt.", skill),
				Directions:      []string{"Skill: install dedicated capability", "Prompt: plan-then-batch workflow"},
			}
		}
		if zh {
			return UserFraming{
				Headline:        fmt.Sprintf("%s Agent 重复探索相同信息，任务推进缓慢", sl),
				Symptoms:        []string{"等待时间偏长", "同类操作反复出现"},
				TechnicalDetail: td,
				PrimaryLever:    "prompt",
				StrategySummary: "在 Agent Prompt 中写入探索策略：先规划所需信息，再批量获取，禁止重复试探。",
				Directions:      []string{"Prompt：添加「先规划、再执行」任务流程", "Config：必要时降低 thinking 档位"},
			}
		}
		return UserFraming{
			Headline:        fmt.Sprintf("%s agent repeats the same exploration steps", sl),
			Symptoms:        []string{"Long wait time", "Redundant exploration patterns"},
			TechnicalDetail: td,
			PrimaryLever:    "prompt",
			StrategySummary: "Add a plan-then-batch workflow section to the agent Prompt.",
			Directions:      []string{"Prompt: plan-then-batch workflow", "Config: lower thinking tier if needed"},
		}

	case "RuleExecLoop":
		if zh {
			return UserFraming{
				Headline:        fmt.Sprintf("%s Agent 陷入「试命令」循环，任务未有效推进", sl),
				Symptoms:        []string{"响应时间异常拉长", "输出内容重复、缺少进展"},
				TechnicalDetail: td,
				PrimaryLever:    "prompt",
				StrategySummary: "在 Prompt 中设定尝试上限与停止条件；在 Config 中限制 tool 轮次。",
				Directions:      []string{"Prompt：失败 2 次后停止并向用户说明", "Config：设置 max_tool_rounds 上限"},
			}
		}
		return UserFraming{
			Headline:        fmt.Sprintf("%s agent is stuck retrying commands without progress", sl),
			Symptoms:        []string{"Abnormally long response", "Repeated output without progress"},
			TechnicalDetail: td,
			PrimaryLever:    "prompt",
			StrategySummary: "Set retry caps in Prompt and max tool rounds in Config.",
			Directions:      []string{"Prompt: stop after 2 failures and explain", "Config: cap max_tool_rounds"},
		}

	case "RuleModelOverkill":
		if zh {
			return UserFraming{
				Headline:        "简单任务使用了高成本模型或高档位",
				Symptoms:        []string{"任务复杂度与模型成本不匹配"},
				TechnicalDetail: td,
				PrimaryLever:    "config",
				StrategySummary: "在 openclaw.json 中为简单任务路由到更小模型，降低 thinking 档位。",
				Directions:      []string{"Config：简单任务路由到 mini 模型", "Config：非推理任务使用 minimal thinking"},
			}
		}
		return UserFraming{
			Headline:        "Simple task routed to an expensive model or high thinking tier",
			Symptoms:        []string{"Task complexity does not match model cost"},
			TechnicalDetail: td,
			PrimaryLever:    "config",
			StrategySummary: "Route simple tasks to a smaller model in openclaw.json.",
			Directions:      []string{"Config: route simple tasks to mini model", "Config: minimal thinking for non-reasoning tasks"},
		}

	case "RuleSecurityRisk":
		if zh {
			return UserFraming{
				Headline:        "Agent 访问了敏感路径，存在数据泄露风险",
				Symptoms:        []string{"涉及凭证、密钥或私有配置路径"},
				TechnicalDetail: td,
				PrimaryLever:    "security",
				StrategySummary: "添加敏感路径拦截策略，并确认 plugins 白名单。",
				Directions:      []string{"Security：添加 denylist 策略", "Config：确认 plugins.allow 白名单"},
			}
		}
		return UserFraming{
			Headline:        "Agent accessed sensitive paths; data exfiltration risk",
			Symptoms:        []string{"Credentials, keys, or private config paths touched"},
			TechnicalDetail: td,
			PrimaryLever:    "security",
			StrategySummary: "Add sensitive path denylist and verify plugin allowlist.",
			Directions:      []string{"Security: add path denylist", "Config: verify plugins.allow"},
		}

	case "RuleErrors":
		if zh {
			return UserFraming{
				Headline:        fmt.Sprintf("任务执行出现 %d 处错误，存在无效重试", snap.ErrorSpanCount),
				Symptoms:        userSymptomsErrors(zh, ev.FailedError),
				TechnicalDetail: td,
				PrimaryLever:    "prompt",
				StrategySummary: "在 Prompt 中区分可重试与不可重试错误，限制重试次数。",
				Directions:      []string{"Prompt：错误分类与重试上限", "Workflow：失败后向用户报告而非无限循环"},
			}
		}
		return UserFraming{
			Headline:        fmt.Sprintf("%d errors during task execution; futile retries likely", snap.ErrorSpanCount),
			Symptoms:        userSymptomsErrors(zh, ev.FailedError),
			TechnicalDetail: td,
			PrimaryLever:    "prompt",
			StrategySummary: "Classify transient vs permanent errors in Prompt; cap retries.",
			Directions:      []string{"Prompt: error classification and retry cap", "Workflow: report to user instead of looping"},
		}

	case "RuleSkillLoopEmptyTurn":
		if zh {
			return UserFraming{
				Headline:        "对话历史膨胀或重复，Agent 在空转",
				Symptoms:        []string{"多轮对话后响应变慢", "相同输入反复出现"},
				TechnicalDetail: td,
				PrimaryLever:    "prompt",
				StrategySummary: "在 Prompt 中设定 history 裁剪与 compaction 策略。",
				Directions:      []string{"Prompt：保留最近 N 轮，旧历史压缩为摘要", "Prompt：相同输入重复时终止 loop"},
			}
		}
		return UserFraming{
			Headline:        "Conversation history bloat or duplication; agent spinning",
			Symptoms:        []string{"Slower responses after many turns", "Same user input repeated"},
			TechnicalDetail: td,
			PrimaryLever:    "prompt",
			StrategySummary: "Set history trim and compaction rules in Prompt.",
			Directions:      []string{"Prompt: keep last N turns, summarize older history", "Prompt: stop loop on duplicate input"},
		}

	case "RuleToolAbuse":
		if zh {
			return UserFraming{
				Headline:        "单次任务 tool 调用过多，流程可能过于碎片化",
				Symptoms:        []string{"步骤过多导致等待时间长"},
				TechnicalDetail: td,
				PrimaryLever:    "workflow",
				StrategySummary: "将多步试探合并为结构化任务流程，写入 Prompt。",
				Directions:      []string{"Workflow：定义分阶段任务流程", "Prompt：每阶段完成后才进入下一阶段"},
			}
		}
		return UserFraming{
			Headline:        "Too many tool calls in one task; workflow may be fragmented",
			Symptoms:        []string{"Excessive steps increase wait time"},
			TechnicalDetail: td,
			PrimaryLever:    "workflow",
			StrategySummary: "Consolidate exploration into a structured workflow in Prompt.",
			Directions:      []string{"Workflow: define phased task flow", "Prompt: complete each phase before next"},
		}

	case "RuleContextBloat":
		if zh {
			return UserFraming{
				Headline:        "某类上下文回传体积过大，挤占了有效 token 预算",
				Symptoms:        []string{"单次回复变慢", "成本偏高但产出未同比增加"},
				TechnicalDetail: td,
				PrimaryLever:    "prompt",
				StrategySummary: "在 Prompt 中限制大体积输出的摘要策略，禁止重复注入 history。",
				Directions:      []string{"Prompt：超过阈值只保留摘要 + 关键字段", "Prompt：禁止完整输出重复进入 history"},
			}
		}
		return UserFraming{
			Headline:        "One context source dominates token budget",
			Symptoms:        []string{"Slower responses", "High cost without proportional output"},
			TechnicalDetail: td,
			PrimaryLever:    "prompt",
			StrategySummary: "Cap large outputs to summaries in Prompt; avoid re-injecting into history.",
			Directions:      []string{"Prompt: summarize outputs over threshold", "Prompt: do not re-inject full payloads"},
		}

	case "RuleSkillOveruse":
		name := ev.TopSkill
		if name == "" {
			name = "skill"
		}
		if zh {
			return UserFraming{
				Headline:        fmt.Sprintf("Skill「%s」被过度调用，任务流程需收敛", name),
				Symptoms:        []string{"同一能力反复触发", "缺少进展仍继续调用"},
				TechnicalDetail: td,
				PrimaryLever:    "prompt",
				StrategySummary: fmt.Sprintf("在 Prompt 中约束 %s 的触发条件与缓存策略。", name),
				Directions:      []string{"Prompt：相同输入禁止重复调用 Skill", "Prompt：缓存结果摘要供后续轮次引用"},
			}
		}
		return UserFraming{
			Headline:        fmt.Sprintf("Skill %q overused; workflow needs tightening", name),
			Symptoms:        []string{"Same capability invoked repeatedly", "Calls continue without progress"},
			TechnicalDetail: td,
			PrimaryLever:    "prompt",
			StrategySummary: fmt.Sprintf("Constrain when %s runs and cache results in Prompt.", name),
			Directions:      []string{"Prompt: no repeat calls for same input", "Prompt: cache result summaries"},
		}

	case "RuleSkillRecommended":
		title := ev.RecommendedSkillTitle
		if title == "" {
			title = ev.RecommendedSkillSlug
		}
		if zh {
			return UserFraming{
				Headline:        fmt.Sprintf("任务模式适合专用 Skill：%s", title),
				Symptoms:        []string{"当前用通用能力完成，流程偏长", "安装 Skill 可收敛步骤"},
				TechnicalDetail: td,
				PrimaryLever:    "skill",
				StrategySummary: fmt.Sprintf("安装 %s，并在 Prompt 中说明何时触发。", title),
				Directions:      []string{fmt.Sprintf("Skill：安装 %s", title), "Prompt：写入 Skill 触发场景与任务 SOP"},
			}
		}
		return UserFraming{
			Headline:        fmt.Sprintf("Task pattern fits dedicated skill: %s", title),
			Symptoms:        []string{"Generic tools used where a skill fits", "Shorter path available"},
			TechnicalDetail: td,
			PrimaryLever:    "skill",
			StrategySummary: fmt.Sprintf("Install %s and document trigger conditions in Prompt.", title),
			Directions:      []string{fmt.Sprintf("Skill: install %s", title), "Prompt: skill trigger + task SOP"},
		}

	case "RuleThreadCostDrift":
		if zh {
			return UserFraming{
				Headline:        fmt.Sprintf("长会话后期越来越贵（%d 次 run，token 增长 %.1f×）", tm.TraceCount, tm.TokenGrowthRatio),
				Symptoms:        []string{"越聊越慢、越聊越贵"},
				TechnicalDetail: td,
				PrimaryLever:    "prompt",
				StrategySummary: "在 Prompt 中启用会话级 history compaction，定期压缩旧轮次。",
				Directions:      []string{"Prompt：会话级 history 压缩策略", "Prompt：跨 run 禁止重复读取同一资源"},
			}
		}
		return UserFraming{
			Headline:        fmt.Sprintf("Long conversation gets costlier (%d runs, %.1f× token growth)", tm.TraceCount, tm.TokenGrowthRatio),
			Symptoms:        []string{"Slower and costlier over time"},
			TechnicalDetail: td,
			PrimaryLever:    "prompt",
			StrategySummary: "Enable session-level history compaction in Prompt.",
			Directions:      []string{"Prompt: session history compaction", "Prompt: no cross-run duplicate reads"},
		}

	case "RuleCrossTraceToolRepeat":
		if zh {
			return UserFraming{
				Headline:        "本会话跨多次 run 重复做相同探索",
				Symptoms:        []string{"用户已提供的信息被重复获取"},
				TechnicalDetail: td,
				PrimaryLever:    "workflow",
				StrategySummary: "在 Prompt 中写入跨 run 记忆策略，或启用 memory Skill。",
				Directions:      []string{"Workflow：跨 run 复用已有结论", "Prompt：禁止重复读取已确认资源"},
			}
		}
		return UserFraming{
			Headline:        "Same exploration repeated across runs in this conversation",
			Symptoms:        []string{"Information already available is re-fetched"},
			TechnicalDetail: td,
			PrimaryLever:    "workflow",
			StrategySummary: "Add cross-run memory strategy in Prompt or use a memory skill.",
			Directions:      []string{"Workflow: reuse prior conclusions", "Prompt: skip re-reading confirmed resources"},
		}

	case "RuleThreadHighVolume":
		if zh {
			return UserFraming{
				Headline:        fmt.Sprintf("高活跃会话（%d 次 run），建议启用会话级优化", tm.TraceCount),
				Symptoms:        []string{"累计 token 与成本持续累积"},
				TechnicalDetail: td,
				PrimaryLever:    "prompt",
				StrategySummary: "为高频会话配置 history 压缩与定期 compaction。",
				Directions:      []string{"Prompt：会话级 compaction 策略", "Config：必要时限制单次 run 的 tool 轮次"},
			}
		}
		return UserFraming{
			Headline:        fmt.Sprintf("High-activity conversation (%d runs); session tuning recommended", tm.TraceCount),
			Symptoms:        []string{"Accumulating tokens and cost"},
			TechnicalDetail: td,
			PrimaryLever:    "prompt",
			StrategySummary: "Configure history compaction for high-volume sessions.",
			Directions:      []string{"Prompt: session compaction", "Config: cap tool rounds per run if needed"},
		}

	case "RuleThreadErrorStreak":
		if zh {
			return UserFraming{
				Headline:        "本会话多次 run 出现错误，可靠性需提升",
				Symptoms:        []string{"用户反复遇到失败或重试"},
				TechnicalDetail: td,
				PrimaryLever:    "prompt",
				StrategySummary: "优化 Prompt 中的错误处理与 fallback 策略。",
				Directions:      []string{"Prompt：限制重试并报告错误", "Config：检查 routing 与模型稳定性"},
			}
		}
		return UserFraming{
			Headline:        "Multiple failed runs in this conversation",
			Symptoms:        []string{"User sees repeated failures or retries"},
			TechnicalDetail: td,
			PrimaryLever:    "prompt",
			StrategySummary: "Improve error handling and fallback in Prompt.",
			Directions:      []string{"Prompt: cap retries and report errors", "Config: review routing stability"},
		}

	case "RuleAgentCostHotspot":
		agent := ev.AgentID
		if agent == "" {
			agent = card.ScopeRef
		}
		if zh {
			return UserFraming{
				Headline:        fmt.Sprintf("Agent「%s」近期成本偏高，需审查默认配置", agent),
				Symptoms:        []string{"跨会话 token 消耗集中于此 Agent"},
				TechnicalDetail: td,
				PrimaryLever:    "config",
				StrategySummary: "审查 openclaw.json 中该 Agent 的模型 routing 与默认 thinking。",
				Directions:      []string{"Config：简单任务路由到 mini 模型", "Config：设置 max_tool_rounds 上限"},
			}
		}
		return UserFraming{
			Headline:        fmt.Sprintf("Agent %q is a recent cost hotspot", agent),
			Symptoms:        []string{"Token spend concentrated on this agent"},
			TechnicalDetail: td,
			PrimaryLever:    "config",
			StrategySummary: "Review model routing and default thinking for this agent.",
			Directions:      []string{"Config: route simple tasks to mini", "Config: cap max_tool_rounds"},
		}

	case "RuleAgentReliability":
		agent := ev.AgentID
		if agent == "" {
			agent = card.ScopeRef
		}
		if zh {
			return UserFraming{
				Headline:        fmt.Sprintf("Agent「%s」错误率偏高，需提升可靠性", agent),
				Symptoms:        []string{"跨会话失败 run 占比高"},
				TechnicalDetail: td,
				PrimaryLever:    "config",
				StrategySummary: "检查 routing、重试策略，并在 Prompt 中加强错误处理。",
				Directions:      []string{"Config：设置 retry 上限", "Prompt：失败后向用户清晰报告"},
			}
		}
		return UserFraming{
			Headline:        fmt.Sprintf("Agent %q has elevated error rate", agent),
			Symptoms:        []string{"High failed-run ratio across sessions"},
			TechnicalDetail: td,
			PrimaryLever:    "config",
			StrategySummary: "Review routing, retry policy, and Prompt error handling.",
			Directions:      []string{"Config: cap retries", "Prompt: clear error reporting to user"},
		}

	default:
		if zh {
			return UserFraming{
				Headline:        pre.Title,
				Symptoms:        []string{pre.Rationale},
				TechnicalDetail: td,
				PrimaryLever:    "prompt",
				StrategySummary: pre.Rationale,
				Directions:      []string{pre.Title},
			}
		}
		return UserFraming{
			Headline:        pre.Title,
			Symptoms:        []string{pre.Rationale},
			TechnicalDetail: td,
			PrimaryLever:    "prompt",
			StrategySummary: pre.Rationale,
			Directions:      []string{pre.Title},
		}
	}
}

func threadMetricsFromPre(pre rules.PreRecommendation) feature.ThreadMetrics {
	tm := feature.ThreadMetrics{}
	if v, ok := pre.MetricsBefore["trace_count"]; ok {
		switch n := v.(type) {
		case int:
			tm.TraceCount = n
		case int64:
			tm.TraceCount = int(n)
		case float64:
			tm.TraceCount = int(n)
		}
	}
	if v, ok := pre.MetricsBefore["token_growth_ratio"]; ok {
		if f, ok := v.(float64); ok {
			tm.TokenGrowthRatio = f
		}
	}
	return tm
}

func pickTokenLever(ev EvidencePack) string {
	if ev.ThinkingLevel == "high" || ev.ThinkingLevel == "xhigh" {
		return "config"
	}
	if ev.BloatSpanName != "" {
		return "prompt"
	}
	return "prompt"
}

func leverDirections(zh bool, primary, thinking string) []string {
	dirs := []string{}
	if primary == "config" || thinking == "high" || thinking == "xhigh" {
		if zh {
			dirs = append(dirs, "Config：简单任务降低 thinking / 路由到 mini 模型")
		} else {
			dirs = append(dirs, "Config: lower thinking tier / route simple tasks to mini")
		}
	}
	if zh {
		dirs = append(dirs, "Prompt：压缩 history 与大体积回传")
	} else {
		dirs = append(dirs, "Prompt: trim history and large context payloads")
	}
	return dirs
}

func userSymptomsHighCost(zh bool, durationMs int64, costUSD float64) []string {
	if zh {
		s := []string{"单次任务等待时间偏长"}
		if durationMs > 60000 {
			s = append(s, fmt.Sprintf("响应约 %d 秒", durationMs/1000))
		}
		if costUSD > 0.1 {
			s = append(s, fmt.Sprintf("预估成本约 $%.2f", costUSD))
		}
		return s
	}
	s := []string{"Long wait for single task completion"}
	if durationMs > 60000 {
		s = append(s, fmt.Sprintf("~%d s response time", durationMs/1000))
	}
	if costUSD > 0.1 {
		s = append(s, fmt.Sprintf("~$%.2f estimated cost", costUSD))
	}
	return s
}

func userSymptomsErrors(zh bool, failedError string) []string {
	if failedError != "" {
		if zh {
			return []string{"最近错误：" + truncateStr(failedError, 120)}
		}
		return []string{"Recent error: " + truncateStr(failedError, 120)}
	}
	if zh {
		return []string{"任务未完成即失败或重试"}
	}
	return []string{"Task failed or retried before completion"}
}

func technicalDetail(pre rules.PreRecommendation, snap feature.Snapshot, ev EvidencePack) string {
	return evidenceSummary(pre, snap, ev)
}

func truncateStr(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

// LeverFromOperationKind maps operation kind to user-facing lever label.
func LeverFromOperationKind(kind string) string {
	switch kind {
	case "edit_prompt":
		return "prompt"
	case "edit_config":
		return "config"
	case "install_skill":
		return "skill"
	case "install_plugin":
		return "plugin"
	case "prefill_policy":
		return "security"
	case "navigate":
		return ""
	default:
		if kind != "" {
			return "prompt"
		}
		return ""
	}
}

// ApplyStepLevers fills Lever on each step from its operation kind.
func ApplyStepLevers(steps []OptimizationStep) {
	for i := range steps {
		if steps[i].Lever == "" {
			steps[i].Lever = LeverFromOperationKind(steps[i].Operation.Kind)
		}
	}
}
