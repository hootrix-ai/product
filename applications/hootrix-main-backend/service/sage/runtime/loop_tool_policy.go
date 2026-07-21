package runtime

import (
	"hootrix-main-backend/service/sage/llm"
	sageloop "hootrix-main-backend/service/sage/loop"
	"hootrix-main-backend/service/sage/tools"
	"hootrix-main-backend/service/sage/turn"
)

func (s *loopState) initToolPolicy(in tools.RetrieveInput, alwaysAllow ...string) {
	if s == nil {
		return
	}
	s.retrieveInput = in
	s.alwaysAllow = append([]string(nil), alwaysAllow...)
	state := s.retrieveState()
	names := tools.RankToolsWithState(in, state)
	s.setAllowedTools(names)
}

func (s *loopState) toolsForRound(round int) []map[string]any {
	if s == nil {
		return nil
	}
	state := s.retrieveState()
	names := tools.RankToolsWithState(s.retrieveInput, state)
	s.setAllowedTools(names)
	return tools.SpecsForNames(s.retrieveInput.Context, s.retrieveInput.Plan, names)
}

func (s *loopState) retrieveState() tools.RetrieveState {
	if s == nil {
		return tools.RetrieveState{}
	}
	return tools.RetrieveState{
		CalledTools:   s.telemetry.ToolCallsByName,
		CacheSeeded:   s.cacheSeeded(),
		PlanToolHints: s.planToolHints(),
		AlwaysAllow:   s.alwaysAllow,
	}
}

func (s *loopState) cacheSeeded() bool {
	if s == nil {
		return false
	}
	if s.overviewSeeded || (s.cache != nil && s.cache.populated()) {
		return true
	}
	calls := s.telemetry.ToolCallsByName
	return calls[tools.NameTraceCard] > 0 || calls[tools.NameReadSpan] > 0
}

func (s *loopState) planToolHints() []string {
	if s == nil || len(s.agentPlan.Steps) == 0 {
		return nil
	}
	var hints []string
	for _, step := range s.agentPlan.Steps {
		if step.Status == sageloop.StepDone {
			continue
		}
		if h := step.ToolHint; h != "" {
			hints = append(hints, h)
		}
	}
	return hints
}

func (s *loopState) setAllowedTools(names []string) {
	if s == nil {
		return
	}
	s.lastToolCandidates = append([]string(nil), names...)
	s.allowedTools = tools.NewAllowedSet(names...).With(s.alwaysAllow...)
}

func (s *loopState) isToolAllowed(name string) bool {
	if s == nil || len(s.allowedTools) == 0 {
		return true
	}
	return s.allowedTools.Contains(name)
}

func (s *loopState) recordRejected(name string) {
	if s == nil {
		return
	}
	s.rejectedCalls++
	if s.telemetry.RejectedCallsByName == nil {
		s.telemetry.RejectedCallsByName = make(map[string]int)
	}
	s.telemetry.RejectedCallsByName[name]++
}

func buildRetrieveInput(chatCtx ChatContext, plan turn.ExecutionPlan, userMsg string) tools.RetrieveInput {
	return tools.RetrieveInput{
		Context: chatCtx,
		Plan:    plan,
		UserMsg: userMsg,
	}
}

func filterAllowedToolCalls(calls []llm.ToolCall, allowed tools.AllowedSet, onRejected func(name string)) []llm.ToolCall {
	if len(calls) == 0 {
		return calls
	}
	if len(allowed) == 0 {
		return calls
	}
	out := make([]llm.ToolCall, 0, len(calls))
	for _, call := range calls {
		if allowed.Contains(call.Name) {
			out = append(out, call)
		} else if onRejected != nil {
			onRejected(call.Name)
		}
	}
	return out
}
