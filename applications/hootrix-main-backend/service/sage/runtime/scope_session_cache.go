package runtime

import (
	"fmt"
	"sync"
	"time"
)

const scopeSessionTTL = 30 * time.Minute

// ScopeSessionCache reuses scan/search entity JSON across turns in the same scoped conversation.
type ScopeSessionCache struct {
	mu      sync.Mutex
	entries map[string]*scopeSessionEntry
}

type scopeSessionEntry struct {
	cache    *scopeEntityCache
	overview *scopeOverview
	expires  time.Time
}

func NewScopeSessionCache() *ScopeSessionCache {
	return &ScopeSessionCache{entries: make(map[string]*scopeSessionEntry)}
}

func scopeSessionKey(chatCtx ChatContext) string {
	agentID := scopedAgentID(chatCtx)
	if chatCtx.TraceID == "" && chatCtx.ThreadKey == "" && agentID == "" {
		return ""
	}
	return fmt.Sprintf("%d:%s:%s:%s:%s", chatCtx.UserID, chatCtx.TraceID, chatCtx.ThreadKey, agentID, chatCtx.ConversationID)
}

func (s *ScopeSessionCache) GetOrCreate(key string) *scopeEntityCache {
	if s == nil || key == "" {
		return newScopeEntityCache()
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.purgeLocked(now)
	if ent, ok := s.entries[key]; ok && ent.cache != nil {
		ent.expires = now.Add(scopeSessionTTL)
		return ent.cache
	}
	c := newScopeEntityCache()
	s.entries[key] = &scopeSessionEntry{cache: c, expires: now.Add(scopeSessionTTL)}
	return c
}

func (s *ScopeSessionCache) purgeLocked(now time.Time) {
	for k, ent := range s.entries {
		if now.After(ent.expires) {
			delete(s.entries, k)
		}
	}
}

// GetOverview returns a cached scoped trace overview for the session, if present.
func (s *ScopeSessionCache) GetOverview(key string) (*scopeOverview, bool) {
	if s == nil || key == "" {
		return nil, false
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.purgeLocked(now)
	ent, ok := s.entries[key]
	if !ok || ent.overview == nil {
		return nil, false
	}
	ent.expires = now.Add(scopeSessionTTL)
	return ent.overview, true
}

// SetOverview stores a scoped trace overview for reuse across turns in the same session.
func (s *ScopeSessionCache) SetOverview(key string, ov *scopeOverview) {
	if s == nil || key == "" || ov == nil {
		return
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.purgeLocked(now)
	ent, ok := s.entries[key]
	if !ok {
		ent = &scopeSessionEntry{cache: newScopeEntityCache(), expires: now.Add(scopeSessionTTL)}
		s.entries[key] = ent
	}
	ent.overview = ov
	ent.expires = now.Add(scopeSessionTTL)
}
