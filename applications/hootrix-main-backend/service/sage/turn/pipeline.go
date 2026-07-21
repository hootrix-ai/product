package turn

import (
	"context"

	"hootrix-main-backend/service/sage/stream"
)

// Emitter sends SSE events during a turn.
type Emitter func(eventType string, data any) error

// Meta is turn telemetry (stream.Meta).
type Meta = stream.Meta

// Pipeline runs ROUTER through TURN_COMPLETE (runtime-side orchestration).
type Pipeline interface {
	Run(ctx context.Context, c Context, history []map[string]string, userMsg string, emit Emitter) (Meta, error)
}
