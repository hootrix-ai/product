package siteoauth

import (
	"os"
	"strings"

	"hootrix-main-backend/internal/envcfg"
	"hootrix-main-backend/internal/mainsite"
)

// OAuth env vars (override app.MainSite.OAuth.* in TOML):
//
//	GitHub:  HOOTRIX_OAUTH_GITHUB_ENABLED, _CLIENT_ID, _CLIENT_SECRET, _REDIRECT_URI
//	Google:  HOOTRIX_OAUTH_GOOGLE_ENABLED, _CLIENT_ID, _CLIENT_SECRET, _REDIRECT_URI
//	Wechat:  HOOTRIX_OAUTH_WECHAT_ENABLED, _APP_ID, _APP_SECRET, _REDIRECT_URI
//	Douyin:  HOOTRIX_OAUTH_DOUYIN_ENABLED, _CLIENT_KEY, _CLIENT_SECRET, _REDIRECT_URI
//
// Redirect URI priority:
//  1. HOOTRIX_OAUTH_{PROVIDER}_REDIRECT_URI
//  2. {HOOTRIX_PUBLIC_API_BASE_URL}/api/v1/auth/oauth/{provider}/callback when env is set
//  3. app.MainSite.OAuth.*.RedirectURI in TOML
//  4. {PublicAPIBaseURL}/api/v1/auth/oauth/{provider}/callback

func oauthEnabled(provider, configKey string) bool {
	return envcfg.EnvOrConfigBool(configKey, "HOOTRIX_OAUTH_"+provider+"_ENABLED")
}

func oauthString(configKey string, envKeys ...string) string {
	return strings.TrimSpace(envcfg.EnvOrConfig(configKey, envKeys...))
}

func oauthRedirectURI(provider, configKey, pathSegment string) string {
	if v := strings.TrimSpace(os.Getenv("HOOTRIX_OAUTH_" + provider + "_REDIRECT_URI")); v != "" {
		return v
	}
	if strings.TrimSpace(os.Getenv("HOOTRIX_PUBLIC_API_BASE_URL")) != "" {
		if u := oauthCallbackFromAPIBase(mainsite.PublicAPIBaseURL(), pathSegment); u != "" {
			return u
		}
	}
	if v := strings.TrimSpace(envcfg.EnvOrConfig(configKey)); v != "" {
		return v
	}
	return oauthCallbackFromAPIBase(mainsite.PublicAPIBaseURL(), pathSegment)
}

func oauthCallbackFromAPIBase(base, pathSegment string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		return ""
	}
	return base + "/api/v1/auth/oauth/" + pathSegment + "/callback"
}
