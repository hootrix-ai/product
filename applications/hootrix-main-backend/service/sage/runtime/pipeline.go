package runtime

import (
	"context"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/stream"
	"hootrix-main-backend/service/sage/turn"
)

// Pipeline implements turn.Pipeline — ROUTER through TURN_COMPLETE orchestration.
type Pipeline struct {
	agent *Agent // 代理
}

func NewPipeline(agent *Agent) *Pipeline {
	return &Pipeline{agent: agent} // 创建管道
}

// Run 运行管道
func (p *Pipeline) Run(ctx context.Context, c turn.Context, history []map[string]string, userMsg string, emit turn.Emitter) (stream.Meta, error) {
	meta := StreamMeta{} // 流元数据
	callIndex := 0       // 调用索引
	onUsage := func(usage llm.UsageMeta) {
		callIndex++
		meta.RecordUsage(usage)
		meta.AddCreditsCharged(p.agent.chargeLLMUsage(ctx, c, callIndex, usage))
	}
	err := p.agent.runTurn(ctx, c, &meta, history, userMsg, emit, onUsage)
	return meta, err // 返回流元数据和错误
}

// Ensure Pipeline implements turn.Pipeline.
var _ turn.Pipeline = (*Pipeline)(nil)
