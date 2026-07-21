package sage

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/service/sage/cfg"
)

type Config = cfg.Config

// LoadConfig loads Sage env config and falls back to MainSite app.toml for collector access.
func LoadConfig() Config {
	c := cfg.LoadConfig()
	if !config.IsReady() {
		return c
	}
	normalizeCollector(&c)
	return c
}

func normalizeCollector(c *Config) {
	explicitURL := strings.TrimSpace(os.Getenv("SAGE_COLLECTOR_BASE_URL"))

	if c.CollectorBaseURL == "" {
		if u := strings.TrimSpace(config.GetString("app.MainSite.TraceCollectorPublicURL")); u != "" {
			c.CollectorBaseURL = strings.TrimRight(u, "/")
		}
	}
	if explicitURL == "" && shouldDefaultLocalCollector(c.CollectorBaseURL) {
		c.CollectorBaseURL = defaultLocalCollectorBaseURL()
	}

	if isLocalCollectorURL(c.CollectorBaseURL) {
		if c.CollectorInternalTok == "" {
			c.CollectorInternalTok = effectiveCollectorInternalToken(resolveCollectorEnvName())
		}
		return
	}

	if c.CollectorInternalTok == "" {
		c.CollectorInternalTok = effectiveCollectorInternalToken(resolveCollectorEnvName())
	}
}

func shouldDefaultLocalCollector(currentURL string) bool {
	if isLocalCollectorURL(currentURL) {
		return false
	}
	if strings.TrimSpace(os.Getenv("SAGE_COLLECTOR_USE_LOCAL")) == "1" {
		return true
	}
	listen := strings.TrimSpace(config.GetString("app.HTTPServer.Listen"))
	return strings.Contains(listen, ":9821") || strings.Contains(listen, "127.0.0.1")
}

func defaultLocalCollectorBaseURL() string {
	port := strings.TrimSpace(os.Getenv("HOOTRIX_COLLECTOR_LOCAL_PORT"))
	if port == "" {
		port = "9823"
	}
	return "http://127.0.0.1:" + port
}

func localCollectorInternalToken() string {
	return effectiveCollectorInternalToken(resolveCollectorEnvName())
}

func resolveRemoteCollectorInternalToken() string {
	return effectiveCollectorInternalToken(resolveCollectorEnvName())
}

// effectiveCollectorInternalToken mirrors trace-collector MainSiteInternalToken():
// env (SAGE / MAIN) → collector app.toml → main-backend app.toml → dev fallback.
func effectiveCollectorInternalToken(collectorEnv string) string {
	if tok := strings.TrimSpace(os.Getenv("SAGE_COLLECTOR_INTERNAL_TOKEN")); tok != "" {
		return tok
	}
	if tok := strings.TrimSpace(os.Getenv("MAIN_API_INTERNAL_TOKEN")); tok != "" {
		return tok
	}
	if tok := readCollectorMainSiteInternalToken(collectorEnv); tok != "" && !isPlaceholderInternalToken(tok) {
		return tok
	}
	if config.IsReady() {
		if tok := strings.TrimSpace(config.GetString("app.MainSite.InternalToken")); tok != "" && !isPlaceholderInternalToken(tok) {
			return tok
		}
	}
	return "dev-internal-token"
}

func isPlaceholderInternalToken(tok string) bool {
	switch strings.TrimSpace(tok) {
	case "", "change-me-in-stack-env", "change-me-internal-token":
		return true
	default:
		return false
	}
}

func resolveCollectorEnvName() string {
	if v := strings.TrimSpace(os.Getenv("HOOTRIX_COLLECTOR_ENV")); v != "" {
		return normalizeCollectorEnvName(v)
	}
	if v := strings.TrimSpace(os.Getenv("HOOTRIX_MAIN_BACKEND_ENV")); v != "" {
		switch normalizeCollectorEnvName(v) {
		case "prod", "test":
			return normalizeCollectorEnvName(v)
		}
		return "dev"
	}
	if config.IsReady() {
		switch strings.ToLower(strings.TrimSpace(config.GetString("app.RunMode"))) {
		case "release":
			return "prod"
		case "test":
			return "test"
		}
	}
	return "dev"
}

func normalizeCollectorEnvName(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "local":
		return "dev"
	case "cloud":
		return "prod"
	case "cloud-test":
		return "test"
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

func readCollectorMainSiteInternalToken(collectorEnv string) string {
	for _, p := range collectorConfigPaths(collectorEnv) {
		if tok := parseMainSiteInternalTokenFromToml(p); tok != "" {
			return tok
		}
	}
	return ""
}

func collectorConfigPaths(collectorEnv string) []string {
	if collectorEnv == "" {
		collectorEnv = "dev"
	}
	rel := filepath.Join("applications", "hootrix-trace-collector", "conf", collectorEnv, "app.toml")
	var out []string
	if root := strings.TrimSpace(os.Getenv("HOOTRIX_REPO_ROOT")); root != "" {
		out = append(out, filepath.Join(root, rel))
	}
	for _, root := range findMonorepoRoots() {
		out = append(out, filepath.Join(root, rel))
	}
	return out
}

func findMonorepoRoots() []string {
	seen := make(map[string]struct{})
	var roots []string
	add := func(dir string) {
		dir = filepath.Clean(dir)
		if dir == "" {
			return
		}
		if _, ok := seen[dir]; ok {
			return
		}
		if _, err := os.Stat(filepath.Join(dir, "applications", "hootrix-trace-collector")); err != nil {
			return
		}
		seen[dir] = struct{}{}
		roots = append(roots, dir)
	}
	if wd, err := os.Getwd(); err == nil {
		dir := wd
		for i := 0; i < 8; i++ {
			add(dir)
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return roots
}

func parseMainSiteInternalTokenFromToml(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	inMainSite := false
	var fallback string
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section := strings.Trim(line, "[]")
			inMainSite = strings.EqualFold(section, "MainSite")
			continue
		}
		if !strings.HasPrefix(line, "InternalToken") {
			continue
		}
		tok := parseTomlQuotedValue(line)
		if tok == "" {
			continue
		}
		if inMainSite {
			return tok
		}
		fallback = tok
	}
	return fallback
}

func parseTomlQuotedValue(line string) string {
	eq := strings.Index(line, "=")
	if eq < 0 {
		return ""
	}
	v := strings.TrimSpace(line[eq+1:])
	v = strings.Trim(v, `"`)
	return strings.TrimSpace(v)
}

func isLocalCollectorURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
