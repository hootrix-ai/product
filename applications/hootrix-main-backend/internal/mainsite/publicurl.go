package mainsite

import (
	"net/url"
	"os"
	"strings"

	"hootrix-main-backend/internal/config"
)

func envOrConfig(envKey, configKey string) string {
	if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
		return strings.TrimRight(v, "/")
	}
	return strings.TrimRight(strings.TrimSpace(config.GetString(configKey)), "/")
}

const defaultPublicFrontBaseURL = "https://hootrix.com"

// PublicFrontBaseURL 主站前端公网根地址（OAuth 回跳、邮件链接等）。
func PublicFrontBaseURL() string {
	if v := envOrConfig("HOOTRIX_PUBLIC_FRONT_BASE_URL", "app.MainSite.PublicFrontBaseURL"); v != "" {
		return v
	}
	return defaultPublicFrontBaseURL
}

// PublicAPIBaseURL 主站 API 公网根地址（OAuth RedirectURI 等）。
func PublicAPIBaseURL() string {
	if v := envOrConfig("HOOTRIX_PUBLIC_API_BASE_URL", "app.MainSite.PublicAPIBaseURL"); v != "" {
		return v
	}
	front := PublicFrontBaseURL()
	if front != "" && !isLoopbackURL(front) {
		return front
	}
	return "http://127.0.0.1:9821"
}

// TraceAppPublicURL Trace 控制台公网入口（单域 /app 或 legacy app.* 子域）。
func TraceAppPublicURL() string {
	if v := envOrConfig("HOOTRIX_TRACE_APP_PUBLIC_URL", "app.MainSite.TraceAppPublicURL"); v != "" {
		return v
	}
	front := PublicFrontBaseURL()
	if front != "" && !isLoopbackURL(front) {
		return front + "/app"
	}
	return "http://127.0.0.1:9824"
}

// TraceCollectorPublicURL Collector 公网根地址（OpenClaw apiUrl 等）。
func TraceCollectorPublicURL() string {
	if v := envOrConfig("HOOTRIX_COLLECTOR_PUBLIC_URL", "app.MainSite.TraceCollectorPublicURL"); v != "" {
		return strings.TrimRight(v, "/") + "/"
	}
	traceApp := TraceAppPublicURL()
	if traceApp != "" && !isLoopbackURL(traceApp) {
		return strings.TrimRight(traceApp, "/") + "/api/"
	}
	return "http://127.0.0.1:9823/"
}

// TraceWebOrigins 浏览器 CORS 允许的 Trace 控制台 Origin 列表。
func TraceWebOrigins() []string {
	seen := make(map[string]struct{})
	var out []string
	add := func(o string) {
		o = strings.TrimSpace(o)
		if o == "" {
			return
		}
		if _, ok := seen[o]; ok {
			return
		}
		seen[o] = struct{}{}
		out = append(out, o)
	}

	add(TraceAppPublicURL())
	add("http://127.0.0.1:9824")
	add("http://localhost:9824")
	add("http://local.app.hootrix.test")
	add("http://local.app.hootrix.test:9080")

	return out
}

func isLoopbackURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	h := strings.ToLower(strings.TrimSpace(u.Hostname()))
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}
