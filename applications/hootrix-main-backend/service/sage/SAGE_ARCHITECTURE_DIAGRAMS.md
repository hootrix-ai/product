# Sage 架构图与程序流程图

## 1. Sage 整体架构图

```mermaid
flowchart TB
    subgraph "HTTP Layer"
        HTTP[HTTP/SSE 入口<br/>controller/site_api_sage.go]
    end

    subgraph "Turn Pipeline (外层编排)"
        ROUTER[ROUTER<br/>turn/plan.go<br/>意图分类 + ExecutionPlan]
        CONTEXT[CONTEXT<br/>turn/context.go<br/>组装 Context]
        PREFETCH[PREFETCH<br/>runtime/prefetch.go<br/>渐进式上下文]
        AGENT_LOOP[AGENT_LOOP<br/>loop/ + runtime/loop_run.go<br/>Plan → Think → Execute → Evaluate]
        EVIDENCE_BUILDER[EVIDENCE_BUILDER<br/>synthesizer/<br/>结构化证据输出]
        CITATIONS[CITATIONS<br/>citations/<br/>引用收集]
        FOLLOWUPS[FOLLOWUPS<br/>followups/<br/>追问 chips]
        TURN_COMPLETE[TURN_COMPLETE<br/>turn/complete.go<br/>SSE 收尾 + 持久化]
    end

    subgraph "Agent Loop (内层编排)"
        Plan[Plan<br/>loop/plan.go<br/>LLM 产出 AgentPlan]
        Think[Think<br/>loop/loop.go<br/>LLM CoT + 工具选择]
        Execute[Execute<br/>loop/toolcall.go<br/>工具去重/预算/执行]
        Evaluate[Evaluate<br/>loop/plan.go<br/>评估 goal 达成]
        Replan[Replan<br/>loop/loop.go<br/>修订 strategy]
        Memory[Memory<br/>loop/memory.go<br/>Working Memory 压缩]
        Finalize[Finalize<br/>runtime/finalize_turn.go<br/>DecideFinalizeAction]
    end

    subgraph "支撑层"
        LLM[LLM<br/>llm/]
        Trace[Trace<br/>collector/]
        Knowledge[知识库<br/>knowledgeclient/]
        Tools[工具实现<br/>tools/]
        Billing[计费<br/>billing/]
        Job[深度分析 Job<br/>job/ + pipeline/]
        Cache[Scope 缓存<br/>runtime/scope_session_cache.go]
    end

    HTTP --> ROUTER
    ROUTER --> CONTEXT
    CONTEXT --> PREFETCH
    PREFETCH --> AGENT_LOOP
    AGENT_LOOP --> EVIDENCE_BUILDER
    EVIDENCE_BUILDER --> CITATIONS
    CITATIONS --> FOLLOWUPS
    FOLLOWUPS --> TURN_COMPLETE

    AGENT_LOOP --> Plan
    Plan --> Think
    Think --> Execute
    Execute --> Evaluate
    Evaluate -->|NeedReplan| Replan
    Replan --> Think
    Evaluate -->|GoalMet| Finalize
    Think -->|direct answer| Finalize
    Execute --> Memory
    Memory --> Think

    Think -.-> LLM
    PREFETCH -.-> Trace
    PREFETCH -.-> Knowledge
    Execute -.-> Tools
    Think -.-> Billing
    Execute -.-> Job
    PREFETCH -.-> Cache
```

## 2. Turn Pipeline 详细流程图

