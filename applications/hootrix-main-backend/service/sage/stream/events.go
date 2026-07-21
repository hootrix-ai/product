package stream

import (
	"encoding/json"
	"fmt"
	"time"
)

// KeepaliveEvent is handled by the HTTP layer as an SSE comment (not a named event).
const KeepaliveEvent = ":keepalive"

// Stream metadata persisted on assistant messages (JSON in tool_calls column).
type Meta struct {
	Steps           []Step      `json:"steps,omitempty"`
	Reasoning       []Reasoning `json:"reasoning,omitempty"`
	CoT             []CoTStep        `json:"cot,omitempty"`
	Timeline        []TimelineEntry  `json:"timeline,omitempty"`
	LLMInvoked      bool                   `json:"llm_invoked,omitempty"`
	Path            string                 `json:"path,omitempty"`
	LoopRounds      int                    `json:"loop_rounds,omitempty"`
	InlinePath      bool              `json:"inline_path,omitempty"`
	AgentLoop       *AgentLoop    `json:"agent_loop,omitempty"`
	AnalysisJobID   string            `json:"analysis_job_id,omitempty"`
	Recommendations []Recommendation       `json:"recommendations,omitempty"`
	SkillHits       []SkillHit  `json:"skill_hits,omitempty"`
	PluginHits      []PluginHit `json:"plugin_hits,omitempty"`
	ExtraFollowUps  []FollowUp  `json:"extra_follow_ups,omitempty"`
	FollowUps       []FollowUp  `json:"follow_ups,omitempty"`
	Citations       []Citation  `json:"citations,omitempty"`
	CreditsCharged  float64           `json:"credits_charged,omitempty"`
	TurnMetrics     *TurnMetrics      `json:"turn_metrics,omitempty"`

	StepStartedAt   map[string]time.Time `json:"-"`
	CotStartedAt    map[string]time.Time `json:"-"`
	TurnStartedAt   time.Time            `json:"-"`
}

type Step struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Status     string `json:"status"`
	Kind       string `json:"kind,omitempty"`
	Phase      string `json:"phase,omitempty"`
	DurationMs int64  `json:"duration_ms,omitempty"`
}

type Reasoning struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Format  string `json:"format,omitempty"`
	Render  string `json:"render,omitempty"`
	Tool    string `json:"tool,omitempty"`
}

type CoTStep struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	Format     string `json:"format,omitempty"`
	DurationMs int64  `json:"duration_ms,omitempty"`
}

// TimelineEntry records first-seen order of CoT rounds and steps for UI interleaving.
type TimelineEntry struct {
	Kind string `json:"kind"` // step | cot
	ID   string `json:"id"`
}

func (m *Meta) StartCoT(id string) {
	if id == "" {
		return
	}
	if m.CotStartedAt == nil {
		m.CotStartedAt = make(map[string]time.Time)
	}
	if _, ok := m.CotStartedAt[id]; !ok {
		m.CotStartedAt[id] = time.Now()
	}
}

func (m *Meta) FinalizeCoTDuration(id string) {
	if m.CotStartedAt == nil {
		return
	}
	start, ok := m.CotStartedAt[id]
	if !ok {
		return
	}
	for i := range m.CoT {
		if m.CoT[i].ID == id {
			ms := time.Since(start).Milliseconds()
			if ms < 1 {
				ms = 1
			}
			m.CoT[i].DurationMs = ms
			delete(m.CotStartedAt, id)
			return
		}
	}
}

func (m *Meta) CancelRunningStep(id string) {
	if m.StepStartedAt != nil {
		delete(m.StepStartedAt, id)
	}
	for i := range m.Steps {
		if m.Steps[i].ID == id {
			m.Steps = append(m.Steps[:i], m.Steps[i+1:]...)
			break
		}
	}
	for i := len(m.Timeline) - 1; i >= 0; i-- {
		if m.Timeline[i].Kind == "step" && m.Timeline[i].ID == id {
			m.Timeline = append(m.Timeline[:i], m.Timeline[i+1:]...)
			break
		}
	}
}

