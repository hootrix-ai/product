package runtime

import (
	"testing"

	"hootrix-main-backend/service/sage/stream"
)

func TestFinalizeTurnMetrics_rejectedToolCalls(t *testing.T) {
	state := newLoopState(nil, 0)
	state.recordRejected("search_skills")

	meta := &StreamMeta{TurnMetrics: &stream.TurnMetrics{}}
	finalizeTurnMetrics(meta, nil, 0, 0, 0, 0, state)
	if meta.TurnMetrics.RejectedToolCalls != 1 {
		t.Fatalf("got %d", meta.TurnMetrics.RejectedToolCalls)
	}
}