```mermaid
flowchart TD
    START([START<br/>HTTP/SSE 入口]) --> ROUTER
    ROUTER[ROUTER<br/>意图分类 + ExecutionPlan<br/>Mode: fast_chat|report|inline|agentic] --> CONTEXT
    CONTEXT[CONTEXT<br/>组装 Context<br/>用户/workspace/scope/locale/history/intent] --> PREFETCH

    PREFETCH[PREFETCH<br/>渐进式上下文] --> STAGE1
    STAGE1[Stage 1<br/>scope overview / trace card] --> CONTEXT_JUDGE
    CONTEXT_JUDGE[context_judge<br/>规则 + LLM 判断<br/>是否需要 knowledge/skills] --> STAGE2

    STAGE2[Stage 2<br/>按需拉取] --> KNOWLEDGE{需要 knowledge?}
    KNOWLEDGE -->|是| PREFETCH_KNOWLEDGE[prefetch_knowledge]
    KNOWLEDGE -->|否| SKIP_KNOWLEDGE
    PREFETCH_KNOWLEDGE --> SKIP_KNOWLEDGE

    SKIP_KNOWLEDGE --> SKILLS{需要 skills?}
    SKILLS -->|是| PREFETCH_SKILLS[prefetch_skills]
    SKILLS -->|否| SKIP_SKILLS
    PREFETCH_SKILLS --> SKIP_SKILLS

    SKIP_SKILLS --> REFINE_PLAN
    REFINE_PLAN[RefinePlan<br/>根据 ScopeSignals<br/>二次调整 inline/agentic] --> AGENT_LOOP

    AGENT_LOOP[AGENT_LOOP<br/>Plan → Think → Execute → Evaluate] --> MODE_CHECK
    MODE_CHECK{ResponseKind?}
    MODE_CHECK -->|direct| FINALIZE
    MODE_CHECK -->|evidence| EVIDENCE_BUILDER
    MODE_CHECK -->|report| REPORT_BUILD

    EVIDENCE_BUILDER[Evidence Builder<br/>synthesizer/<br/>结构化证据输出] --> FINALIZE
    REPORT_BUILD[Report Build<br/>runtime/report_synthesize.go] --> FINALIZE

    FINALIZE[Finalize<br/>DecideFinalizeAction] --> CITATIONS
    CITATIONS[Citations<br/>citations/<br/>引用收集] --> FOLLOWUPS
    FOLLOWUPS[Followups<br/>followups/<br/>追问 chips] --> TURN_COMPLETE
    TURN_COMPLETE([TURN_COMPLETE<br/>SSE 收尾 + 持久化])
```

## 3. Agent Loop 详细流程图

```mermaid
flowchart TD
    START([Agent Loop Start]) --> PLAN
    PLAN[Plan<br/>LLM 产出 AgentPlan<br/>Goal + Strategy steps] --> THINK

    THINK[Think<br/>LLM CoT + 工具选择<br/>Round 0: 全量 context<br/>Round 1+: Working Memory] --> DIRECT_CHECK
    DIRECT_CHECK{可直接回答?}
    DIRECT_CHECK -->|是| FINALIZE
    DIRECT_CHECK -->|否| EXECUTE

    EXECUTE[Execute<br/>工具去重/预算/执行<br/>RecordObservation 写入 memory] --> MEMORY
    MEMORY[Memory<br/>压缩 findings<br/>rootCause/checked/findings] --> EVALUATE

    EVALUATE[Evaluate<br/>评估 goal 达成<br/>是否需要 replan] --> GOAL_CHECK
    GOAL_CHECK{Goal Met?}
    GOAL_CHECK -->|是| FINALIZE
    GOAL_CHECK -->|否| REPLAN

    REPLAN[Replan<br/>修订 strategy<br/>nudge/max-round/伪 fetch] --> ROUND_CHECK
    ROUND_CHECK{Max Rounds?}
    ROUND_CHECK -->|未达上限| THINK
    ROUND_CHECK -->|达到上限| FINALIZE

    FINALIZE[Finalize<br/>DecideFinalizeAction<br/>plan + outcome] --> RESPONSE_KIND
    RESPONSE_KIND{ResponseKind?}
    RESPONSE_KIND -->|direct| DIRECT_OUTPUT
    RESPONSE_KIND -->|evidence| EVIDENCE_BUILD
    RESPONSE_KIND -->|report| REPORT_BUILD

    DIRECT_OUTPUT([Direct Output<br/>流式答案]) --> END
    EVIDENCE_BUILD[Evidence Build<br/>scaffold + LLM] --> END
    REPORT_BUILD[Report Build<br/>findings markdown] --> END

    END([Agent Loop End])
```

## 4. Tool Ranking 流程图

```mermaid
flowchart TD
    START([Tool Ranking Start]) --> CATALOG
    CATALOG[Catalog<br/>tools/catalog.go<br/>工具注册<br/>family/keywords/scopedOnly] --> RETRIEVE

    RETRIEVE[Retrieve<br/>tools/retrieve.go<br/>RankFamilies → RankTools] --> FAMILIES
    FAMILIES[RankFamilies<br/>根据 plan + context<br/>排序 families] --> TOOLS
    TOOLS[RankTools<br/>每个 family 选 top<br/>上限 8 个候选] --> SPECS

    SPECS[Specs<br/>tools/specs.go<br/>SpecsForNames<br/>生成工具 spec] --> BIND
    BIND[Bind<br/>runtime/tools.go<br/>sageToolSpecs<br/>绑定到 Think] --> END

    END([Tool Ranking End])

    style CATALOG fill:#e1f5ff
    style RETRIEVE fill:#e1f5ff
    style SPECS fill:#e1f5ff
```

