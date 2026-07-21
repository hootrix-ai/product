package controller

import (
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/mainsite"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/siteauth"
	"hootrix-main-backend/service/siteoauth"
	"hootrix-main-backend/service/sitereferral"
	"hootrix-main-backend/service/siteworkspace"
)

type oauthCompleteReq struct {
	CompletionCode string `json:"completion_code" binding:"required"`
}

func oauthRedirectLoginError(c *gin.Context, locale, errCode string) {
	if locale != "zh-CN" {
		locale = "en"
	}
	u := mainsite.PublicFrontBaseURL() + "/login?oauth_error=" + url.QueryEscape(errCode) + "&set_locale=" + url.QueryEscape(locale)
	c.Redirect(http.StatusFound, u)
}

func oauthLocaleFromQuery(c *gin.Context) string {
	locale := strings.TrimSpace(c.Query("locale"))
	if locale != "zh-CN" {
		locale = httpv1.Locale(c)
		if locale != "zh-CN" {
			locale = "en"
		}
	}
	return locale
}

func oauthReturnToFromQuery(c *gin.Context) string {
	raw := strings.TrimSpace(c.Query("return_to"))
	if raw == "" {
		return ""
	}
	decoded, err := url.QueryUnescape(raw)
	if err != nil {
		decoded = raw
	}
	s := strings.TrimSpace(decoded)
	if !strings.HasPrefix(s, "/") || strings.HasPrefix(s, "//") || strings.Contains(s, "://") {
		return ""
	}
	if strings.HasPrefix(s, "/login") || strings.HasPrefix(s, "/register") {
		return ""
	}
	prefixes := []string{"/settings", "/docs", "/product", "/pricing", "/legal", "/connect"}
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return s
		}
	}
	return ""
}

func oauthReferralFromQuery(c *gin.Context) string {
	ref := strings.TrimSpace(c.Query("ref"))
	if ref == "" {
		ref = strings.TrimSpace(c.Query("referral_code"))
	}
	return ref
}

func oauthSaveStateAndRedirect(c *gin.Context, loc string) bool {
	locale := oauthLocaleFromQuery(c)
	returnTo := oauthReturnToFromQuery(c)
	referralCode := oauthReferralFromQuery(c)
	state, err := siteoauth.RandomHex(16)
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "State generation failed.", MessageZH: "状态生成失败。"})
		return false
	}
	if err := siteoauth.SaveOAuthState(c.Request.Context(), state, locale, returnTo, referralCode); err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not start OAuth.", MessageZH: "无法启动 OAuth。"})
		return false
	}
	u, err := url.Parse(loc)
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Invalid redirect.", MessageZH: "重定向地址无效。"})
		return false
	}
	q := u.Query()
	q.Set("state", state)
	u.RawQuery = q.Encode()
	c.Redirect(http.StatusFound, u.String())
	return true
}

func oauthConsumeState(c *gin.Context, state string) (locale string, returnTo string, referralCode string, ok bool) {
	loc, ret, ref, err := siteoauth.ConsumeOAuthState(c.Request.Context(), state)
	if err == redis.Nil {
		oauthRedirectLoginError(c, httpv1.Locale(c), "state_invalid")
		return "", "", "", false
	}
	if err != nil {
		oauthRedirectLoginError(c, loc, "state_invalid")
		return "", "", "", false
	}
	if loc != "zh-CN" {
		loc = "en"
	}
	return loc, ret, ref, true
}

func oauthBootstrapNewUser(c *gin.Context, u *model.SiteUser, referralCode string) {
	if u == nil {
		return
	}
	if apiErr := sitereferral.FinalizeNewUserSignup(c.Request.Context(), resource.DB, u, referralCode); apiErr != nil {
		log.Printf("[oauth] new user credit bootstrap failed user=%s: %s", u.PublicID, apiErr.Code)
	}
}

func oauthRedirectSuccess(c *gin.Context, locale string, userID uint64, returnTo string) {
	if err := siteworkspace.EnsureUserHasPersonalWorkspace(resource.DB, userID); err != nil {
		oauthRedirectLoginError(c, locale, "internal")
		return
	}
	comp, err := siteoauth.RandomHex(24)
	if err != nil {
		oauthRedirectLoginError(c, locale, "internal")
		return
	}
	if err := siteoauth.SaveCompletionCode(c.Request.Context(), comp, userID); err != nil {
		oauthRedirectLoginError(c, locale, "internal")
		return
	}
	redir := mainsite.PublicFrontBaseURL() + "/login?oauth_complete=" + url.QueryEscape(comp) + "&set_locale=" + url.QueryEscape(locale)
	if strings.TrimSpace(returnTo) != "" {
		redir += "&return_to=" + url.QueryEscape(returnTo)
	}
	c.Redirect(http.StatusFound, redir)
}

