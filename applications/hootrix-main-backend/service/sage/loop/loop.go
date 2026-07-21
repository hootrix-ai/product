package loop

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/turn"
)

// Emitter sends SSE events during AGENT_LOOP.
type Emitter func(eventType string, data any) error

// UsageFn records billable LLM usage.
type UsageFn func(usage llm.UsageMeta)

// Deps binds AGENT_LOOP phases to the runtime Agent (ToolCall, Think side-effects).
type Deps struct {
	Think              func(ctx context.Context, msgs []llm.ChatMessage, tools []map[string]any, toolChoice string, round int, emit Emitter) (llm.ChatTurn, llm.UsageMeta, error)
	CreatePlan         func(ctx context.Context, msgs []llm.ChatMessage, emit Emitter) (AgentPlan, llm.UsageMeta, error)
	Evaluate           func(ctx context.Context, msgs []llm.ChatMessage, plan AgentPlan, turnResult llm.ChatTurn, round int, afterTools bool, emit Emitter) (AgentPlan, PlanEvaluation)
	Replan             func(ctx context.Context, msgs []llm.ChatMessage, plan AgentPlan, eval PlanEvaluation, emit Emitter) (AgentPlan, llm.UsageMeta, error)
	EmitStrategy       func(plan AgentPlan, emit Emitter) error
	ToolCall           func(ctx context.Context, call llm.ToolCall, emit Emitter) string
	BeforeToolCalls    func(turnResult llm.ChatTurn, round int, emit Emitter) error
	BeforeReplanNudge  func(emit Emitter) error
	FinalizeAnswer     func(ctx context.Context, msgs []llm.ChatMessage, content string, round int, emit Emitter, chipTurn bool) error
	ReplanAfterError   func(ctx context.Context, msgs []llm.ChatMessage, err error, emit Emitter) error
	ReplanMaxRounds    func(ctx context.Context, msgs []llm.ChatMessage, emit Emitter, chipTurn bool) error
	PseudoToolCalls    func(round int, content string) []llm.ToolCall
	ShouldReplanNudge  func(content string, round, maxRounds int, requiresTools bool) bool
	NudgeMessage       func() string
	WrapUpMessage      func() string
	AttachLoopMeta     func(plan AgentPlan, overviewTruncated bool, emit Emitter)
	StrategyStep       func(status string, emit Emitter)
	EvaluateStep       func(status string, emit Emitter)
	ReplanStep         func(status string, emit Emitter)
	PlanStep           func(status string, emit Emitter)
	ThinkMessages      func(base []llm.ChatMessage, round int) []llm.ChatMessage
	RecordObservation  func(toolName, content string)
	MemoryStep         func(status string, emit Emitter)
}

// Config is AGENT_LOOP input after PLANNER.
type Config struct {
	ChatCtx           turn.Context
	Messages          []llm.ChatMessage
	Tools             []map[string]any
	UserMsg           string
	ChipTurn          bool
	OverviewTruncated bool
	RequiresTools     bool
	MaxRounds         int
	ExecutionTool     string
	ExecutionArgs     map[string]any
}

