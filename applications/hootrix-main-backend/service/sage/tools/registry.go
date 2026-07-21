package tools

import "hootrix-main-backend/service/sage/turn"

// Registry lists ToolCall specs for a turn context.
type Registry interface {
	Specs(c turn.Context) []map[string]any
}
