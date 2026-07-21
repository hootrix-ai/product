package catalog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewCache(rdb *redis.Client, ttl time.Duration) *Cache {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &Cache{rdb: rdb, ttl: ttl}
}

func (c *Cache) Get(ctx context.Context, kind Kind, query string) ([]Candidate, bool) {
	if c == nil || c.rdb == nil || query == "" {
		return nil, false
	}
	raw, err := c.rdb.Get(ctx, c.key(kind, query)).Bytes()
	if err != nil {
		return nil, false
	}
	var items []Candidate
	if json.Unmarshal(raw, &items) != nil {
		return nil, false
	}
	return items, true
}

func (c *Cache) Set(ctx context.Context, kind Kind, query string, items []Candidate) {
	if c == nil || c.rdb == nil || query == "" || len(items) == 0 {
		return
	}
	raw, err := json.Marshal(items)
	if err != nil {
		return
	}
	_ = c.rdb.Set(ctx, c.key(kind, query), raw, c.ttl).Err()
}

func (c *Cache) key(kind Kind, query string) string {
	sum := sha256.Sum256([]byte(query))
	return fmt.Sprintf("sage:clawhub:%s:v1:%s", kind, hex.EncodeToString(sum[:16]))
}
