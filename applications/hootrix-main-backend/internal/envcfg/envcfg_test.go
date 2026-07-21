package envcfg_test

import (
	"os"
	"testing"

	"hootrix-main-backend/internal/envcfg"
)

func TestEnvOrConfigPrefersEnv(t *testing.T) {
	t.Setenv("PG_HOST", "env-host.example")
	t.Setenv("HOOTRIX_PG_HOST", "hootrix-host.example")

	got := envcfg.EnvOrConfig("pgsql.PostgreSQL.Host", "HOOTRIX_PG_HOST", "PG_HOST")
	if got != "hootrix-host.example" {
		t.Fatalf("expected HOOTRIX_PG_HOST, got %q", got)
	}
}

func TestLoadPostgreSQLSettingsFromEnv(t *testing.T) {
	t.Setenv("PG_HOST", "db.example")
	t.Setenv("PG_PORT", "5433")
	t.Setenv("PG_USER", "app")
	t.Setenv("PG_PASSWORD", "secret")
	t.Setenv("PG_DB", "hootrix_main")
	t.Setenv("PG_SSLMODE", "require")

	pg := envcfg.LoadPostgreSQLSettings()
	if pg.Host != "db.example" || pg.Port != 5433 || pg.Username != "app" ||
		pg.Password != "secret" || pg.DBName != "hootrix_main" || pg.SSLMode != "require" {
		t.Fatalf("unexpected pg settings: %+v", pg)
	}
}

func TestLoadRedisSettingsFromEnv(t *testing.T) {
	t.Setenv("REDIS_HOST", "cache.example")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("REDIS_DB", "2")
	t.Setenv("REDIS_PASSWORD", "redis-secret")

	r := envcfg.LoadRedisSettings()
	if r.Host != "cache.example" || r.Port != 6380 || r.DB != 2 || r.Password != "redis-secret" {
		t.Fatalf("unexpected redis settings: %+v", r)
	}
	if r.Addr() != "cache.example:6380" {
		t.Fatalf("addr = %q", r.Addr())
	}
}

func TestEnvOrConfigBool(t *testing.T) {
	t.Setenv("HOOTRIX_SMTP_ENABLED", "false")
	if envcfg.SMTPEnabled() {
		t.Fatal("expected SMTP disabled via env")
	}

	t.Setenv("HOOTRIX_SMTP_ENABLED", "true")
	if !envcfg.SMTPEnabled() {
		t.Fatal("expected SMTP enabled via env")
	}
}

func TestSMTPProviderFromEnv(t *testing.T) {
	t.Setenv("HOOTRIX_SMTP_PROVIDER", "aliyun")
	if got := envcfg.SMTPProvider(); got != "aliyun" {
		t.Fatalf("expected aliyun provider, got %q", got)
	}
}

func TestMain(m *testing.M) {
	for _, k := range []string{
		"PG_HOST", "HOOTRIX_PG_HOST", "PG_PORT", "PG_USER", "PG_PASSWORD", "PG_DB", "PG_SSLMODE",
		"REDIS_HOST", "REDIS_PORT", "REDIS_DB", "REDIS_PASSWORD", "HOOTRIX_SMTP_ENABLED", "HOOTRIX_SMTP_PROVIDER",
	} {
		_ = os.Unsetenv(k)
	}
	os.Exit(m.Run())
}