func (m *Meta) SealStepDuration(id string, startedAt time.Time) {
	if startedAt.IsZero() {
		return
	}
	step := m.FindStep(id)
	if step == nil || step.DurationMs > 0 {
		return
	}
	ms := time.Since(startedAt).Milliseconds()
	if ms < 1 {
		ms = 1
	}
	step.DurationMs = ms
	if m.StepStartedAt != nil {
		delete(m.StepStartedAt, id)
	}
}

func (m *Meta) FindStep(id string) *Step {
	for i := range m.Steps {
		if m.Steps[i].ID == id {
			return &m.Steps[i]
		}
	}
	return nil
}

func (m *Meta) TrackStepTiming(id, prevStatus, status string) {
	if m.StepStartedAt == nil {
		m.StepStartedAt = make(map[string]time.Time)
	}
	now := time.Now()
	if status == "running" && prevStatus != "running" {
		m.StepStartedAt[id] = now
		return
	}
	if status != "done" && status != "failed" {
		return
	}
	start, ok := m.StepStartedAt[id]
	if !ok {
		return
	}
	ms := now.Sub(start).Milliseconds()
	if ms < 1 {
		ms = 1
	}
	if step := m.FindStep(id); step != nil {
		if step.DurationMs > 0 {
			delete(m.StepStartedAt, id)
			return
		}
		step.DurationMs = ms
	}
	delete(m.StepStartedAt, id)
}

func (m *Meta) AppendTimeline(kind, id string) {
	if id == "" {
		return
	}
	for _, e := range m.Timeline {
		if e.Kind == kind && e.ID == id {
			return
		}
	}
	m.Timeline = append(m.Timeline, TimelineEntry{Kind: kind, ID: id})
}

func (m *Meta) UpsertStep(id, label, status, kind string) {
	phase := stepPhase(id, kind)
	for i := range m.Steps {
		if m.Steps[i].ID == id {
			prevStatus := m.Steps[i].Status
			m.Steps[i].Label = label
			m.Steps[i].Status = status
			if kind != "" {
				m.Steps[i].Kind = kind
			}
			if phase != "" {
				m.Steps[i].Phase = phase
			}
			m.TrackStepTiming(id, prevStatus, status)
			return
		}
	}
	m.Steps = append(m.Steps, Step{ID: id, Label: label, Status: status, Kind: kind, Phase: phase})
	m.AppendTimeline("step", id)
	if status == "running" {
		if m.StepStartedAt == nil {
			m.StepStartedAt = make(map[string]time.Time)
		}
		m.StepStartedAt[id] = time.Now()
	}
}

func (m *Meta) AppendReasoning(id, title, content, format string) {
	m.Reasoning = append(m.Reasoning, Reasoning{
		ID: id, Title: title, Content: content, Format: format,
	})
}

func (m *Meta) UpsertToolResult(stepID, tool, render, content, format string) {
	if stepID == "" {
		stepID = tool
	}
	block := Reasoning{
		ID: stepID, Title: tool, Content: content, Format: format, Render: render, Tool: tool,
	}
	for i := range m.Reasoning {
		if m.Reasoning[i].ID == stepID {
			m.Reasoning[i] = block
			return
		}
	}
	m.Reasoning = append(m.Reasoning, block)
}

// ToolResultContent serializes tool payload for persisted reasoning blocks (mirrors frontend applySageStreamEvent).
func ToolResultContent(render string, l1 any) string {
	if render == "path_query" {
		if m, ok := l1.(map[string]any); ok {
			if text, ok := m["text"].(string); ok {
				return text
			}
		}
	}
	switch v := l1.(type) {
	case string:
		return v
	default:
		b, err := json.MarshalIndent(l1, "", "  ")
		if err != nil {
			return fmt.Sprint(l1)
		}
		return string(b)
	}
}

func toolResultFormat(render string) string {
	if render == "json" {
		return "json"
	}
	return "text"
}

