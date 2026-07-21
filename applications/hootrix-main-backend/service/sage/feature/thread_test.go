package feature_test

import (
	"testing"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
)

func TestExtractThreadMetrics_costDrift(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Scope.ThreadKey = "thread-1"
	bundle.Traces = []collector.TraceRow{
		{TraceID: "t1", ThreadID: "thread-1", TotalTokens: 1000},
		{TraceID: "t2", ThreadID: "thread-1", TotalTokens: 2000},
		{TraceID: "t3", ThreadID: "thread-1", TotalTokens: 8000},
		{TraceID: "t4", ThreadID: "thread-1", TotalTokens: 9000},
	}
	tm := feature.ExtractThreadMetrics(bundle)
	if tm.TraceCount != 4 {
		t.Fatalf("trace count: %d", tm.TraceCount)
	}
	if tm.TokenGrowthRatio < 1.4 {
		t.Fatalf("expected growth ratio >= 1.4, got %v", tm.TokenGrowthRatio)
	}
}

func TestExtractThreadMetrics_crossTraceTool(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Scope.ThreadKey = "thread-1"
	bundle.Traces = []collector.TraceRow{
		{TraceID: "t1", ThreadID: "thread-1"},
		{TraceID: "t2", ThreadID: "thread-1"},
	}
	bundle.Spans = []collector.SpanRow{
		{TraceID: "t1", Name: "read", SemanticKind: "TOOL"},
		{TraceID: "t1", Name: "read", SemanticKind: "TOOL"},
		{TraceID: "t1", Name: "read", SemanticKind: "TOOL"},
		{TraceID: "t2", Name: "read", SemanticKind: "TOOL"},
		{TraceID: "t2", Name: "read", SemanticKind: "TOOL"},
		{TraceID: "t2", Name: "read", SemanticKind: "TOOL"},
	}
	tm := feature.ExtractThreadMetrics(bundle)
	if tm.CrossTraceToolRepeats != 1 {
		t.Fatalf("cross trace repeats: %d", tm.CrossTraceToolRepeats)
	}
	if tm.TopCrossTraceTool != "read" {
		t.Fatalf("tool: %q", tm.TopCrossTraceTool)
	}
}

func TestAnalysisScope(t *testing.T) {
	b := &collector.FeatureBundle{}
	b.Scope.AgentID = "main"
	if feature.AnalysisScope(b) != "agent" {
		t.Fatal("expected agent scope")
	}
	b.Scope.AgentID = ""
	b.Scope.ThreadKey = "tk"
	if feature.AnalysisScope(b) != "thread" {
		t.Fatal("expected thread scope")
	}
}