## 5. Evidence Builder 流程图

```mermaid
flowchart TD
    START([Evidence Builder Start]) --> BUILD_ARTIFACTS
    BUILD_ARTIFACTS[buildAgentArtifacts<br/>synthesizer.FindingsBundle<br/>memory + meta<br/>不含用户问句与草稿] --> SCAFFOLD

    SCAFFOLD[BuildScaffoldFromFindings<br/>生成 scaffold JSON<br/>Conclusion/Evidence/Confidence/Recommendations] --> BUILD_TURN

    BUILD_TURN[BuildEvidenceUserTurn<br/>仅 scaffold + 工具摘要] --> LLM_CALL
    LLM_CALL[LLM<br/>EvidenceBuilderInstruction<br/>基于 scaffold 生成结构化输出] --> MERGE

    MERGE[MergeLLMOutput<br/>合并 LLM 输出] --> NO_LLM_CHECK
    NO_LLM_CHECK{有 LLM 输出?}
    NO_LLM_CHECK -->|是| WRITE_EVIDENCE
    NO_LLM_CHECK -->|否| RENDER

    RENDER[RenderMarkdown<br/>渲染 scaffold] --> WRITE_EVIDENCE
    WRITE_EVIDENCE[写入 stream.AgentLoop.Evidence] --> END

    END([Evidence Builder End])

    style BUILD_ARTIFACTS fill:#fff4e1
    style SCAFFOLD fill:#fff4e1
    style LLM_CALL fill:#e1f5ff
```

## 6. SSE 事件时序图

```mermaid
sequenceDiagram
    participant Client
    participant Controller
    participant Router
    participant Prefetch
    participant AgentLoop
    participant EvidenceBuilder
    participant Citations
    participant Followups

    Client->>Controller: POST /api/v1/workspaces/:id/sage/messages
    Controller->>Router: ROUTER
    Router-->>Client: step: plan
    Router->>Prefetch: CONTEXT
    Prefetch-->>Client: step: context_judge
    Prefetch->>Prefetch: prefetch_knowledge (按需)
    Prefetch-->>Client: step: prefetch_knowledge
    Prefetch->>Prefetch: prefetch_skills (按需)
    Prefetch-->>Client: step: prefetch_skills
    Prefetch->>AgentLoop: AGENT_LOOP

    AgentLoop->>AgentLoop: Plan
    AgentLoop-->>Client: step: agent_strategy
    AgentLoop->>AgentLoop: Think
    AgentLoop-->>Client: cot_delta (CoT)
    AgentLoop-->>Client: text_delta (answer)
    AgentLoop->>AgentLoop: Execute
    AgentLoop-->>Client: step: tool_call
    AgentLoop->>AgentLoop: Evaluate
    AgentLoop-->>Client: step: agent_evaluate
    AgentLoop->>AgentLoop: Memory
    AgentLoop-->>Client: step: agent_memory
    AgentLoop-->>Client: agent_metrics (每轮)

    AgentLoop->>EvidenceBuilder: Finalize (evidence)
    EvidenceBuilder-->>Client: step: evidence_build
    EvidenceBuilder-->>Client: text_delta (结构化输出)
    EvidenceBuilder-->>Client: stream_meta (working_memory, evidence)

    EvidenceBuilder->>Citations: CITATIONS
    Citations-->>Client: citations

    Citations->>Followups: FOLLOWUPS
    Followups-->>Client: reply_complete
    Followups->>Followups: next_step LLM
    Followups-->>Client: follow_ups

    Controller-->>Client: done (turn_metrics)
```

## 7. Report 模式流程图

```mermaid
flowchart TD
    START([Report Mode Start]) --> ROUTER
    ROUTER[ROUTER<br/>scoped + analyze intent] --> REPORT_PLAN
    REPORT_PLAN[REPORT_PLAN<br/>Mode=report<br/>MaxRounds=20] --> PREFETCH

    PREFETCH[PREFETCH<br/>渐进式上下文] --> DEEP_PLANNER
    DEEP_PLANNER[Deep Planner<br/>runtime/loop_plan.go<br/>createReportAgentPlan<br/>调查 + run_deep_analysis 策略] --> AGENT_LOOP

    AGENT_LOOP[AGENT_LOOP<br/>与 agentic 相同<br/>Think/Execute/Evaluate<br/>maxRounds=20] --> REPORT_GEN
    REPORT_GEN[Report Generator<br/>runtime/report_synthesize.go<br/>deepAnalysisSummarizeInstruction<br/>+ findings markdown] --> FOLLOWUPS

    FOLLOWUPS[FOLLOWUPS<br/>followups/<br/>追问 chips] --> TURN_COMPLETE
    TURN_COMPLETE([TURN_COMPLETE<br/>SSE 收尾 + 持久化])

    style DEEP_PLANNER fill:#fff4e1
    style REPORT_GEN fill:#fff4e1
```