func (m *Meta) UpsertCoT(id, title, content, format string) {
	for i := range m.CoT {
		if m.CoT[i].ID == id {
			if title != "" {
				m.CoT[i].Title = title
			}
			if content != "" {
				m.CoT[i].Content = content
			}
			if format != "" {
				m.CoT[i].Format = format
			}
			return
		}
	}
	m.CoT = append(m.CoT, CoTStep{ID: id, Title: title, Content: content, Format: format})
	m.AppendTimeline("cot", id)
}

func (m *Meta) AppendCoTDelta(id, delta string) {
	for i := range m.CoT {
		if m.CoT[i].ID == id {
			m.CoT[i].Content += delta
			return
		}
	}
	m.CoT = append(m.CoT, CoTStep{ID: id, Content: delta, Format: "markdown"})
	m.AppendTimeline("cot", id)
}

func (m *Meta) AddCreditsCharged(amount float64) {
	if amount <= 0 {
		return
	}
	m.CreditsCharged += amount
}

func (m *Meta) FinalizeRunningSteps() {
	if m == nil {
		return
	}
	for i := range m.Steps {
		if m.Steps[i].Status == "running" {
			m.Steps[i].Status = "done"
		}
	}
}

func (m *Meta) JSON() string {
	if len(m.Steps) == 0 && len(m.Reasoning) == 0 && len(m.CoT) == 0 && m.AgentLoop == nil && !m.InlinePath &&
		m.AnalysisJobID == "" && len(m.Recommendations) == 0 && len(m.FollowUps) == 0 && len(m.Citations) == 0 && m.CreditsCharged <= 0 &&
		m.TurnMetrics == nil {
		return ""
	}
	b, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return string(b)
}

func EmitLoopMetrics(onEvent func(string, any) error, metrics LoopMetrics) error {
	if onEvent == nil {
		return nil
	}
	return onEvent("agent_metrics", map[string]any{"round": metrics})
}

func EmitTurnMetrics(onEvent func(string, any) error, metrics *TurnMetrics) error {
	if onEvent == nil || metrics == nil {
		return nil
	}
	return onEvent("turn_metrics", map[string]any{"metrics": metrics})
}

func SynthesisStepLatencyMs(m *Meta) int64 {
	if m == nil {
		return 0
	}
	for _, id := range []string{"evidence_build", "report_build"} {
		if step := m.FindStep(id); step != nil && step.DurationMs > 0 {
			return step.DurationMs
		}
	}
	return 0
}

func EmitStreamMeta(onEvent func(string, any) error, meta *Meta) error {
	if meta == nil {
		return nil
	}
	payload := map[string]any{}
	if meta.InlinePath {
		payload["inline_path"] = true
	}
	if meta.AgentLoop != nil {
		payload["agent_loop"] = meta.AgentLoop
	}
	if meta.TurnMetrics != nil {
		payload["turn_metrics"] = meta.TurnMetrics
	}
	if meta.AnalysisJobID != "" {
		payload["analysis_job_id"] = meta.AnalysisJobID
	}
	if len(payload) == 0 {
		return nil
	}
	return onEvent("stream_meta", payload)
}

// HasPersistableOutput reports whether the stream produced assistant-visible content worth saving.
func (m Meta) HasPersistableOutput(assistantTextLen int) bool {
	if assistantTextLen > 0 || m.LLMInvoked {
		return true
	}
	return len(m.Steps) > 0 || len(m.Reasoning) > 0 || len(m.CoT) > 0
}

func EmitStep(onEvent func(string, any) error, meta *Meta, id, label, status, kind string) error {
	meta.UpsertStep(id, label, status, kind)
	payload := map[string]any{
		"id": id, "label": label, "status": status, "kind": kind,
	}
	if step := meta.FindStep(id); step != nil && step.DurationMs > 0 {
		payload["duration_ms"] = step.DurationMs
	}
	if step := meta.FindStep(id); step != nil && step.Phase != "" {
		payload["phase"] = step.Phase
	}
	return onEvent("step", payload)
}

