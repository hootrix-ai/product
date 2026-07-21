package runtime

import (
	"testing"
	"time"
)

func TestScopeSessionCache_reuseAndExpire(t *testing.T) {
	cache := NewScopeSessionCache()
	ctx := ChatContext{UserID: 1, TraceID: "tr-1", ConversationID: "conv-a"}
	key := scopeSessionKey(ctx)

	c1 := cache.GetOrCreate(key)
	c1.put("span", "s1", map[string]any{"name": "tool"})

	c2 := cache.GetOrCreate(key)
	if _, ok := c2.get("span", "s1"); !ok {
		t.Fatal("expected cached span in second turn")
	}

	empty := cache.GetOrCreate("")
	if _, ok := empty.get("span", "s1"); ok {
		t.Fatal("empty key should not share session cache")
	}

	cache.mu.Lock()
	cache.entries[key].expires = time.Now().Add(-time.Second)
	cache.mu.Unlock()
	c3 := cache.GetOrCreate(key)
	if _, ok := c3.get("span", "s1"); ok {
		t.Fatal("expired entry should not reuse span")
	}
}

func TestScopeSessionCache_overviewReuse(t *testing.T) {
	cache := NewScopeSessionCache()
	key := scopeSessionKey(ChatContext{UserID: 1, TraceID: "tr-1", ConversationID: "conv-a"})
	ov := &scopeOverview{JSON: `{"trace_id":"tr-1"}`, Tier: "FULL"}
	cache.SetOverview(key, ov)
	got, ok := cache.GetOverview(key)
	if !ok || got.JSON != ov.JSON {
		t.Fatalf("expected cached overview, got ok=%v json=%q", ok, got.JSON)
	}
}
