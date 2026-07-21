package controller

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"hootrix-main-backend/internal/auth"
	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/context"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/mainsite"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/siteannouncement"
	"hootrix-main-backend/service/siteauth"
	"hootrix-main-backend/service/siteforgotpassword"
	"hootrix-main-backend/service/siteloginotp"
	"hootrix-main-backend/service/siteme"
	"hootrix-main-backend/service/siteoauth"
	"hootrix-main-backend/service/sitepasswordreset"
	"hootrix-main-backend/service/siteregister"
	"hootrix-main-backend/service/sitetokens"
	"hootrix-main-backend/service/siteworkspace"
)

// SiteAPIV1Controller 主站控制平面 API（§9.2 起步：注册 / 登录 / refresh / users/me）。
type SiteAPIV1Controller struct{}

func NewSiteAPIV1Controller() *SiteAPIV1Controller {
	return &SiteAPIV1Controller{}
}

type siteRegisterReq struct {
	Email           string `json:"email" binding:"required,email"`
	Password        string `json:"password" binding:"required"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
	DisplayName     string `json:"display_name" binding:"required"`
	TermsAccepted   bool   `json:"terms_accepted"`
	ReferralCode    string `json:"referral_code"`
}

type siteRegisterCheckReq struct {
	Email       string `json:"email" binding:"required,email"`
	DisplayName string `json:"display_name" binding:"required"`
}

type siteRegisterVerifyReq struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required"`
}

type siteRegisterResendReq struct {
	Email string `json:"email" binding:"required,email"`
}

type siteLoginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type siteLoginCheckEmailReq struct {
	Email string `json:"email" binding:"required,email"`
}

type siteLoginSendCodeReq struct {
	Email string `json:"email" binding:"required,email"`
}

type siteLoginVerifyCodeReq struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required"`
}

type siteRefreshReq struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type siteForgotPasswordReq struct {
	Email string `json:"email" binding:"required,email"`
}

type siteForgotPasswordSendCodeReq struct {
	Email string `json:"email" binding:"required,email"`
}

type siteForgotPasswordConfirmReq struct {
	Email           string `json:"email" binding:"required,email"`
	Code            string `json:"code" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

type siteResetPasswordReq struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

type sitePasswordResetSendCodeReq struct {
	Channel string `json:"channel" binding:"required"`
	Phone   string `json:"phone"`
}

type sitePasswordResetConfirmReq struct {
	Channel         string `json:"channel" binding:"required"`
	Code            string `json:"code" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" binding:"required,min=8"`
}

func (SiteAPIV1Controller) RegisterCheck(c *gin.Context, req *siteRegisterCheckReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	exists, apiErr := siteauth.CheckRegisterStep(c.Request.Context(), resource.DB, c.ClientIP(), req.Email, req.DisplayName)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if exists {
		httpv1.WriteJSON(c, http.StatusOK, gin.H{"status": "email_exists"})
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"status": "ok"})
}

// Register starts signup: stores pending registration and sends email verification code.
func (SiteAPIV1Controller) Register(c *gin.Context, req *siteRegisterReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	locale := httpv1.Locale(c)
	plain, apiErr := siteregister.StartRegistration(
		c.Request.Context(),
		resource.DB,
		req.Email,
		req.Password,
		req.ConfirmPassword,
		req.DisplayName,
		locale,
		req.TermsAccepted,
		req.ReferralCode,
	)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	body := gin.H{"status": "verification_required"}
	if siteregister.ExposeRegisterOtpDev() && plain != "" {
		body["dev_otp"] = plain
	}
	c.JSON(http.StatusAccepted, body)
}

func (SiteAPIV1Controller) RegisterResendCode(c *gin.Context, req *siteRegisterResendReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	plain, apiErr := siteregister.ResendRegistrationCode(c.Request.Context(), req.Email)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	body := gin.H{"status": "accepted"}
	if siteregister.ExposeRegisterOtpDev() && plain != "" {
		body["dev_otp"] = plain
	}
	c.JSON(http.StatusAccepted, body)
}

func (SiteAPIV1Controller) RegisterVerify(c *gin.Context, req *siteRegisterVerifyReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	u, apiErr := siteregister.CompleteRegistration(c.Request.Context(), resource.DB, req.Email, req.Code)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	writeAuthSuccess(c, http.StatusCreated, u)
}

func (SiteAPIV1Controller) Login(c *gin.Context, req *siteLoginReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	u, apiErr := siteauth.Login(resource.DB, req.Email, req.Password)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if err := siteworkspace.EnsureUserHasPersonalWorkspace(resource.DB, u.ID); err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Workspace bootstrap failed.", MessageZH: "工作区初始化失败。"})
		return
	}
	writeAuthSuccess(c, http.StatusOK, u)
}

func (SiteAPIV1Controller) LoginCheckEmail(c *gin.Context, req *siteLoginCheckEmailReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	if apiErr := siteloginotp.CheckEmail(c.Request.Context(), c.ClientIP()); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"status": "ok"})
}