func stepPhase(id, kind string) string {
	switch id {
	case "plan":
		return "PLANNER"
	case "agent_strategy":
		return "Plan"
	case "agent_evaluate":
		return "Evaluate"
	case "agent_replan":
		return "Replan"
	case "agent_memory":
		return "Evaluate"
    case "fetch_scope_card", "product_knowledge", "fetch_knowledge", "context_judge", "intent_detect", "prefetch_knowledge", "prefetch_skills", "search_knowledge", "search_skills", "search_plugins":
		return "Observe"
	case "generate_reply", "recommendations":
		return "SYNTHESIZER"
	}
	switch kind {
	case "tool":
		return "ToolCall"
	case "llm":
		return "Think"
	case "agent":
		return "PLANNER"
	case "analysis":
		return "ToolCall"
	default:
		return ""
	}
}

func EmitCoTStep(onEvent func(string, any) error, step CoTStep) error {
	payload := map[string]any{
		"id": step.ID, "title": step.Title, "content": step.Content, "format": step.Format,
	}
	if step.DurationMs > 0 {
		payload["duration_ms"] = step.DurationMs
	}
	return onEvent("cot", payload)
}

func EmitReasoning(onEvent func(string, any) error, meta *Meta, id, title, content, format string) error {
	meta.AppendReasoning(id, title, content, format)
	return onEvent("reasoning", map[string]any{
		"id": id, "title": title, "content": content, "format": format,
	})
}

func EmitToolResult(onEvent func(string, any) error, meta *Meta, stepID, tool, render string, l1 any) error {
	content := ToolResultContent(render, l1)
	format := toolResultFormat(render)
	if meta != nil {
		meta.UpsertToolResult(stepID, tool, render, content, format)
	}
	payload := map[string]any{"tool": tool, "l1": l1, "render": render}
	if stepID != "" {
		payload["id"] = stepID
	}
	if onEvent == nil {
		return nil
	}
	return onEvent("tool_result", payload)
}

func EmitCoT(onEvent func(string, any) error, meta *Meta, id, title, content, format string) error {
	meta.UpsertCoT(id, title, content, format)
	if step := meta.FindCoT(id); step != nil {
		return EmitCoTStep(onEvent, *step)
	}
	return onEvent("cot", map[string]any{
		"id": id, "title": title, "content": content, "format": format,
	})
}

func (m *Meta) FindCoT(id string) *CoTStep {
	for i := range m.CoT {
		if m.CoT[i].ID == id {
			return &m.CoT[i]
		}
	}
	return nil
}

func EmitCoTDelta(onEvent func(string, any) error, meta *Meta, id, delta string) error {
	meta.AppendCoTDelta(id, delta)
	return onEvent("cot_delta", map[string]any{"id": id, "delta": delta})
}

func CoTStepTitle(locale string, round int) string {
	zh := locale == "zh-CN" || locale == "zh"
	if round <= 0 {
		if zh {
			return "思考过程"
		}
		return "Chain of thought"
	}
	if zh {
		return fmt.Sprintf("思考 · 第 %d 轮", round)
	}
	return fmt.Sprintf("Thinking · round %d", round)
}