// Run executes Plan → Think → Execute → Evaluate → Replan until Finalize.
func Run(ctx context.Context, cfg Config, deps Deps, emit Emitter, onUsage UsageFn) error {
	msgs := cfg.Messages
	requiresTools := cfg.RequiresTools
	maxRounds := cfg.MaxRounds
	if maxRounds <= 0 {
		maxRounds = llm.MaxToolCallRounds()
	}

	var agentPlan AgentPlan
	hasPlan := false
	if deps.CreatePlan != nil {
		if deps.StrategyStep != nil {
			deps.StrategyStep("running", emit)
		}
		plan, usage, err := deps.CreatePlan(ctx, msgs, emit)
		if usage.Billable() && onUsage != nil {
			onUsage(usage)
		}
		if err == nil && plan.Goal != "" && len(plan.Steps) > 0 {
			hasPlan = true
			agentPlan = plan
			msgs = AppendPlanContext(msgs, agentPlan, cfg.ChatCtx.Locale)
			if deps.EmitStrategy != nil {
				_ = deps.EmitStrategy(agentPlan, emit)
			}
		}
		if deps.StrategyStep != nil {
			deps.StrategyStep("done", emit)
		}
	}

	baseMsgs := CloneMessages(msgs)
	useMemory := deps.ThinkMessages != nil && deps.RecordObservation != nil

	if cfg.ExecutionTool != "" && deps.ToolCall != nil {
		call, err := executionToolCall(cfg.ExecutionTool, cfg.ExecutionArgs)
		if err == nil {
			msgs = append(msgs, assistantToolMessage(llm.ChatTurn{ToolCalls: []llm.ToolCall{call}}))
			if deps.BeforeToolCalls != nil {
				_ = deps.BeforeToolCalls(llm.ChatTurn{ToolCalls: []llm.ToolCall{call}}, 0, emit)
			}
			if useMemory && deps.MemoryStep != nil {
				deps.MemoryStep("running", emit)
			}
			content := deps.ToolCall(ctx, call, emit)
			msgs = append(msgs, toolMessage(call.ID, content))
			if deps.RecordObservation != nil {
				deps.RecordObservation(call.Name, content)
			}
			if useMemory && deps.MemoryStep != nil {
				deps.MemoryStep("done", emit)
			}
			if hasPlan && deps.Evaluate != nil {
				agentPlan, _ = deps.Evaluate(ctx, msgs, agentPlan, llm.ChatTurn{ToolCalls: []llm.ToolCall{call}}, 0, true, emit)
			}
			requiresTools = false
		}
	}

	for round := 0; round < maxRounds; round++ {
		toolChoice := "auto"
		if round == 0 && requiresTools {
			toolChoice = "required"
		}

		thinkMsgs := msgs
		if useMemory && round > 0 {
			thinkMsgs = deps.ThinkMessages(baseMsgs, round)
		}

		turnResult, usage, err := deps.Think(ctx, thinkMsgs, cfg.Tools, toolChoice, round, emit)
		if usage.Billable() && onUsage != nil {
			onUsage(usage)
		}
		if err != nil {
			deps.PlanStep("failed", emit)
			deps.AttachLoopMeta(agentPlan, cfg.OverviewTruncated, emit)
			return deps.ReplanAfterError(ctx, msgs, err, emit)
		}

		if len(turnResult.ToolCalls) == 0 {
			if calls := deps.PseudoToolCalls(round, turnResult.Content); len(calls) > 0 {
				if deps.BeforeToolCalls != nil {
					_ = deps.BeforeToolCalls(llm.ChatTurn{ToolCalls: calls, Content: turnResult.Content}, round, emit)
				}
				msgs = append(msgs, assistantToolMessage(llm.ChatTurn{ToolCalls: calls}))
				if useMemory && deps.MemoryStep != nil {
					deps.MemoryStep("running", emit)
				}
				for _, call := range calls {
					content := deps.ToolCall(ctx, call, emit)
					msgs = append(msgs, toolMessage(call.ID, content))
					if deps.RecordObservation != nil {
						deps.RecordObservation(call.Name, content)
					}
				}
				if useMemory && deps.MemoryStep != nil {
					deps.MemoryStep("done", emit)
				}
				if hasPlan && deps.Evaluate != nil {
					agentPlan, _ = deps.Evaluate(ctx, msgs, agentPlan, llm.ChatTurn{ToolCalls: calls}, round, true, emit)
				}
				continue
			}

			if hasPlan && deps.Evaluate != nil {
				var eval PlanEvaluation
				agentPlan, eval = deps.Evaluate(ctx, msgs, agentPlan, turnResult, round, false, emit)
				if eval.GoalMet {
					deps.PlanStep("done", emit)
					deps.AttachLoopMeta(agentPlan, cfg.OverviewTruncated, emit)
					return deps.FinalizeAnswer(ctx, finalizeMessages(deps, baseMsgs, msgs, round, useMemory), turnResult.Content, round, emit, cfg.ChipTurn)
				}
				if eval.NeedReplan && deps.Replan != nil && round+1 < maxRounds {
					if deps.ReplanStep != nil {
						deps.ReplanStep("running", emit)
					}
					var replUsage llm.UsageMeta
					agentPlan, replUsage, _ = deps.Replan(ctx, msgs, agentPlan, eval, emit)
					if replUsage.Billable() && onUsage != nil {
						onUsage(replUsage)
					}
					if deps.ReplanStep != nil {
						deps.ReplanStep("done", emit)
					}
					msgs = append(msgs, llm.ChatMessage{"role": "user", "content": ReplanUserMessage(agentPlan, eval, cfg.ChatCtx.Locale)})
					requiresTools = true
					continue
				}
			}

			if deps.ShouldReplanNudge(turnResult.Content, round, maxRounds, requiresTools) {
				if deps.BeforeReplanNudge != nil {
					_ = deps.BeforeReplanNudge(emit)
				}
				if trimmed := strings.TrimSpace(turnResult.Content); trimmed != "" {
					msgs = append(msgs, llm.ChatMessage{"role": "assistant", "content": trimmed})
				}
				msgs = append(msgs, llm.ChatMessage{"role": "user", "content": deps.NudgeMessage()})
				requiresTools = true
				continue
			}
			deps.PlanStep("done", emit)
			deps.AttachLoopMeta(agentPlan, cfg.OverviewTruncated, emit)
			return deps.FinalizeAnswer(ctx, finalizeMessages(deps, baseMsgs, msgs, round, useMemory), turnResult.Content, round, emit, cfg.ChipTurn)
		}

		msgs = append(msgs, assistantToolMessage(turnResult))
		if deps.BeforeToolCalls != nil {
			if err := deps.BeforeToolCalls(turnResult, round, emit); err != nil {
				return err
			}
		}
		if useMemory && deps.MemoryStep != nil {
			deps.MemoryStep("running", emit)
		}
		for _, call := range turnResult.ToolCalls {
			content := deps.ToolCall(ctx, call, emit)
			msgs = append(msgs, toolMessage(call.ID, content))
			if deps.RecordObservation != nil {
				deps.RecordObservation(call.Name, content)
			}
		}
		if useMemory && deps.MemoryStep != nil {
			deps.MemoryStep("done", emit)
		}

		if hasPlan && deps.Evaluate != nil {
			var eval PlanEvaluation
			agentPlan, eval = deps.Evaluate(ctx, msgs, agentPlan, turnResult, round, true, emit)
			if eval.NeedReplan && deps.Replan != nil && round+1 < maxRounds {
				if deps.ReplanStep != nil {
					deps.ReplanStep("running", emit)
				}
				var replUsage llm.UsageMeta
				agentPlan, replUsage, _ = deps.Replan(ctx, msgs, agentPlan, eval, emit)
				if replUsage.Billable() && onUsage != nil {
					onUsage(replUsage)
				}
				if deps.ReplanStep != nil {
					deps.ReplanStep("done", emit)
				}
				msgs = append(msgs, llm.ChatMessage{"role": "user", "content": ReplanUserMessage(agentPlan, eval, cfg.ChatCtx.Locale)})
			}
		}
	}

	deps.PlanStep("done", emit)
	deps.AttachLoopMeta(agentPlan, cfg.OverviewTruncated, emit)
	msgs = append(msgs, llm.ChatMessage{"role": "user", "content": deps.WrapUpMessage()})
	return deps.ReplanMaxRounds(ctx, msgs, emit, cfg.ChipTurn)
}

