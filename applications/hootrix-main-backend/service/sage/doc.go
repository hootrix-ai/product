// Package sage is the Hootrix Sage agent — AI observability analyst.
//
// Architecture: see ARCHITECTURE.md (Turn Pipeline + Agent Loop).
//
//	turn        — ROUTER → CONTEXT → PLANNER → … → TURN_COMPLETE
//	loop        — AGENT_LOOP: Observe → Think → ToolCall → Replan → Finalize
//	stream      — SSE Meta and emit helpers
//	synthesizer — SYNTHESIZER phase
//	citations   — CITATIONS phase
//	followups   — FOLLOWUPS phase
//	tools       — ToolCall implementations
//	runtime     — Agent facade (ReplyStream)
//
//	pipeline    — batch analysis graph (feature → rules → LLM)
//	job         — async analysis jobs (asynq worker + runner)
//	collector   — read-only HTTP client to trace-collector /v1/internal/sage/*
//	feature     — feature extraction from collector bundles
//	rules       — deterministic recommendation rules
//	llm         — OpenAI-compatible chat client
//	actions     — recommendation action executor (copy, navigate)
//	einoext     — Eino chat-model adapter (future graph wiring)
//
// HTTP surface (main-backend): /api/v1/sage/* and /api/v1/workspaces/:id/sage/*
// Agent self-query (API key):  POST /api/v1/sage/ask  (scope trace:read, SSE, optional history + conversation_id for session cache)
// Collector internal:          /v1/internal/sage/*
package sage