## 8. NEXT_STEP 流程图

```mermaid
flowchart LR
    REPLY_STREAM[ReplyStream<br/>主回复流式输出] --> REPLY_COMPLETE
    REPLY_COMPLETE[reply_complete<br/>SSE 事件] --> NEXT_STEP
    NEXT_STEP[next_step<br/>独立阶段] --> LLM
    LLM[LLM<br/>根据用户提问 + 助手回复<br/>生成 2-4 条 chip] --> FOLLOW_UPS
    FOLLOW_UPS[follow_ups<br/>SSE 事件] --> TURN_FINALIZE
    TURN_FINALIZE[turn_finalize<br/>落库 tool_calls.follow_ups] --> END

    style NEXT_STEP fill:#e1f5ff
    style LLM fill:#e1f5ff
```

## 9. 数据流图

```mermaid
flowchart LR
    subgraph "输入"
        USER[用户消息]
        HISTORY[历史对话]
        SCOPE[Scope 数据]
        WORKSPACE[Workspace 配置]
    end

    subgraph "处理"
        ROUTER[ROUTER<br/>ExecutionPlan]
        CONTEXT[CONTEXT<br/>Context]
        PREFETCH[PREFETCH<br/>渐进式上下文]
        AGENT_LOOP[AGENT_LOOP<br/>AgentLoop + WorkingMemory]
        EVIDENCE[EVIDENCE_BUILDER<br/>FindingsBundle]
    end

    subgraph "输出"
        ANSWER[回答内容]
        CITATIONS_OUT[引用]
        FOLLOWUPS_OUT[追问]
        METRICS[指标]
    end

    USER --> ROUTER
    HISTORY --> CONTEXT
    SCOPE --> PREFETCH
    WORKSPACE --> CONTEXT

    ROUTER --> CONTEXT
    CONTEXT --> PREFETCH
    PREFETCH --> AGENT_LOOP
    AGENT_LOOP --> EVIDENCE

    EVIDENCE --> ANSWER
    EVIDENCE --> CITATIONS_OUT
    AGENT_LOOP --> FOLLOWUPS_OUT
    AGENT_LOOP --> METRICS
```

## 10. 模块依赖关系图

```mermaid
flowchart TB
    subgraph "核心模块"
        TURN[turn/<br/>ExecutionPlan + Context]
        LOOP[loop/<br/>Agent Loop 逻辑]
        RUNTIME[runtime/<br/>Pipeline 执行]
        STREAM[stream/<br/>SSE + 遥测]
    end

    subgraph "功能模块"
        PROMPT[prompt/<br/>Prompt 构建]
        TOOLS[tools/<br/>工具注册 + 排序]
        SYNTHESIZER[synthesizer/<br/>Evidence Builder]
        CITATIONS[citations/<br/>引用处理]
        FOLLOWUPS[followups/<br/>追问生成]
    end

    subgraph "支撑模块"
        LLM[llm/<br/>LLM 调用]
        COLLECTOR[collector/<br/>Trace 数据]
        KNOWLEDGE[knowledgeclient/<br/>知识库]
        BILLING[billing/<br/>计费]
        JOB[job/<br/>深度分析]
    end

    TURN --> RUNTIME
    LOOP --> RUNTIME
    RUNTIME --> STREAM

    PROMPT --> RUNTIME
    TOOLS --> RUNTIME
    SYNTHESIZER --> RUNTIME
    CITATIONS --> RUNTIME
    FOLLOWUPS --> RUNTIME

    LLM --> RUNTIME
    COLLECTOR --> RUNTIME
    KNOWLEDGE --> RUNTIME
    BILLING --> RUNTIME
    JOB --> RUNTIME

    style TURN fill:#e1f5ff
    style LOOP fill:#e1f5ff
    style RUNTIME fill:#e1f5ff
    style STREAM fill:#e1f5ff
```
