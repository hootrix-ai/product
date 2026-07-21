// Package envcfg resolves configuration from environment variables with TOML fallback.
package envcfg

import (
	"os"
	"strconv"
	"strings"

	"hootrix-main-backend/internal/config"
)

// EnvTruthy reports whether env is set to a truthy value (1, true, yes, on).
func EnvTruthy(key string) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	switch v {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// EnvFalsy reports whether env is set to a falsy value (0, false, no, off).
func EnvFalsy(key string) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	switch v {
	case "0", "false", "no", "off":
		return true
	default:
		return false
	}
}

// EnvBool returns an explicit bool from env when set; ok is false when unset.
func EnvBool(key string) (value, ok bool) {
	if EnvTruthy(key) {
		return true, true
	}
	if EnvFalsy(key) {
		return false, true
	}
	return false, false
}

// EnvOrConfig returns the first non-empty value from envKeys, then configKey in TOML.
func EnvOrConfig(configKey string, envKeys ...string) string {
	for _, k := range envKeys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	if !config.IsReady() {
		return ""
	}
	return strings.TrimSpace(config.GetString(configKey))
}

// EnvOrConfigInt returns env int when set and valid, otherwise TOML int.
func EnvOrConfigInt(configKey string, envKeys ...string) int {
	for _, k := range envKeys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				return n
			}
		}
	}
	if !config.IsReady() {
		return 0
	}
	return config.GetInt(configKey)
}

// EnvOrConfigBool returns env bool when explicitly set, otherwise TOML bool.
func EnvOrConfigBool(configKey string, envKeys ...string) bool {
	for _, k := range envKeys {
		if v, ok := EnvBool(k); ok {
			return v
		}
	}
	if !config.IsReady() {
		return false
	}
	return config.GetBool(configKey)
}
