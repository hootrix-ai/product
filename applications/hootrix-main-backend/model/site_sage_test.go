package model

import "testing"

func TestSageMessageBeforeCreateNormalizesEmptyToolCallsJSON(t *testing.T) {
	msg := &SageMessage{Role: "user", Content: "hello"}
	if err := msg.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate: %v", err)
	}
	if msg.ToolCallsJSON != "null" {
		t.Fatalf("ToolCallsJSON = %q, want null", msg.ToolCallsJSON)
	}
	if msg.PublicID == "" {
		t.Fatal("expected public_id to be set")
	}
}

func TestSageComparisonExperimentBeforeCreateNormalizesJSONB(t *testing.T) {
	exp := &SageComparisonExperiment{
		BaselineTraceID: "trace-1",
		Status:          SageExpStatusCreating,
	}
	if err := exp.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate: %v", err)
	}
	if exp.BaselineMetricsJSON != "null" {
		t.Fatalf("BaselineMetricsJSON = %q, want null", exp.BaselineMetricsJSON)
	}
	if exp.ExperimentTag == "" {
		t.Fatal("expected experiment_tag to be set")
	}
}