func (SiteAPIV1Controller) LoginSendCode(c *gin.Context, req *siteLoginSendCodeReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	plain, apiErr := siteloginotp.SendLoginCode(c.Request.Context(), resource.DB, req.Email)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	body := gin.H{"status": "accepted"}
	if siteloginotp.ExposeLoginOtpDev() && plain != "" {
		body["dev_otp"] = plain
	}
	c.JSON(http.StatusAccepted, body)
}

func (SiteAPIV1Controller) LoginVerifyCode(c *gin.Context, req *siteLoginVerifyCodeReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	u, apiErr := siteloginotp.VerifyLoginCode(c.Request.Context(), resource.DB, req.Email, req.Code)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if err := siteworkspace.EnsureUserHasPersonalWorkspace(resource.DB, u.ID); err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Workspace bootstrap failed.", MessageZH: "工作区初始化失败。"})
		return
	}
	writeAuthSuccess(c, http.StatusOK, u)
}

func (SiteAPIV1Controller) Refresh(c *gin.Context, req *siteRefreshReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	if na, nr, expIn, err := auth.MainSiteRefreshFromRefreshToken(req.RefreshToken); err == nil {
		httpv1.WriteJSON(c, http.StatusOK, gin.H{
			"access_token":  na,
			"refresh_token": nr,
			"token_type":    "Bearer",
			"expires_in":    expIn,
		})
		return
	}
	if strings.TrimSpace(req.AccessToken) != "" {
		na, nr, err := auth.RefreshToken(req.AccessToken, req.RefreshToken)
		if err == nil {
			httpv1.WriteJSON(c, http.StatusOK, gin.H{
				"access_token":  na,
				"refresh_token": nr,
				"token_type":    "Bearer",
				"expires_in":    int((time.Duration(config.JwtATokenExpire()) * time.Minute).Seconds()),
			})
			return
		}
	}
	httpv1.WriteError(c, &httpv1.APIError{
		Code:       "invalid_token",
		HTTPStatus: http.StatusUnauthorized,
		MessageEN:  "Could not refresh session.",
		MessageZH:  "无法刷新会话。",
	})
}

func (SiteAPIV1Controller) Logout(c *gin.Context) {
	// §9.2：首期无 refresh 吊销表时仍返回 204；客户端必须丢弃 access/refresh。
	// 后续可在此解析可选 body（如 refresh_token）写入 Redis 黑名单或 PG 吊销记录。
	c.Status(http.StatusNoContent)
}

func (SiteAPIV1Controller) OAuthProviders(c *gin.Context) {
	httpv1.WriteJSON(c, http.StatusOK, gin.H{
		"providers": []gin.H{
			{"id": "github", "enabled": siteoauth.GithubOAuthConfigured()},
			{"id": "google", "enabled": siteoauth.GoogleOAuthConfigured()},
			{"id": "wechat", "enabled": siteoauth.WechatOAuthConfigured()},
			{"id": "douyin", "enabled": siteoauth.DouyinOAuthConfigured()},
		},
	})
}

func (SiteAPIV1Controller) Me(c *gin.Context) {
	uid := context.GetAppContext(c).UserID
	u, apiErr := siteauth.GetByID(resource.DB, uid)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	payload, apiErr := siteme.BuildMePayload(resource.DB, u)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, payload)
}

func (SiteAPIV1Controller) MeWorkspaces(c *gin.Context) {
	uid := context.GetAppContext(c).UserID
	_ = siteworkspace.EnsureUserHasPersonalWorkspace(resource.DB, uid)
	list, apiErr := siteworkspace.ListByUser(resource.DB, uid)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"workspaces": list})
}

func (SiteAPIV1Controller) ListOAuthIdentities(c *gin.Context) {
	uid := context.GetAppContext(c).UserID
	var rows []model.SiteOAuthIdentity
	if err := resource.DB.Where("user_id = ?", uid).Order("provider asc, id asc").Find(&rows).Error; err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"})
		return
	}
	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		out = append(out, gin.H{
			"id":           strconv.FormatUint(r.ID, 10),
			"provider":     r.Provider,
			"subject_hint": maskOAuthSubject(r.Subject),
			"email":        r.Email,
			"linked_at":    r.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"identities": out})
}

func (SiteAPIV1Controller) PasswordResetSendCode(c *gin.Context, req *sitePasswordResetSendCodeReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	uid := context.GetAppContext(c).UserID
	ch := strings.TrimSpace(strings.ToLower(req.Channel))
	plain, apiErr := sitepasswordreset.SendPasswordResetOTP(c.Request.Context(), resource.DB, uid, ch, req.Phone)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	body := gin.H{"status": "accepted"}
	if config.GetBool("app.MainSite.ExposePasswordResetOtp") && plain != "" {
		body["dev_otp"] = plain
	}
	c.JSON(http.StatusAccepted, body)
}

