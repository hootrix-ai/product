package siteoauth

// oauthCredentials 各 OAuth 平台的统一配置读取（env 优先，TOML 兜底）。
type oauthCredentials struct {
	envName        string
	enabledConfig  string
	redirectConfig string
	callbackPath   string
	primaryConfig  string
	primaryEnv     string
	secretConfig   string
	secretEnv      string
}

func (c oauthCredentials) enabled() bool {
	return oauthEnabled(c.envName, c.enabledConfig)
}

func (c oauthCredentials) primary() string {
	return oauthString(c.primaryConfig, c.primaryEnv)
}

func (c oauthCredentials) secret() string {
	return oauthString(c.secretConfig, c.secretEnv)
}

func (c oauthCredentials) redirectURI() string {
	return oauthRedirectURI(c.envName, c.redirectConfig, c.callbackPath)
}

func (c oauthCredentials) configured() bool {
	return c.enabled() && c.primary() != "" && c.secret() != "" && c.redirectURI() != ""
}

var (
	githubOAuth = oauthCredentials{
		envName:        "GITHUB",
		enabledConfig:  "app.MainSite.OAuth.Github.Enabled",
		redirectConfig: "app.MainSite.OAuth.Github.RedirectURI",
		callbackPath:   "github",
		primaryConfig:  "app.MainSite.OAuth.Github.ClientID",
		primaryEnv:     "HOOTRIX_OAUTH_GITHUB_CLIENT_ID",
		secretConfig:   "app.MainSite.OAuth.Github.ClientSecret",
		secretEnv:      "HOOTRIX_OAUTH_GITHUB_CLIENT_SECRET",
	}
	googleOAuth = oauthCredentials{
		envName:        "GOOGLE",
		enabledConfig:  "app.MainSite.OAuth.Google.Enabled",
		redirectConfig: "app.MainSite.OAuth.Google.RedirectURI",
		callbackPath:   "google",
		primaryConfig:  "app.MainSite.OAuth.Google.ClientID",
		primaryEnv:     "HOOTRIX_OAUTH_GOOGLE_CLIENT_ID",
		secretConfig:   "app.MainSite.OAuth.Google.ClientSecret",
		secretEnv:      "HOOTRIX_OAUTH_GOOGLE_CLIENT_SECRET",
	}
	wechatOAuth = oauthCredentials{
		envName:        "WECHAT",
		enabledConfig:  "app.MainSite.OAuth.Wechat.Enabled",
		redirectConfig: "app.MainSite.OAuth.Wechat.RedirectURI",
		callbackPath:   "wechat",
		primaryConfig:  "app.MainSite.OAuth.Wechat.AppID",
		primaryEnv:     "HOOTRIX_OAUTH_WECHAT_APP_ID",
		secretConfig:   "app.MainSite.OAuth.Wechat.AppSecret",
		secretEnv:      "HOOTRIX_OAUTH_WECHAT_APP_SECRET",
	}
	douyinOAuth = oauthCredentials{
		envName:        "DOUYIN",
		enabledConfig:  "app.MainSite.OAuth.Douyin.Enabled",
		redirectConfig: "app.MainSite.OAuth.Douyin.RedirectURI",
		callbackPath:   "douyin",
		primaryConfig:  "app.MainSite.OAuth.Douyin.ClientKey",
		primaryEnv:     "HOOTRIX_OAUTH_DOUYIN_CLIENT_KEY",
		secretConfig:   "app.MainSite.OAuth.Douyin.ClientSecret",
		secretEnv:      "HOOTRIX_OAUTH_DOUYIN_CLIENT_SECRET",
	}
)

// GithubOAuthConfigured 是否已配置 GitHub OAuth（ClientID/Secret/RedirectURI + Enabled）。
func GithubOAuthConfigured() bool { return githubOAuth.configured() }

// GithubOAuthClientID 读取 GitHub OAuth App Client ID。
func GithubOAuthClientID() string { return githubOAuth.primary() }

// GithubOAuthClientSecret 读取 GitHub OAuth App Client Secret。
func GithubOAuthClientSecret() string { return githubOAuth.secret() }

// GithubOAuthRedirectURI 必须与 GitHub OAuth App 中登记的回调 URL 完全一致。
func GithubOAuthRedirectURI() string { return githubOAuth.redirectURI() }

// GoogleOAuthConfigured 是否已配置 Google OAuth。
func GoogleOAuthConfigured() bool { return googleOAuth.configured() }

func GoogleOAuthClientID() string { return googleOAuth.primary() }

func GoogleOAuthClientSecret() string { return googleOAuth.secret() }

func GoogleOAuthRedirectURI() string { return googleOAuth.redirectURI() }

// WechatOAuthConfigured 微信开放平台网站应用 OAuth2（扫码登录）。
func WechatOAuthConfigured() bool { return wechatOAuth.configured() }

func WechatOAuthAppID() string { return wechatOAuth.primary() }

func WechatOAuthAppSecret() string { return wechatOAuth.secret() }

func WechatOAuthRedirectURI() string { return wechatOAuth.redirectURI() }

// DouyinOAuthConfigured 抖音开放平台 OAuth（网站应用）。
func DouyinOAuthConfigured() bool { return douyinOAuth.configured() }

func DouyinOAuthClientKey() string { return douyinOAuth.primary() }

func DouyinOAuthClientSecret() string { return douyinOAuth.secret() }

func DouyinOAuthRedirectURI() string { return douyinOAuth.redirectURI() }
