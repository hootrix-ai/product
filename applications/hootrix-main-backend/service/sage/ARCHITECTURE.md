# Sage Agent Loop 架构

Sage 是 Hootrix 的 AI 可观测性分析师。聊天路径采用 **Turn Pipeline（外层）** + **Agent Loop（内层）** 两层编排，ROUTER 输出成本感知的 `ExecutionPlan`，Runtime 只消费 Plan，不在各处散落 routing if。

## Turn Pipeline

```mermaid
flowchart TD
    START --> ROUTER
    ROUTER --> CONTEXT
    CONTEXT --> PREFETCH
    PREFETCH --> AGENT_LOOP
    AGENT_LOOP --> EVIDENCE_BUILDER
    EVIDENCE_BUILDER --> CITATIONS
    CITATIONS --> FOLLOWUPS
    FOLLOWUPS --> TURN_COMPLETE
```

| Phase | 包 / 入口 | 职责 |
|-------|-----------|------|
| **START** | `controller/site_api_sage.go` | HTTP/SSE 入口、鉴权、积分预检、会话消息持久化边界 |
| **ROUTER** | `turn/plan.go`, `turn/router.go`, `turn/intent.go` | 输出 `ExecutionPlan`（Mode、预算、是否预取/合成）；意图分类 |
| **CONTEXT** | `turn/context.go` | 组装 `Context`：用户、workspace、scope、locale、history、intent |
| **PREFETCH** | `runtime/prefetch.go`, `runtime/context_judge.go`, `turn/context_need.go` | 渐进式上下文：overview → context_judge → 按需 knowledge / skills |
| **AGENT_LOOP** | `loop/` + `runtime/loop_run.go` | Plan → Think → Execute → Evaluate → Replan → Finalize |
| **EVIDENCE_BUILDER** | `synthesizer/` + `runtime/answer_synthesize.go` | `FindingsBundle` → scaffold → 一次流式输出（不读用户问句/草稿） |
| **CITATIONS** | `citations/` | 引用收集、合并、skill enrich（`skills_enrich.go`） |
| **FOLLOWUPS** | `followups/` | 追问 chips |
| **TURN_COMPLETE** | `turn/complete.go` | SSE 收尾、Meta 持久化遥测 |

`runtime/pipeline.go` 实现 `turn.Pipeline`，从 ROUTER 起编排上述 Phase；**START** 留在 controller，调用 `runtime.Agent.ReplyStream` → `runTurn`。

### ExecutionPlan（ROUTER 输出）

```go
type ExecutionPlan struct {
    Mode            AgentMode    // fast_chat | report | inline | agentic
    ResponseKind    ResponseKind // direct | evidence | report — Finalize 分支
    OutputStyle     OutputStyle  // prose | structured_markdown | report_longform
    NeedEvidence    bool
    NeedReport      bool
    NeedFollowups   bool
    NeedCitations   bool
    NeedPrefetch    bool
    MaxRounds       int
    ToolBudget      int
    AllowWeb        bool
    NeedSynthesizer bool // deprecated: NeedEvidence || NeedReport
    Confidence      float32
}
```

Finalize **只读** `ExecutionPlan` + `TurnOutcome`（`turn.DecideFinalizeAction`），禁止在 Finalize 中解析用户问句或 assistant 正文。

| Mode | 条件 | 行为 |
|------|------|------|
| `fast_chat` | 无 scope + 简单寒暄 | `ResponseKind=direct`，单次 LLM |
| `report` | scoped + deep_analysis intent | `ResponseKind=report`，Agent Loop → Report Builder |
| `inline` | 预取后 overview 足够小 | `ResponseKind=direct`，单次 LLM stream |
| `agentic` | 需多轮工具 | 完整 AGENT_LOOP；证据类 intent → `ResponseKind=evidence` |