func (SiteAPIV1Controller) PasswordResetConfirm(c *gin.Context, req *sitePasswordResetConfirmReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	uid := context.GetAppContext(c).UserID
	ch := strings.TrimSpace(strings.ToLower(req.Channel))
	if apiErr := sitepasswordreset.ConfirmPasswordResetOTP(c.Request.Context(), resource.DB, uid, ch, req.Code, req.NewPassword, req.ConfirmPassword); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	c.Status(http.StatusNoContent)
}

func (SiteAPIV1Controller) ForgotPassword(c *gin.Context, req *siteForgotPasswordReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	plain, apiErr := sitetokens.RequestPasswordReset(resource.DB, req.Email)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	body := gin.H{"status": "accepted"}
	if config.GetBool("app.MainSite.ExposePasswordResetToken") && plain != "" {
		body["reset_token"] = plain
	}
	c.JSON(http.StatusAccepted, body)
}

func (SiteAPIV1Controller) ForgotPasswordSendCode(c *gin.Context, req *siteForgotPasswordSendCodeReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	plain, apiErr := siteforgotpassword.SendResetCode(c.Request.Context(), resource.DB, req.Email)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	body := gin.H{"status": "accepted"}
	if siteforgotpassword.ExposeResetOtpDev() && plain != "" {
		body["dev_otp"] = plain
	}
	c.JSON(http.StatusAccepted, body)
}

func (SiteAPIV1Controller) ForgotPasswordConfirm(c *gin.Context, req *siteForgotPasswordConfirmReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	if apiErr := siteforgotpassword.ConfirmReset(
		c.Request.Context(),
		resource.DB,
		req.Email,
		req.Code,
		req.NewPassword,
		req.ConfirmPassword,
	); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	c.Status(http.StatusNoContent)
}

func (SiteAPIV1Controller) ResetPassword(c *gin.Context, req *siteResetPasswordReq) {
	if req == nil {
		httpv1.WriteError(c, httpv1.ErrInvalidJSONBody())
		return
	}
	if apiErr := sitetokens.CompletePasswordReset(resource.DB, req.Token, req.NewPassword); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	c.Status(http.StatusNoContent)
}

func (SiteAPIV1Controller) VerifyEmail(c *gin.Context) {
	token := strings.TrimSpace(c.Query("token"))
	if token == "" {
		httpv1.WriteError(c, &httpv1.APIError{
			Code:       "invalid_parameter",
			HTTPStatus: http.StatusBadRequest,
			MessageEN:  "token query is required.",
			MessageZH:  "缺少 token 参数。",
			Details:    map[string]interface{}{"field": "token"},
		})
		return
	}
	if apiErr := sitetokens.VerifyEmailToken(resource.DB, token); apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	loc := httpv1.Locale(c)
	if loc != "zh-CN" {
		loc = "en"
	}
	c.Redirect(http.StatusFound, mainsite.PublicFrontBaseURL()+"/login?email_verified=1&set_locale="+url.QueryEscape(loc))
}

func (SiteAPIV1Controller) RequestEmailVerification(c *gin.Context) {
	uid := context.GetAppContext(c).UserID
	plain, apiErr := sitetokens.IssueEmailVerificationToken(resource.DB, uid)
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}
	if plain == "" {
		c.Status(http.StatusNoContent)
		return
	}
	body := gin.H{"status": "accepted"}
	if config.GetBool("app.MainSite.ExposeEmailVerificationToken") {
		body["verification_token"] = plain
	}
	c.JSON(http.StatusAccepted, body)
}

func (SiteAPIV1Controller) ListPublicSiteAnnouncements(c *gin.Context) {
	locale := httpv1.Locale(c)
	rows, err := siteannouncement.ListActiveForLocale(resource.DB, locale)
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{
			Code:       "internal",
			HTTPStatus: http.StatusInternalServerError,
			MessageEN:  "Failed to load announcements.",
			MessageZH:  "加载通告失败。",
		})
		return
	}
	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		out = append(out, gin.H{
			"id":            r.ID,
			"tag_type":      r.TagType,
			"tag_text":      r.TagText,
			"tag_image_url": r.TagImageURL,
			"message":       r.Message,
			"target_url":    r.TargetURL,
			"is_external":   r.IsExternal,
		})
	}
	httpv1.WriteJSON(c, http.StatusOK, gin.H{"announcements": out})
}

func writeAuthSuccess(c *gin.Context, status int, u *model.SiteUser) {
	email := ""
	if u.Email != nil {
		email = *u.Email
	}
	at, rt, expIn, err := auth.GenMainSiteTokens(u.PublicID, email, "")
	if err != nil {
		httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Token issue failed.", MessageZH: "签发令牌失败。"})
		return
	}
	httpv1.WriteJSON(c, status, gin.H{
		"user":          siteauth.UserToPublic(u),
		"access_token":  at,
		"refresh_token": rt,
		"token_type":    "Bearer",
		"expires_in":    expIn,
	})
}

func maskOAuthSubject(subject string) string {
	s := strings.TrimSpace(subject)
	if s == "" {
		return ""
	}
	if len(s) <= 4 {
		return "****"
	}
	return "…" + s[len(s)-4:]
}
