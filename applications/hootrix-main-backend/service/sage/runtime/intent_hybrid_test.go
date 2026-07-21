package runtime

import (
	"context"
	"testing"
)

func TestResolveTurnIntentHybrid_ruleHit(t *testing.T) {
	a := &Agent{}
	chatCtx := ChatContext{Locale: "zh-CN"}
	got := a.resolveTurnIntentHybrid(context.Background(), chatCtx, "我想自己写一个 skill", nil, nil, nil)
	if got != "create_skill" {
		t.Fatalf("got %q, want create_skill", got)
	}
}

func TestResolveTurnIntentHybrid_explicitWins(t *testing.T) {
	a := &Agent{}
	chatCtx := ChatContext{Locale: "zh-CN", Intent: "cost"}
	got := a.resolveTurnIntentHybrid(context.Background(), chatCtx, "hello", nil, nil, nil)
	if got != "daily_cost" {
		t.Fatalf("got %q, want daily_cost", got)
	}
}

func TestResolveTurnIntentHybrid_nonCatalogDeterministic(t *testing.T) {
	a := &Agent{}
	chatCtx := ChatContext{Locale: "zh-CN"}
	got := a.resolveTurnIntentHybrid(context.Background(), chatCtx, "为什么最近 token 暴涨？", nil, nil, nil)
	if got != "chat" {
		t.Fatalf("got %q, want chat", got)
	}
}
