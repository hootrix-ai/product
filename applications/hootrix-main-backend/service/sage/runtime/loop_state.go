package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/tools"
)

const maxCumulativeToolOutputChars = 150_000

type loopTelemetry struct {
	Rounds              int
	ToolCallsByName     map[string]int
	DuplicateCalls      int
	RejectedCallsByName map[string]int
	ToolOutputChars     int
}

// agentLoopMeta is aliased to stream.AgentLoop in stream_bridge.go.

type loopState struct {
	seenCalls       map[string]struct{}
	telemetry       loopTelemetry
	budget          int
	maxBudget       int
	cache           *scopeEntityCache
	citations       *citationTracker
	agentPlan       sageloop.AgentPlan
	memory          sageloop.WorkingMemory
	metrics         loopMetricsCollector
	retrieveInput   tools.RetrieveInput
	allowedTools    tools.AllowedSet
	alwaysAllow        []string
	overviewSeeded     bool
	lastToolCandidates []string
	rejectedCalls      int
}

func newLoopState(cache *scopeEntityCache, toolBudget int) *loopState {
	c := cache
	if c == nil {
		c = newScopeEntityCache()
	}
	maxBudget := toolBudget
	if maxBudget <= 0 {
		maxBudget = maxCumulativeToolOutputChars
	}
	return &loopState{
		seenCalls: make(map[string]struct{}),
		telemetry: loopTelemetry{ToolCallsByName: make(map[string]int)},
		maxBudget: maxBudget,
		cache:     c,
		citations: newCitationTracker(),
		metrics:   newLoopMetricsCollector(),
	}
}

func (s *loopState) setToolBudget(toolBudget int) {
	if toolBudget > 0 {
		s.maxBudget = toolBudget
	}
}

func (s *loopState) callKey(name, args string) string {
	return name + "\x00" + args
}

func (s *loopState) isDuplicate(name, args string) bool {
	_, ok := s.seenCalls[s.callKey(name, args)]
	return ok
}

func (s *loopState) markSeen(name, args string) {
	s.seenCalls[s.callKey(name, args)] = struct{}{}
}

func (s *loopState) budgetExhausted() bool {
	return s.budget >= s.maxBudget
}

func (s *loopState) recordOutput(chars int) {
	s.budget += chars
	s.telemetry.ToolOutputChars = s.budget
}

func (s *loopState) recordToolCall(name string) {
	s.telemetry.ToolCallsByName[name]++
}

func (s *loopState) seedOverview(chatCtx ChatContext, ov *scopeOverview) {
	if s.cache == nil || ov == nil || ov.Bundle == nil {
		return
	}
	s.cache.seedFromOverview(chatCtx, ov.Bundle, ov.Card)
	s.overviewSeeded = s.cache.populated()
}

func (s *loopState) recordRound() {
	s.telemetry.Rounds++
}

func (s *loopState) recordDuplicate() {
	s.telemetry.DuplicateCalls++
}

func (s *loopState) attachMeta(meta *StreamMeta, overviewTruncated bool, agentPlan sageloop.AgentPlan) {
	readEngaged := s.telemetry.ToolCallsByName["read_span"] > 0 ||
		s.telemetry.ToolCallsByName["scan"] > 0 ||
		s.telemetry.ToolCallsByName["search"] > 0 ||
		s.telemetry.ToolCallsByName["search_skills"] > 0
	if overviewTruncated && !readEngaged {
		slog.Warn("sage agent loop: truncated overview without read_span/scan/search",
			"rounds", s.telemetry.Rounds,
			"tool_calls", s.telemetry.ToolCallsByName,
		)
	}
	meta.AgentLoop = &agentLoopMeta{
		Rounds:              s.telemetry.Rounds,
		ToolCalls:           s.telemetry.ToolCallsByName,
		DuplicateCalls:      s.telemetry.DuplicateCalls,
		RejectedCalls:       s.rejectedCalls,
		RejectedCallsByName: copyIntMap(s.telemetry.RejectedCallsByName),
		ToolCandidates:      append([]string(nil), s.lastToolCandidates...),
		OverviewTruncated:   overviewTruncated,
		ReadSpanEngaged:     readEngaged,
		ToolOutputChars:     s.telemetry.ToolOutputChars,
		Goal:                agentPlan.Goal,
		Strategy:            planStepsToMeta(agentPlan.Steps),
		PlanRevisions:       agentPlan.Revision,
		WorkingMemory:       workingMemoryToMeta(s.workingMemory()),
		LoopMetrics:         s.metrics.loops(),
	}
	meta.LoopRounds = s.telemetry.Rounds
	if s.citations != nil && len(s.citations.List()) > 0 {
		meta.Citations = s.citations.List()
	}
	slog.Info("sage agent loop finished",
		"rounds", s.telemetry.Rounds,
		"tool_calls", s.telemetry.ToolCallsByName,
		"duplicates", s.telemetry.DuplicateCalls,
		"rejected", s.rejectedCalls,
		"rejected_by_name", s.telemetry.RejectedCallsByName,
		"tool_candidates", s.lastToolCandidates,
		"overview_truncated", overviewTruncated,
		"read_span_engaged", readEngaged,
		"plan_goal", agentPlan.Goal,
	)
}

