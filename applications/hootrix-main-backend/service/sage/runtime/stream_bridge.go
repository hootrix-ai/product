package runtime

import "hootrix-main-backend/service/sage/stream"

// Stream telemetry types (stream package).
type (
	StreamMeta          = stream.Meta
	StreamStep          = stream.Step
	StreamReasoning     = stream.Reasoning
	StreamCoTStep       = stream.CoTStep
	StreamTimelineEntry = stream.TimelineEntry
)

// JSON payload types on StreamMeta.
type (
	followUpPublic  = stream.FollowUp
	citationPublic  = stream.Citation
	skillHitPublic  = stream.SkillHit
	pluginHitPublic = stream.PluginHit
	recPublic       = stream.Recommendation
	agentLoopMeta   = stream.AgentLoop
	streamPlanStep  = stream.PlanStep
	streamWorkingMemory = stream.WorkingMemory
)

const StreamKeepaliveEvent = stream.KeepaliveEvent

func emitStreamMeta(onEvent func(string, any) error, meta *StreamMeta) error {
	return stream.EmitStreamMeta(onEvent, meta)
}

func emitLoopMetrics(onEvent func(string, any) error, metrics stream.LoopMetrics) error {
	return stream.EmitLoopMetrics(onEvent, metrics)
}

func emitTurnMetrics(onEvent func(string, any) error, metrics *stream.TurnMetrics) error {
	return stream.EmitTurnMetrics(onEvent, metrics)
}

func emitStep(onEvent func(string, any) error, meta *StreamMeta, id, label, status, kind string) error {
	return stream.EmitStep(onEvent, meta, id, label, status, kind)
}

func emitCoTStep(onEvent func(string, any) error, step StreamCoTStep) error {
	return stream.EmitCoTStep(onEvent, step)
}

func emitReasoning(onEvent func(string, any) error, meta *StreamMeta, id, title, content, format string) error {
	return stream.EmitReasoning(onEvent, meta, id, title, content, format)
}

func emitToolResult(onEvent func(string, any) error, meta *StreamMeta, stepID, tool, render string, l1 any) error {
	return stream.EmitToolResult(onEvent, meta, stepID, tool, render, l1)
}

func emitCoT(onEvent func(string, any) error, meta *StreamMeta, id, title, content, format string) error {
	return stream.EmitCoT(onEvent, meta, id, title, content, format)
}

func emitCoTDelta(onEvent func(string, any) error, meta *StreamMeta, id, delta string) error {
	return stream.EmitCoTDelta(onEvent, meta, id, delta)
}

func cotStepTitle(locale string, round int) string {
	return stream.CoTStepTitle(locale, round)
}

func stepLabel(locale, key string) string {
	return stream.StepLabel(locale, key)
}

func stepLabelScoped(chatCtx ChatContext, key string) string {
	return stream.StepLabelForScope(chatCtx.Locale, key, pageScope(chatCtx))
}

func reasoningTitleScoped(chatCtx ChatContext, key string) string {
	return stream.ReasoningTitleForScope(chatCtx.Locale, key, pageScope(chatCtx))
}

func deepAnalysisSummaryPrompt(locale string) string {
	return stream.DeepAnalysisSummaryPrompt(locale)
}

func reasoningTitle(locale, key string) string {
	return stream.ReasoningTitle(locale, key)
}

func missingSpanRefPrompt(locale string) string {
	return stream.MissingSpanRefPrompt(locale)
}

func scopeRequiredForSpanPrompt(locale string) string {
	return stream.ScopeRequiredForSpanPrompt(locale)
}

func spanNotFoundPrompt(locale string) string {
	return stream.SpanNotFoundPrompt(locale)
}

func spanDetailAnswerPrompt(locale string) string {
	return stream.SpanDetailAnswerPrompt(locale)
}