Report 模式与 agentic **共用** `loop_run.go`；差异仅在 `ExecutionPlan`（`ModeReport`、`MaxRounds=20`）、Deep Planner prompt、Finalize 走 `report_build`（非 `evidence_build`）。`run_deep_analysis` 仍是 job/pipeline 的唯一入口，可在 loop 内由 LLM 调用；Finalize 时若未调用则 safety-net 补跑。

预取完成后 `turn.RefinePlan` 根据 `ScopeSignals`（token 估算、是否 truncated）在 `inline` 与 `agentic` 之间二次调整。

### Progressive Context（PREFETCH）

不再并行拉全量 overview + knowledge + skills，改为分阶段：

1. **Stage 1**：scope overview / trace card
2. **context_judge**：`turn.JudgeContextNeed`（规则 + 可选 LLM）决定是否需要 knowledge / skills
3. **Stage 2（按需）**：`prefetch_knowledge`、`prefetch_skills`

SSE steps：`context_judge`、`prefetch_knowledge`、`prefetch_skills`、`fetch_scope_card`。

## Agent Loop

```mermaid
flowchart TD
    Plan --> Think
    Think --> Execute
    Execute --> Evaluate
    Evaluate -->|NeedReplan| Replan
    Replan --> Think
    Evaluate -->|GoalMet| Finalize
    Think -->|direct answer| Finalize
    Execute --> Memory
    Memory --> Think
```

| Phase | 文件 | 职责 |
|-------|------|------|
| **Plan** | `loop/plan.go`, `runtime/loop_plan.go` | LLM 产出 `AgentPlan`（Goal + Strategy steps） |
| **Think** | `loop/loop.go`, `runtime/loop_run.go` | LLM CoT、工具选择、answer delta；Round 1+ 用 Working Memory 而非全量 replay tool JSON |
| **Execute** | `loop/toolcall.go` + `tools/` + `runtime/tools.go` | 工具去重/预算/执行；`RecordObservation` 写入 memory |
| **Evaluate** | `loop/plan.go`, `runtime/loop_plan.go` | 评估 goal 是否达成、是否需要 replan |
| **Replan** | `loop/loop.go`, `runtime/loop_plan.go` | 修订 strategy；nudge、max-round、伪 fetch |
| **Memory** | `loop/memory.go`, `runtime/loop_memory.go` | 压缩 findings（rootCause、checked、findings）跨轮保留 |
| **Finalize** | `runtime/finalize_turn.go` | `DecideFinalizeAction(plan, outcome)` → Direct / Evidence / Report |

`ExecutionPlan.MaxRounds` / `ToolBudget` 由 ROUTER 注入；工具执行层仍支持全量 handler，但 **暴露给 LLM 的 spec 经 Tool Ranking 截断**。

### Tool Ranking

| 文件 | 职责 |
|------|------|
| `tools/catalog.go` | 工具注册（family、keywords、scopedOnly） |
| `tools/retrieve.go` | `RankFamilies` → `RankTools`，上限 8 个候选 |
| `tools/specs.go` | `Specs(RetrieveInput)` → `SpecsForNames` |
| `runtime/tools.go` | `sageToolSpecs(chatCtx, plan, userMsg)` 绑定到 Think |

Families：`collector`、`scope`、`knowledge`、`discovery`、`analysis`。新工具在 catalog 注册后自动参与排序。

### Working Memory

Round 0：全量 prefetch context + 工具 spec。  
Round 1+：`baseMsgs + working_memory` 块（见 `loop/memory.go` `BuildThinkMessages`），避免 prompt 随 tool JSON 线性膨胀。

持久化字段：`stream.AgentLoop.WorkingMemory`（rootCause、suspectServices、checked、findings、openQuestions）。

## Evidence Builder（原 SYNTHESIZER）

不是「LLM 总结一下」，而是基于 scaffold 的结构化输出：

| 字段 | 说明 |
|------|------|
| **Conclusion / Root Cause** | 一句话根因 |
| **Evidence** | GFM 表格：来源 \| 引用 \| 说明（Span、Knowledge、tool step、citation） |
| **Confidence** | 0–1，与证据强度一致 |
| **Recommendations** | 2–4 条可执行 next actions |

