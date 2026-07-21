package catalog

import (
	"sync"

	"github.com/redis/go-redis/v9"

	"hootrix-main-backend/service/sage/cfg"
)

var (
	defaultResolver *Resolver
	resolverOnce    sync.Once
)

// Default returns the process-wide catalog resolver.
func Default(c cfg.Config, rdb *redis.Client) *Resolver {
	resolverOnce.Do(func() {
		defaultResolver = NewResolver(c, rdb)
	})
	return defaultResolver
}

// ResetDefault clears the singleton (tests only).
func ResetDefault() {
	defaultResolver = nil
	resolverOnce = sync.Once{}
}
