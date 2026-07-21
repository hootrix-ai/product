package resource

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"hootrix-main-backend/internal/envcfg"
)

/*
   Author : lucbine
   DateTime : 2024/4/25
   Description :
*/

var Redis *redis.Client

func InitRedis() {
	cfg := envcfg.LoadRedisSettings()

	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr(),
		Password:     cfg.Password,
		DB:           cfg.DB,
		Username:     cfg.Username,
		ReadTimeout:  time.Duration(cfg.ReadTimeout) * time.Millisecond,
		WriteTimeout: time.Duration(cfg.WriteTimeout) * time.Millisecond,
		DialTimeout:  time.Duration(cfg.DialTimeout) * time.Millisecond,
		MaxRetries:   cfg.MaxRetries,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
	})

	if _, err := rdb.Ping(context.Background()).Result(); err != nil {
		fmt.Println("redis connect error", err)
		panic("redis connect error")
	}
	Redis = rdb
}
