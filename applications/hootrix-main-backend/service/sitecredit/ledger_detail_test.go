package sitecredit

import "testing"

func TestConsumptionDetailFromMetadata(t *testing.T) {
	d := consumptionDetailFromMetadata(`{
		"meter_slug":"ai_agent.tokens",
		"quantity":1700,
		"model":"gpt-4o-mini",
		"profile_id":"fast",
		"input_tokens":1200,
		"output_tokens":500,
		"job_id":"job-abc"
	}`)
	if d == nil {
		t.Fatal("expected detail")
	}
	if d.MeterSlug != "ai_agent.tokens" || d.Model != "gpt-4o-mini" {
		t.Fatalf("unexpected detail: %+v", d)
	}
	if d.InputTokens != 1200 || d.OutputTokens != 500 {
		t.Fatalf("tokens: %+v", d)
	}
	if d.JobID != "job-abc" {
		t.Fatalf("job_id: %q", d.JobID)
	}

	storage := consumptionDetailFromMetadata(`{"meter_slug":"storage.spans_per_100","quantity":42,"trace_id":"trace-abc","workspace":"default"}`)
	if storage == nil || storage.Quantity != 42 || storage.TraceID != "trace-abc" {
		t.Fatalf("storage detail: %+v", storage)
	}

	if consumptionDetailFromMetadata("") != nil {
		t.Fatal("empty metadata should be nil")
	}
}