// OAuthStart 跳转至 IdP 授权页。
func (SiteAPIV1Controller) OAuthStart(c *gin.Context) {
	provider := strings.ToLower(strings.TrimSpace(c.Param("provider")))
	switch provider {
	case "github":
		if !siteoauth.GithubOAuthConfigured() {
			httpv1.WriteError(c, &httpv1.APIError{Code: "oauth_disabled", HTTPStatus: 503, MessageEN: "GitHub OAuth is not configured.", MessageZH: "GitHub OAuth 未配置。"})
			return
		}
		q := url.Values{}
		q.Set("client_id", siteoauth.GithubOAuthClientID())
		q.Set("redirect_uri", siteoauth.GithubOAuthRedirectURI())
		q.Set("scope", "read:user user:email")
		loc := "https://github.com/login/oauth/authorize?" + q.Encode()
		_ = oauthSaveStateAndRedirect(c, loc)
		return
	case "google":
		if !siteoauth.GoogleOAuthConfigured() {
			httpv1.WriteError(c, &httpv1.APIError{Code: "oauth_disabled", HTTPStatus: 503, MessageEN: "Google OAuth is not configured.", MessageZH: "Google OAuth 未配置。"})
			return
		}
		q := url.Values{}
		q.Set("client_id", siteoauth.GoogleOAuthClientID())
		q.Set("redirect_uri", siteoauth.GoogleOAuthRedirectURI())
		q.Set("response_type", "code")
		q.Set("scope", "openid email profile")
		q.Set("prompt", "select_account")
		loc := "https://accounts.google.com/o/oauth2/v2/auth?" + q.Encode()
		_ = oauthSaveStateAndRedirect(c, loc)
		return
	case "wechat":
		if !siteoauth.WechatOAuthConfigured() {
			httpv1.WriteError(c, &httpv1.APIError{Code: "oauth_disabled", HTTPStatus: 503, MessageEN: "WeChat OAuth is not configured.", MessageZH: "微信 OAuth 未配置。"})
			return
		}
		locale := oauthLocaleFromQuery(c)
		returnTo := oauthReturnToFromQuery(c)
		referralCode := oauthReferralFromQuery(c)
		state, err := siteoauth.RandomHex(16)
		if err != nil {
			httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "State generation failed.", MessageZH: "状态生成失败。"})
			return
		}
		if err := siteoauth.SaveOAuthState(c.Request.Context(), state, locale, returnTo, referralCode); err != nil {
			httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not start OAuth.", MessageZH: "无法启动 OAuth。"})
			return
		}
		loc := "https://open.weixin.qq.com/connect/qrconnect?appid=" + url.QueryEscape(siteoauth.WechatOAuthAppID()) +
			"&redirect_uri=" + url.QueryEscape(siteoauth.WechatOAuthRedirectURI()) +
			"&response_type=code&scope=snsapi_login&state=" + url.QueryEscape(state) + "#wechat_redirect"
		c.Redirect(http.StatusFound, loc)
		return
	case "douyin":
		if !siteoauth.DouyinOAuthConfigured() {
			httpv1.WriteError(c, &httpv1.APIError{Code: "oauth_disabled", HTTPStatus: 503, MessageEN: "Douyin OAuth is not configured.", MessageZH: "抖音 OAuth 未配置。"})
			return
		}
		q := url.Values{}
		q.Set("client_key", siteoauth.DouyinOAuthClientKey())
		q.Set("response_type", "code")
		q.Set("scope", "user_info")
		q.Set("redirect_uri", siteoauth.DouyinOAuthRedirectURI())
		loc := "https://open.douyin.com/platform/oauth/connect?" + q.Encode()
		_ = oauthSaveStateAndRedirect(c, loc)
		return
	default:
		httpv1.WriteError(c, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "Unknown OAuth provider.", MessageZH: "不支持的 OAuth 渠道。"})
	}
}

