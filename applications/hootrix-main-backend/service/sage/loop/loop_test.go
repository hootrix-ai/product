package loop

import (
	"context"
	"testing"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/turn"
)

func TestRunFinalizeWithoutTools(t *testing.T) {
	finalized := false
	err := Run(context.Background(), Config{
		ChatCtx: turn.Context{Locale: "en"},
		Messages: []llm.ChatMessage{
			{"role": "user", "content": "hello"},
		},
		UserMsg: "hello",
	}, Deps{
		Think: func(ctx context.Context, msgs []llm.ChatMessage, tools []map[string]any, toolChoice string, round int, emit Emitter) (llm.ChatTurn, llm.UsageMeta, error) {
			return llm.ChatTurn{Content: "ok reply"}, llm.UsageMeta{}, nil
		},
		FinalizeAnswer: func(ctx context.Context, msgs []llm.ChatMessage, content string, round int, emit Emitter, chipTurn bool) error {
			finalized = true
			if content != "ok reply" {
				t.Fatalf("content = %q", content)
			}
			return nil
		},
		PlanStep:          func(status string, emit Emitter) {},
		AttachLoopMeta:    func(plan AgentPlan, overviewTruncated bool, emit Emitter) {},
		PseudoToolCalls:   func(round int, content string) []llm.ToolCall { return nil },
		ShouldReplanNudge: func(content string, round, maxRounds int, requiresTools bool) bool { return false },
		NudgeMessage:      func() string { return "" },
		WrapUpMessage:     func() string { return "" },
		ReplanMaxRounds:   func(ctx context.Context, msgs []llm.ChatMessage, emit Emitter, chipTurn bool) error { return nil },
	}, func(string, any) error { return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !finalized {
		t.Fatal("expected FinalizeAnswer")
	}
}

func TestAssistantToolMessage_roundTripsReasoningContent(t *testing.T) {
	msg := assistantToolMessage(llm.ChatTurn{
		ReasoningContent: "think step",
		ToolCalls:        []llm.ToolCall{{ID: "c1", Name: "get_error_summary", Arguments: "{}"}},
	})
	if got, _ := msg["reasoning_content"].(string); got != "think step" {
		t.Fatalf("reasoning_content = %q", got)
	}
}

func TestRunWithExplicitPlan(t *testing.T) {
	strategyEmitted := false
	err := Run(context.Background(), Config{
		ChatCtx: turn.Context{Locale: "en", TraceID: "t1"},
		Messages: []llm.ChatMessage{
			{"role": "user", "content": "why did trace fail?"},
		},
		UserMsg: "why did trace fail?",
	}, Deps{
		CreatePlan: func(ctx context.Context, msgs []llm.ChatMessage, emit Emitter) (AgentPlan, llm.UsageMeta, error) {
			return AgentPlan{
				Goal: "Locate root cause",
				Steps: []StrategyStep{
					{ID: 1, Description: "Check errors", ToolHint: "get_error_summary", Status: StepPending},
					{ID: 2, Description: "Write conclusion", Status: StepPending},
				},
			}, llm.UsageMeta{}, nil
		},
		EmitStrategy: func(plan AgentPlan, emit Emitter) error {
			strategyEmitted = true
			return nil
		},
		StrategyStep: func(status string, emit Emitter) {},
		Think: func(ctx context.Context, msgs []llm.ChatMessage, tools []map[string]any, toolChoice string, round int, emit Emitter) (llm.ChatTurn, llm.UsageMeta, error) {
			return llm.ChatTurn{Content: "## Conclusion\nfailed span"}, llm.UsageMeta{}, nil
		},
		Evaluate: func(ctx context.Context, msgs []llm.ChatMessage, plan AgentPlan, turnResult llm.ChatTurn, round int, afterTools bool, emit Emitter) (AgentPlan, PlanEvaluation) {
			if LooksLikeConclusion(turnResult.Content) {
				return plan, PlanEvaluation{GoalMet: true}
			}
			return plan, PlanEvaluation{}
		},
		FinalizeAnswer: func(ctx context.Context, msgs []llm.ChatMessage, content string, round int, emit Emitter, chipTurn bool) error {
			return nil
		},
		PlanStep:          func(status string, emit Emitter) {},
		AttachLoopMeta:    func(plan AgentPlan, overviewTruncated bool, emit Emitter) {},
		PseudoToolCalls:   func(round int, content string) []llm.ToolCall { return nil },
		ShouldReplanNudge: func(content string, round, maxRounds int, requiresTools bool) bool { return false },
		NudgeMessage:      func() string { return "" },
		WrapUpMessage:     func() string { return "" },
		ReplanMaxRounds:   func(ctx context.Context, msgs []llm.ChatMessage, emit Emitter, chipTurn bool) error { return nil },
	}, func(string, any) error { return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strategyEmitted {
		t.Fatal("expected strategy emission")
	}
}
