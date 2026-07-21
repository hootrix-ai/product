package siteretention

import (
	"os"
	"strconv"
	"strings"

	"hootrix-main-backend/internal/config"
)

const (
	defaultRetentionDays = 60
	defaultMinDays         = 7
	defaultMaxDays         = 365
)

// Policy holds platform-wide retention bounds.
type Policy struct {
	DefaultDays int `json:"default_days"`
	MinDays     int `json:"min_days"`
	MaxDays     int `json:"max_days"`
}

// PolicyFromConfig reads [Retention] from app.toml with env overrides.
func PolicyFromConfig() Policy {
	p := Policy{
		DefaultDays: configInt("app.Retention.DefaultDays", defaultRetentionDays),
		MinDays:     configInt("app.Retention.MinDays", defaultMinDays),
		MaxDays:     configInt("app.Retention.MaxDays", defaultMaxDays),
	}
	if v := envInt("RETENTION_DEFAULT_DAYS"); v > 0 {
		p.DefaultDays = v
	}
	if v := envInt("RETENTION_MIN_DAYS"); v > 0 {
		p.MinDays = v
	}
	if v := envInt("RETENTION_MAX_DAYS"); v > 0 {
		p.MaxDays = v
	}
	if p.MinDays > p.MaxDays {
		p.MinDays, p.MaxDays = p.MaxDays, p.MinDays
	}
	if p.DefaultDays <= 0 {
		p.DefaultDays = defaultRetentionDays
	}
	if p.MinDays <= 0 {
		p.MinDays = defaultMinDays
	}
	if p.MaxDays <= 0 {
		p.MaxDays = defaultMaxDays
	}
	return p
}

// EffectiveDays resolves the retention period for a user override.
func EffectiveDays(userDays *int) int {
	p := PolicyFromConfig()
	if userDays == nil {
		return p.DefaultDays
	}
	d := *userDays
	if d < p.MinDays {
		return p.MinDays
	}
	if d > p.MaxDays {
		return p.MaxDays
	}
	return d
}

// ValidateUserDays checks whether a requested retention value is allowed.
func ValidateUserDays(days int) (int, bool) {
	p := PolicyFromConfig()
	if days < p.MinDays || days > p.MaxDays {
		return 0, false
	}
	return days, true
}

func configInt(key string, fallback int) int {
	defer func() { recover() }()
	v := config.GetInt(key)
	if v <= 0 {
		return fallback
	}
	return v
}

func envInt(name string) int {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}
