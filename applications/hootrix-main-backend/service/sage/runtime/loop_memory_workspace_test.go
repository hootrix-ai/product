package runtime

import (
	"testing"

	"hootrix-main-backend/service/sage/tools"
)

func TestExtractFindings_behaviorDelta(t *testing.T) {
	raw := `{"delta":{"sessions_yield":-1},"previous":{"sessions_yield":1},"current":{"sessions_yield":0}}`
	mem := extractFindings(tools.NameBehaviorDelta, raw, "zh-CN", "workspace")
	if mem.RootCause == "" {
		t.Fatal("expected root cause from behavior delta")
	}
	if len(mem.Findings) == 0 {
		t.Fatal("expected findings")
	}
}

func TestExtractFindings_topTraces(t *testing.T) {
	raw := `{"rows":[{"model":"gpt-4","total_tokens":900,"error_info":"context length exceeded"}]}`
	mem := extractFindings(tools.NameTopTraces, raw, "en", "workspace")
	if mem.RootCause == "" {
		t.Fatal("expected root cause from top trace error")
	}
}
