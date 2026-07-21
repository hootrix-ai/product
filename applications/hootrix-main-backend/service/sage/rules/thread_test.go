package rules_test

import (
	"testing"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/rules"
)

func TestEvaluateThreadRules(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Scope.ThreadKey = "thread-1"
	bundle.Traces = []collector.TraceRow{
		{TraceID: "t1", ThreadID: "thread-1", TotalTokens: 1000},
		{TraceID: "t2", ThreadID: "thread-1", TotalTokens: 2000},
		{TraceID: "t3", ThreadID: "thread-1", TotalTokens: 9000},
		{TraceID: "t4", ThreadID: "thread-1", TotalTokens: 10000},
	}
	snap := feature.Extract(bundle)
	pre := rules.NewEngine().Evaluate(snap, bundle, catalog.Hints{})
	found := false
	for _, p := range pre {
		if p.RuleID == "RuleThreadCostDrift" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected RuleThreadCostDrift")
	}
}

func TestEvaluateAgentRules(t *testing.T) {
	bundle := &collector.FeatureBundle{}
	bundle.Scope.AgentID = "main"
	for i := 0; i < 12; i++ {
		bundle.Traces = append(bundle.Traces, collector.TraceRow{
			TraceID: "t" + string(rune('a'+i)), TotalTokens: 10000, ThreadID: "thread-x",
		})
	}
	snap := feature.Extract(bundle)
	pre := rules.NewEngine().Evaluate(snap, bundle, catalog.Hints{})
	found := false
	for _, p := range pre {
		if p.RuleID == "RuleAgentCostHotspot" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected RuleAgentCostHotspot")
	}
}