func prettyJSON(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

func StepLabel(locale, key string) string {
	zh := locale == "zh-CN" || locale == "zh"
	labels := map[string][2]string{
		"fetch_top_traces":     {"Fetch top traces", "拉取 Top Trace 数据"},
		"fetch_daily_cost":     {"Fetch daily token cost", "拉取每日 Token 花费"},
		"fetch_behavior_delta": {"Fetch tool usage delta", "拉取工具调用变化"},
		"find_traces_by_metadata": {"Find traces by metadata", "按 metadata 查找 Trace"},
		"get_error_summary":       {"Summarize errors", "汇总错误信息"},
		"get_latency_stats":       {"Compute latency stats", "计算延迟统计"},
		"read_span":            {"Read span detail", "读取 Span 详情"},
		"scan":                 {"Scan cached JSON", "路径查询 JSON"},
		"search":               {"Search cached strings", "关键词搜索"},
		"search_skills":        {"Search skill catalog", "搜索 Skill 目录"},
		"search_plugins":       {"Search plugin catalog", "搜索 Plugin 目录"},
		"search_knowledge":     {"Search knowledge base", "检索知识库"},
		"fetch_url":            {"Fetch web page", "抓取网页"},
		"plan":                 {"Planning next steps", "自主规划"},
		"agent_strategy":       {"Define goal and strategy", "制定目标与策略"},
		"agent_evaluate":       {"Evaluate progress", "评估进展"},
		"agent_replan":         {"Revise strategy", "修订策略"},
		"agent_memory":         {"Update working memory", "更新工作记忆"},
		"fetch_scope_card":     {"Load scoped summary", "加载当前范围摘要"},
		"context_judge":        {"Judge context needs", "判断是否需要更多上下文"},
		"intent_detect":        {"Detect user intent", "识别用户意图"},
		"prefetch_knowledge":   {"Prefetch product knowledge", "预取产品知识"},
		"prefetch_skills":      {"Prefetch skill recommendations", "预取 Skill 推荐"},
		"deep_analysis":     {"Run deep analysis", "运行深度分析"},
		"analysis_job":      {"Analysis job", "分析任务"},
		"generate_reply":    {"Generate reply", "生成回复"},
		"next_step":         {"Suggest next steps", "生成下一步建议"},
		"recommendations":   {"Generate recommendations", "生成优化建议"},
		"evidence_build":    {"Build evidence report", "构建证据报告"},
		"report_build":      {"Generate report", "生成报告"},
	}
	pair, ok := labels[key]
	if !ok {
		return key
	}
	if zh {
		return pair[1]
	}
	return pair[0]
}

func DeepAnalysisSummaryPrompt(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "你是 Sage，Hootrix 的可观测性助手。根据深度分析任务产出的 recommendations JSON，用简体中文给出可执行的优化建议与下一步动作。不要编造数据；若 recommendations 为空，说明分析尚未产出建议并提示用户稍后重试。"
	}
	return "You are Sage, Hootrix's observability assistant. Based on the deep analysis recommendations JSON, provide actionable optimization suggestions and next steps. Do not invent data; if recommendations are empty, say so and suggest retrying later."
}

func ReasoningTitle(locale, key string) string {
	zh := locale == "zh-CN" || locale == "zh"
	titles := map[string][2]string{
		"top_traces":     {"Top traces data", "Top Trace 数据"},
		"daily_cost":     {"Daily cost data", "每日花费数据"},
		"behavior_delta": {"Tool usage delta", "工具调用变化"},
		"read_span":      {"Span detail", "Span 详情"},
		"trace_card":     {"Summary card", "摘要卡"},
		"tool_result":    {"Tool output", "工具输出"},
	}
	pair, ok := titles[key]
	if !ok {
		return key
	}
	if zh {
		return pair[1]
	}
	return pair[0]
}

func MissingSpanRefPrompt(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "用户想查看 Span 详情但未提供 span_id。请说明如何使用 /span <span_id>，或从 Trace 摘要卡中的 span_index 选择。"
	}
	return "The user wants span detail but did not provide span_id. Explain /span <span_id> and picking from span_index on compressed trace cards."
}

func ScopeRequiredForSpanPrompt(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "读取 Span 详情需要先打开某条 Trace 或 Thread。请提示用户在 Trace 详情页使用 Sage。"
	}
	return "Reading span detail requires an open trace or thread scope. Ask the user to open Sage from a trace detail page."
}

func SpanNotFoundPrompt(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "在当前 scope 未找到该 Span。根据 span_index 或 top_cost_spans 建议用户核对 span_id，不要编造内容。"
	}
	return "Span was not found in the current scope. Suggest checking span_index or top_cost_spans; do not invent span content."
}

func SpanDetailAnswerPrompt(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "根据 span_detail 中的 input/output/error 回答用户问题。引用具体字段，不要编造 trace 外数据。"
	}
	return "Answer using input/output/error from span_detail. Cite concrete fields; do not invent data outside the span."
}
