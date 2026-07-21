package runtime

import (
	"time"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/stream"
)

type roundMetricsAcc struct {
	round              int
	promptTokens       int
	completionTokens   int
	reasoningTokens    int
	thinkLatencyMs     int64
	toolLatencyMs      int64
	toolCount          int
	reasoningLatencyMs int64
	planChanges        int
	confidence         float32
}

func (a roundMetricsAcc) toLoopMetrics() stream.LoopMetrics {
	return stream.LoopMetrics{
		Round:              a.round,
		PromptTokens:       a.promptTokens,
		CompletionTokens:   a.completionTokens,
		ReasoningTokens:    a.reasoningTokens,
		ThinkLatencyMs:     a.thinkLatencyMs,
		ToolLatencyMs:      a.toolLatencyMs,
		ToolCount:          a.toolCount,
		ReasoningLatencyMs: a.reasoningLatencyMs,
		PlanChanges:        a.planChanges,
		Confidence:         a.confidence,
	}
}

type loopMetricsCollector struct {
	rounds               []stream.LoopMetrics
	active               *roundMetricsAcc
	replanCount          int
	planPromptTokens     int
	planCompletionTokens int
	planReasoningTokens  int
}

func newLoopMetricsCollector() loopMetricsCollector {
	return loopMetricsCollector{}
}

func (c *loopMetricsCollector) beginRound(round int) {
	c.active = &roundMetricsAcc{round: round + 1}
}

func (c *loopMetricsCollector) endRound(onEvent func(string, any) error, confidence float32) {
	if c.active == nil {
		return
	}
	if confidence > 0 {
		c.active.confidence = confidence
	}
	lm := c.active.toLoopMetrics()
	c.rounds = append(c.rounds, lm)
	c.active = nil
	if onEvent != nil {
		_ = emitLoopMetrics(onEvent, lm)
	}
}

func (c *loopMetricsCollector) recordThinkUsage(usage llm.UsageMeta, thinkMs int64) {
	if c.active == nil {
		return
	}
	c.active.promptTokens += usage.PromptTokens
	c.active.completionTokens += usage.CompletionTokens
	c.active.reasoningTokens += usage.ReasoningTokens
	c.active.thinkLatencyMs += thinkMs
}

func (c *loopMetricsCollector) recordPlanUsage(usage llm.UsageMeta) {
	if !usage.Billable() {
		return
	}
	c.planPromptTokens += usage.PromptTokens
	c.planCompletionTokens += usage.CompletionTokens
	c.planReasoningTokens += usage.ReasoningTokens
}

func (c *loopMetricsCollector) recordTool(latencyMs int64) {
	if c.active == nil {
		return
	}
	c.active.toolCount++
	c.active.toolLatencyMs += latencyMs
}

func (c *loopMetricsCollector) recordReasoningLatency(ms int64) {
	if c.active == nil || ms <= 0 {
		return
	}
	c.active.reasoningLatencyMs = ms
}

func (c *loopMetricsCollector) recordReplan() {
	c.replanCount++
	if c.active != nil {
		c.active.planChanges++
	}
}

func (c *loopMetricsCollector) loops() []stream.LoopMetrics {
	if c.active != nil {
		lm := c.active.toLoopMetrics()
		out := make([]stream.LoopMetrics, len(c.rounds)+1)
		copy(out, c.rounds)
		out[len(c.rounds)] = lm
		return out
	}
	if len(c.rounds) == 0 {
		return nil
	}
	out := make([]stream.LoopMetrics, len(c.rounds))
	copy(out, c.rounds)
	return out
}

func (s *loopState) roundConfidence() float32 {
	if s == nil {
		return 0
	}
	wm := s.memory
	conf := float32(0.45)
	if wm.RootCause != "" {
		conf += 0.2
	}
	n := len(wm.Findings)
	if n > 5 {
		n = 5
	}
	conf += float32(n) * 0.06
	if conf > 0.98 {
		conf = 0.98
	}
	return conf
}

func turnConfidence(meta *StreamMeta, planConf float32) float32 {
	if meta != nil && meta.AgentLoop != nil && meta.AgentLoop.Evidence != nil && meta.AgentLoop.Evidence.Confidence > 0 {
		return meta.AgentLoop.Evidence.Confidence
	}
	if planConf > 0 {
		return planConf
	}
	return 0
}

func finalizeTurnMetrics(meta *StreamMeta, loops []stream.LoopMetrics, replanCount, planPrompt, planCompletion int, planConf float32, state *loopState) {
	if meta == nil {
		return
	}
	var turnMs int64
	if !meta.TurnStartedAt.IsZero() {
		turnMs = timeSince(meta.TurnStartedAt)
	}
	meta.FinalizeTurnMetrics(loops, replanCount, planPrompt, planCompletion, turnMs, stream.SynthesisStepLatencyMs(meta), turnConfidence(meta, planConf))
	if state != nil && meta.TurnMetrics != nil {
		meta.TurnMetrics.RejectedToolCalls = state.rejectedCalls
	}
}

func timeSince(start time.Time) int64 {
	if start.IsZero() {
		return 0
	}
	ms := time.Since(start).Milliseconds()
	if ms < 0 {
		return 0
	}
	return ms
}

func captureReasoningLatency(meta *StreamMeta, state *loopState, cotID string) {
	if meta == nil || state == nil || cotID == "" {
		return
	}
	if step := meta.FindCoT(cotID); step != nil && step.DurationMs > 0 {
		state.metrics.recordReasoningLatency(step.DurationMs)
	}
}