// OAuthCallback IdP 回调：换票、建号/绑定、重定向前端携带一次性 completion_code。
func (SiteAPIV1Controller) OAuthCallback(c *gin.Context) {
	provider := strings.ToLower(strings.TrimSpace(c.Param("provider")))
	if oerr := strings.TrimSpace(c.Query("error")); oerr != "" {
		loc := httpv1.Locale(c)
		oauthRedirectLoginError(c, loc, "access_denied")
		return
	}
	state := strings.TrimSpace(c.Query("state"))
	code := strings.TrimSpace(c.Query("code"))
	if state == "" || code == "" {
		oauthRedirectLoginError(c, httpv1.Locale(c), "invalid_callback")
		return
	}
	locale, returnTo, referralCode, ok := oauthConsumeState(c, state)
	if !ok {
		return
	}

	switch provider {
	case "github":
		if !siteoauth.GithubOAuthConfigured() {
			oauthRedirectLoginError(c, locale, "oauth_disabled")
			return
		}
		email, ghID, ghLogin, exErr := siteoauth.ExchangeGitHubCode(
			c.Request.Context(),
			code,
			siteoauth.GithubOAuthRedirectURI(),
			siteoauth.GithubOAuthClientID(),
			siteoauth.GithubOAuthClientSecret(),
		)
		if exErr != nil {
			oauthRedirectLoginError(c, locale, "github_exchange_failed")
			return
		}
		u, isNew, apiErr := siteoauth.UpsertGitHubUser(resource.DB, ghID, ghLogin, email, locale)
		if apiErr != nil {
			oauthRedirectLoginError(c, locale, apiErr.Code)
			return
		}
		if isNew {
			oauthBootstrapNewUser(c, u, referralCode)
		}
		oauthRedirectSuccess(c, locale, u.ID, returnTo)
	case "google":
		if !siteoauth.GoogleOAuthConfigured() {
			oauthRedirectLoginError(c, locale, "oauth_disabled")
			return
		}
		email, sub, name, exErr := siteoauth.ExchangeGoogleCode(
			c.Request.Context(),
			code,
			siteoauth.GoogleOAuthRedirectURI(),
			siteoauth.GoogleOAuthClientID(),
			siteoauth.GoogleOAuthClientSecret(),
		)
		if exErr != nil {
			if strings.EqualFold(config.GetString("app.RunMode"), "dev") {
				log.Printf("[oauth/google] exchange failed (redirect_uri=%s): %v", siteoauth.GoogleOAuthRedirectURI(), exErr)
			}
			oauthRedirectLoginError(c, locale, siteoauth.GoogleOAuthExchangeErrorCode(exErr))
			return
		}
		u, isNew, apiErr := siteoauth.UpsertOAuthUser(resource.DB, "google", sub, email, name, locale)
		if apiErr != nil {
			oauthRedirectLoginError(c, locale, apiErr.Code)
			return
		}
		if isNew {
			oauthBootstrapNewUser(c, u, referralCode)
		}
		oauthRedirectSuccess(c, locale, u.ID, returnTo)
	case "wechat":
		if !siteoauth.WechatOAuthConfigured() {
			oauthRedirectLoginError(c, locale, "oauth_disabled")
			return
		}
		sub, nick, exErr := siteoauth.ExchangeWechatCode(c.Request.Context(), code, siteoauth.WechatOAuthAppID(), siteoauth.WechatOAuthAppSecret())
		if exErr != nil {
			oauthRedirectLoginError(c, locale, "oauth_exchange_failed")
			return
		}
		u, isNew, apiErr := siteoauth.UpsertOAuthUser(resource.DB, "wechat", sub, "", nick, locale)
		if apiErr != nil {
			oauthRedirectLoginError(c, locale, apiErr.Code)
			return
		}
		if isNew {
			oauthBootstrapNewUser(c, u, referralCode)
		}
		oauthRedirectSuccess(c, locale, u.ID, returnTo)
	case "douyin":
		if !siteoauth.DouyinOAuthConfigured() {
			oauthRedirectLoginError(c, locale, "oauth_disabled")
			return
		}
		sub, nick, exErr := siteoauth.ExchangeDouyinCode(
			c.Request.Context(),
			code,
			siteoauth.DouyinOAuthRedirectURI(),
			siteoauth.DouyinOAuthClientKey(),
			siteoauth.DouyinOAuthClientSecret(),
		)
		if exErr != nil {
			oauthRedirectLoginError(c, locale, "oauth_exchange_failed")
			return
		}
		u, isNew, apiErr := siteoauth.UpsertOAuthUser(resource.DB, "douyin", sub, "", nick, locale)
		if apiErr != nil {
			oauthRedirectLoginError(c, locale, apiErr.Code)
			return
		}
		if isNew {
			oauthBootstrapNewUser(c, u, referralCode)
		}
		oauthRedirectSuccess(c, locale, u.ID, returnTo)
	default:
		oauthRedirectLoginError(c, locale, "unknown_provider")
	}
}

// OAuthComplete 用一次性码换取 JWT（避免 token 出现在浏览器 Referer）。
func (SiteAPIV1Controller) OAuthComplete(c *gin.Context, req *oauthCompleteReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	uid, err := siteoauth.ConsumeCompletionUserID(c.Request.Context(), strings.TrimSpace(req.CompletionCode))
	if err == redis.Nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "invalid_token", HTTPStatus: 400, MessageEN: "Invalid or expired OAuth completion code.", MessageZH: "OAuth 一次性码无效或已过期。"})
		return
	}
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not complete OAuth.", MessageZH: "无法完成 OAuth。"})
		return
	}
	u, apiErr := siteauth.GetByID(resource.DB, uid)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	writeAuthSuccess(c, http.StatusOK, u)
}
