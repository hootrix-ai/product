package envcfg

import (
	"fmt"
	"strings"

	"hootrix-main-backend/internal/config"
)

// RedisSettings holds resolved Redis connection parameters.
type RedisSettings struct {
	Host         string
	Port         int
	DB           int
	Username     string
	Password     string
	ReadTimeout  int
	WriteTimeout int
	DialTimeout  int
	MaxRetries   int
	PoolSize     int
	MinIdleConns int
}

// Addr returns host:port for go-redis / asynq.
func (s RedisSettings) Addr() string {
	port := s.Port
	if port <= 0 {
		port = 6379
	}
	return fmt.Sprintf("%s:%d", s.Host, port)
}

// LoadRedisSettings reads redis.toml with MAIN_REDIS_* / REDIS_* / HOOTRIX_REDIS_* env overrides.
// Supports both [Redis] (docker-prod/cloud) and legacy [Conn] (local) sections.
func LoadRedisSettings() RedisSettings {
	prefix := redisConfigPrefix()
	host := EnvOrConfig(prefix+"Host", "MAIN_REDIS_HOST", "HOOTRIX_REDIS_HOST", "REDIS_HOST")
	port := EnvOrConfigInt(prefix+"Port", "MAIN_REDIS_PORT", "HOOTRIX_REDIS_PORT", "REDIS_PORT")
	if port <= 0 {
		port = 6379
	}
	db := EnvOrConfigInt(prefix+"DB", "MAIN_REDIS_DB", "HOOTRIX_REDIS_DB", "REDIS_DB")
	return RedisSettings{
		Host:         host,
		Port:         port,
		DB:           db,
		Username:     EnvOrConfig(prefix+"Username", "MAIN_REDIS_USERNAME", "HOOTRIX_REDIS_USERNAME", "REDIS_USERNAME"),
		Password:     EnvOrConfig(prefix+"Password", "MAIN_REDIS_PASSWORD", "HOOTRIX_REDIS_PASSWORD", "REDIS_PASSWORD"),
		ReadTimeout:  configIntOrDefault(prefix+"ReadTimeOut", 750),
		WriteTimeout: configIntOrDefault(prefix+"WriteTimeOut", 750),
		DialTimeout:  configIntOrDefault(prefix+"ConnTimeOut", 500),
		MaxRetries:   configIntOrDefault(prefix+"MaxRetries", 2),
		PoolSize:     configIntOrDefault(prefix+"PoolSize", 100),
		MinIdleConns: configIntOrDefault(prefix+"MinIdleConns", 50),
	}
}

func redisConfigPrefix() string {
	if !config.IsReady() {
		return "redis.Redis."
	}
	if hasRedisSection("redis.Redis.") {
		return "redis.Redis."
	}
	if hasRedisSection("redis.Conn.") {
		return "redis.Conn."
	}
	return "redis.Redis."
}

func hasRedisSection(prefix string) bool {
	if strings.TrimSpace(config.GetString(prefix + "Host")) != "" {
		return true
	}
	if config.GetInt(prefix+"Port") > 0 {
		return true
	}
	return false
}

func configIntOrDefault(key string, def int) int {
	if !config.IsReady() {
		return def
	}
	if n := config.GetInt(key); n > 0 {
		return n
	}
	return def
}
