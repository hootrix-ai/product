package tools

import "context"

// Handler executes one tool by name. Runtime Agent implements dispatch in executeTool.
type Handler func(ctx context.Context, args map[string]any) Outcome

// Executor is the ToolCall phase contract (runtime.Agent implements via method dispatch).
type Executor interface {
	Execute(ctx context.Context, name string, args map[string]any) Outcome
}