func executionToolCall(name string, args map[string]any) (llm.ToolCall, error) {
	if strings.TrimSpace(name) == "" {
		return llm.ToolCall{}, fmt.Errorf("empty tool name")
	}
	raw, err := json.Marshal(args)
	if err != nil {
		return llm.ToolCall{}, err
	}
	return llm.ToolCall{
		ID:        fmt.Sprintf("exec-%s", name),
		Name:      name,
		Arguments: string(raw),
	}, nil
}

func finalizeMessages(deps Deps, baseMsgs, msgs []llm.ChatMessage, round int, useMemory bool) []llm.ChatMessage {
	if useMemory && round > 0 && deps.ThinkMessages != nil {
		return deps.ThinkMessages(baseMsgs, round)
	}
	return msgs
}

func toolMessage(toolCallID, content string) llm.ChatMessage {
	if strings.TrimSpace(toolCallID) == "" {
		toolCallID = "call_tool"
	}
	return llm.ChatMessage{
		"role":         "tool",
		"tool_call_id": toolCallID,
		"content":      content,
	}
}

func assistantToolMessage(turn llm.ChatTurn) llm.ChatMessage {
	turn.ToolCalls = llm.EnsureToolCallIDs(turn.ToolCalls)
	rawCalls := make([]map[string]any, 0, len(turn.ToolCalls))
	for _, tc := range turn.ToolCalls {
		rawCalls = append(rawCalls, map[string]any{
			"id":   tc.ID,
			"type": "function",
			"function": map[string]any{
				"name":      tc.Name,
				"arguments": tc.Arguments,
			},
		})
	}
	msg := llm.ChatMessage{
		"role":       "assistant",
		"tool_calls": rawCalls,
	}
	if strings.TrimSpace(turn.ReasoningContent) != "" {
		msg["reasoning_content"] = turn.ReasoningContent
	}
	if strings.TrimSpace(turn.Content) != "" {
		msg["content"] = turn.Content
	} else {
		msg["content"] = nil
	}
	return msg
}