流水线（`runtime/answer_synthesize.go` → `runEvidenceBuilder`）：

1. `buildAgentArtifacts` → `synthesizer.FindingsBundle`（memory + meta，**不含**用户问句与 loop 草稿）
2. `BuildScaffoldFromFindings` → scaffold JSON
3. `BuildEvidenceUserTurn`（仅 scaffold + 工具摘要）+ `EvidenceBuilderInstruction` → LLM
4. `MergeLLMOutput`；无 LLM 时 `RenderMarkdown(scaffold)`
5. 写入 `stream.AgentLoop.Evidence`

`ResponseKind=evidence` 时 Agent Loop **不向客户端流式正文**（仅 CoT + 工具步）；正文只在 `evidence_build` 流一次。

SSE step：`evidence_build`。

## 共享类型

| 类型 | 包 | 说明 |
|------|-----|------|
| `Context` | `turn` | 单轮输入（`runtime.ChatContext` 为其别名） |
| `ExecutionPlan` | `turn` | ROUTER 输出，Runtime 各 phase 消费 |
| `Meta` | `stream` | SSE + DB 遥测（`runtime.StreamMeta` 为其别名） |
| `AgentLoop` | `stream` | rounds、strategy、working_memory、evidence |
| `WorkingMemory` | `loop` / `stream` | 压缩 findings |
| `TurnOutcome` | `turn` | Agent Runtime 事实快照；`DecideFinalizeAction(plan, outcome)` |
| `FindingsBundle` | `synthesizer` | Builder 输入（memory + meta citations/steps） |
| `LoopState` | `runtime/loop_state.go` | 工具去重、输出预算、plan/memory |
| `RoundState` | `runtime/autonomous.go` | 单轮 Think buffer（CoT + answer delta） |

## SSE 事件 ↔ Phase

| 事件 | Phase |
|------|-------|
| `:keepalive` | PREFETCH / Think |
| `step` | ROUTER plan、PREFETCH、Agent Loop、Evidence Builder（含 `phase` 字段；前端 execution panel 按 phase 分组） |
| `cot` / `cot_delta` | Think |
| `text_delta` / `text_set` / `text_reset` | Think / Evidence Builder |
| `stream_meta` | AGENT_LOOP 结束（含 working_memory、evidence） |
| `citations` | CITATIONS |
| `follow_ups` | NEXT_STEP |
| `reply_complete` | 主回复正文已定稿（NEXT_STEP 之前） |
| `done` | TURN_COMPLETE（controller） |

### 主要 step id

| step id | Phase |
|---------|-------|
| `plan` | ROUTER / 进入 agentic |
| `context_judge` | PREFETCH |
| `prefetch_knowledge` / `prefetch_skills` | PREFETCH |
| `agent_strategy` / `agent_evaluate` / `agent_replan` | Agent Loop |
| `agent_memory` | Working Memory 更新 |
| `generate_reply` | Think 流式答案 |
| `evidence_build` | Evidence Builder |
| `report_build` | Report Generator（report 模式 Finalize） |
| `generate_reply`（二次） | Evidence / Report Builder 流式输出 |

## 支撑层

| 依赖 | 包 | Phase |
|------|-----|-------|
| LLM | `llm/` | Think, context_judge, Evidence Builder, FOLLOWUPS |
| Trace | `collector/` | PREFETCH, ToolCall |
| 知识库 | `knowledgeclient/` | PREFETCH, ToolCall |
| 工具实现 | `tools/`（catalog + retrieve + specs；handlers 在 runtime） | Execute |
| 计费 | `billing/` | Think |
| 深度分析 Job | `job/` + `pipeline/` | ToolCall（`run_deep_analysis`） |
| Scope 缓存 | `runtime/scope_session_cache.go` | PREFETCH |

## NEXT_STEP（回复后下一步 Chips）

