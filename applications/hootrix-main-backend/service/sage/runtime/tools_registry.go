package runtime

import (
	"hootrix-main-backend/service/sage/tools"
	"hootrix-main-backend/service/sage/turn"
)

type toolRegistry struct{}

func (toolRegistry) Specs(c turn.Context) []map[string]any {
	return tools.AllSpecs(c, turn.ExecutionPlan{AllowWeb: true})
}

// ToolRegistry is the ToolCall spec registry (tools package facade).
var ToolRegistry tools.Registry = toolRegistry{}