func copyIntMap(in map[string]int) map[string]int {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func planStepsToMeta(steps []sageloop.StrategyStep) []streamPlanStep {
	if len(steps) == 0 {
		return nil
	}
	out := make([]streamPlanStep, 0, len(steps))
	for _, s := range steps {
		out = append(out, streamPlanStep{
			ID:          s.ID,
			Description: s.Description,
			Status:      string(s.Status),
			ToolHint:    s.ToolHint,
		})
	}
	return out
}

func workingMemoryToMeta(m sageloop.WorkingMemory) *streamWorkingMemory {
	if m.IsEmpty() {
		return nil
	}
	return &streamWorkingMemory{
		RootCause:       m.RootCause,
		SuspectServices: append([]string(nil), m.SuspectServices...),
		Checked:         append([]string(nil), m.Checked...),
		Findings:        append([]string(nil), m.Findings...),
		OpenQuestions:   append([]string(nil), m.OpenQuestions...),
	}
}

func dedupToolHint(locale, toolName string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return fmt.Sprintf(
			`{"error":"duplicate_call","message":"工具 %s 已用相同参数执行过，结果未变。请换用其他工具 — 若有 [TRUNCATED] 标记，用 read_span / scan / search 展开；跨 workspace 问题用 get_top_traces / get_daily_cost / get_behavior_delta。"}`,
			toolName,
		)
	}
	return fmt.Sprintf(
		`{"error":"duplicate_call","message":"Tool %s was already called with the same arguments. Call a different tool — use read_span, scan, or search for [TRUNCATED] fields, or workspace tools for trends."}`,
		toolName,
	)
}

func budgetExhaustedJSON(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return fmt.Sprintf(
			`{"error":"tool_output_budget_exhausted","message":"本轮工具输出累计已达 %d 字符上限。请根据已有结果给出最终回答，勿再调用工具。"}`,
			maxCumulativeToolOutputChars,
		)
	}
	return fmt.Sprintf(
		`{"error":"tool_output_budget_exhausted","message":"Cumulative tool output budget (%d chars) exhausted. Respond with your best answer from data already gathered."}`,
		maxCumulativeToolOutputChars,
	)
}

func stubUnexecutedToolReply(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return `{"error":"max_tool_rounds","message":"工具轮次已达上限，此调用未执行。请根据已收集的数据给出最终回答。"}`
	}
	return `{"error":"max_tool_rounds","message":"Tool call not executed: max rounds reached. Finalize from observations already collected."}`
}

func (a *Agent) executeToolInLoop(
	ctx context.Context,
	chatCtx ChatContext,
	meta *StreamMeta,
	onEvent func(string, any) error,
	call llm.ToolCall,
	state *loopState,
) string {
	name := call.Name
	args := call.Arguments
	state.recordToolCall(name)

	if state != nil && !state.isToolAllowed(name) {
		state.recordRejected(name)
		return tools.NotAllowedJSON(chatCtx.Locale, name, state.allowedTools.Names())
	}
	if state.isDuplicate(name, args) {
		state.recordDuplicate()
		return dedupToolHint(chatCtx.Locale, name)
	}
	if state.budgetExhausted() {
		return budgetExhaustedJSON(chatCtx.Locale)
	}

	state.markSeen(name, args)
	out := a.executeTool(ctx, chatCtx, meta, onEvent, call, state)
	content := toolResultJSON(out.Result, out.Err)
	state.recordOutput(len(content))
	return content
}

func appendStubToolReplies(msgs []llm.ChatMessage, calls []llm.ToolCall, locale string) []llm.ChatMessage {
	stub := stubUnexecutedToolReply(locale)
	for _, call := range calls {
		msgs = append(msgs, llm.ChatMessage{
			"role":         "tool",
			"tool_call_id": call.ID,
			"content":      stub,
		})
	}
	return msgs
}

// isSimpleChatMessage detects greetings / very short non-observability messages.
func isSimpleChatMessage(msg string) bool {
	lower := strings.ToLower(strings.TrimSpace(msg))
	if lower == "" {
		return true
	}
	simple := []string{
		"hi", "hello", "hey", "thanks", "thank you", "你好", "谢谢", "嗨", "在吗",
		"/help", "help",
	}
	for _, s := range simple {
		if lower == s {
			return true
		}
	}
	if len([]rune(lower)) <= 12 && !strings.Contains(lower, "trace") && !strings.Contains(lower, "span") &&
		!strings.Contains(lower, "token") && !strings.Contains(lower, "cost") {
		runes := []rune(lower)
		if len(runes) <= 8 {
			return true
		}
	}
	return false
}

func shouldSkipToolLoop(chatCtx ChatContext, userMsg string) bool {
	if isScopedChat(chatCtx) {
		return false
	}
	intent := chatCtx.Intent
	if strings.TrimSpace(intent) == "" {
		intent = classifyIntent(userMsg, "")
	}
	if intent != "chat" {
		return false
	}
	return isSimpleChatMessage(userMsg)
}

func overviewTruncated(tier string) bool {
	tier = strings.ToUpper(strings.TrimSpace(tier))
	return tier != "" && tier != "FULL"
}

func marshalOverviewCard(card any) string {
	b, err := json.MarshalIndent(card, "", "  ")
	if err != nil {
		b, _ = json.Marshal(card)
	}
	return string(b)
}