与主回复 **解耦**：正文流式结束 → `reply_complete` → 独立 `next_step` 阶段 → `follow_ups` SSE → 落库 `tool_calls.follow_ups`。

```mermaid
flowchart LR
    ReplyStream --> reply_complete
    reply_complete --> next_step
    next_step --> LLM
    LLM --> follow_ups
    follow_ups --> turn_finalize
```

| 规则 | 说明 |
|------|------|
| 相关性 | 单次 LLM 根据「用户提问 + 助手回复」生成 2–4 条 chip；必须紧扣提问主题 |
| 可跳过 | 寒暄/致谢、无合理追问时返回 `[]`，不展示 chip |
| UI | 前端在 **助手消息下方** 展示（非 composer 区） |

实现：`followups/next_step.go`、`runtime/follow_ups.go` `emitNextStep` / `completeTurnAfterReply`。

## Agent Metrics

Runtime 每轮输出 `LoopMetrics`，Turn 结束汇总为 `TurnMetrics`（Dashboard 消费）：

| 字段 | 说明 |
|------|------|
| `prompt_tokens` / `completion_tokens` / `reasoning_tokens` | 该轮 LLM token |
| `think_latency_ms` | Think（含 streaming）耗时 |
| `tool_latency_ms` / `tool_count` | 工具执行耗时与次数 |
| `reasoning_latency_ms` | CoT 推理耗时 |
| `plan_changes` | 该轮触发的 replan 次数 |
| `confidence` | 工作记忆启发式置信度 |

Turn 级汇总：`total_*_latency_ms`、`replan_count`、`turn_latency_ms`、`synthesis_latency_ms`、全轮 token 合计（经 `meta.RecordUsage`）。

SSE：`agent_metrics`（每轮）、`turn_metrics` + `done.turn_metrics`（收尾）。实现：`stream/metrics.go`、`runtime/loop_metrics.go`。

## Report 模式（原 Deep Analysis）

```mermaid
flowchart TD
    ROUTER -->|scoped + analyze| REPORT_PLAN
    REPORT_PLAN --> PREFETCH
    PREFETCH --> DEEP_PLANNER
    DEEP_PLANNER --> AGENT_LOOP
    AGENT_LOOP --> REPORT_GEN
    REPORT_GEN --> FOLLOWUPS
```

| Phase | 文件 | 职责 |
|-------|------|------|
| **Deep Planner** | `runtime/loop_plan.go` `createReportAgentPlan` | 调查 + `run_deep_analysis` 策略 |
| **Agent Runtime** | `loop/` + `runtime/loop_run.go` | 与 agentic 相同 Think/Execute/Evaluate（maxRounds=20） |
| **Report Generator** | `runtime/report_synthesize.go` | `deepAnalysisSummarizeInstruction` + findings markdown |

## 独立子系统

批量深度分析（`pipeline` + `job`）与聊天 Turn Pipeline 分离；AGENT_LOOP 内 `run_deep_analysis` 通过 `tools/` 调用 job。

## HTTP 面

- `POST /api/v1/workspaces/:id/sage/messages` — 工作区 Sage 聊天（SSE）
- `POST /api/v1/sage/conversations/:id/messages` — 续聊
- `POST /api/v1/sage/ask` — API key 一次性查询

## 设计约定

- Runtime **消费** `turn.ExecutionPlan`，不在 Runtime 堆 routing if
- 新工具：`tools/catalog.go` 注册 + Retriever 自动参与排序
- Agent loop Round 1+ 用 Working Memory，不全量 replay tool JSON
- Finalize 走 Evidence Builder scaffold + prompt，而非纯总结指令
- FOLLOWUPS 优先 Agent State missing branches，禁止泛化「还有什么问题」类 chip
- TurnMetrics / LoopMetrics 持久化于 `meta.turn_metrics` 与 `agent_loop.loop_metrics`，SSE 事件 `agent_metrics`（每轮）、`turn_metrics`（收尾）
