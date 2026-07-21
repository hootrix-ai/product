package router

import (
	"github.com/gin-gonic/gin"

	"hootrix-main-backend/controller"
	"hootrix-main-backend/controller/middleware"
	"hootrix-main-backend/internal/httpv1"
)

// RegisterSiteV1API 主站 `/api/v1` 控制平面路由（§9.2）。
func RegisterSiteV1API(r *gin.Engine) {
	v1 := r.Group("/api/v1")
	v1.Use(httpv1.AcceptLanguage())

	c := controller.NewSiteAPIV1Controller()

	v1.POST("/auth/register/check", GetTypedHandler(c.RegisterCheck))
	v1.POST("/auth/register", GetTypedHandler(c.Register))
	v1.POST("/auth/register/resend-code", GetTypedHandler(c.RegisterResendCode))
	v1.POST("/auth/register/verify", GetTypedHandler(c.RegisterVerify))
	v1.POST("/auth/login", GetTypedHandler(c.Login))
	v1.POST("/auth/login/check-email", GetTypedHandler(c.LoginCheckEmail))
	v1.POST("/auth/login/send-code", GetTypedHandler(c.LoginSendCode))
	v1.POST("/auth/login/verify-code", GetTypedHandler(c.LoginVerifyCode))
	v1.POST("/auth/refresh", GetTypedHandler(c.Refresh))
	v1.POST("/auth/logout", c.Logout)
	v1.GET("/auth/oauth/providers", c.OAuthProviders)
	v1.GET("/auth/oauth/:provider/start", c.OAuthStart)
	v1.GET("/auth/oauth/:provider/callback", c.OAuthCallback)
	v1.POST("/auth/oauth/complete", GetTypedHandler(c.OAuthComplete))
	v1.POST("/auth/forgot-password", GetTypedHandler(c.ForgotPassword))
	v1.POST("/auth/forgot-password/send-code", GetTypedHandler(c.ForgotPasswordSendCode))
	v1.POST("/auth/forgot-password/confirm", GetTypedHandler(c.ForgotPasswordConfirm))
	v1.POST("/auth/reset-password", GetTypedHandler(c.ResetPassword))
	v1.GET("/auth/verify-email", c.VerifyEmail)
	v1.POST("/auth/api-key/introspect", middleware.RequireInternalToken(), c.IntrospectAPIKey)
	v1.POST("/sage/ask", c.SageAsk)

	v1.GET("/public/site-announcements", c.ListPublicSiteAnnouncements)

	v1.POST("/device-auth/sessions", GetTypedHandler(c.CreateDeviceAuthSession))
	v1.GET("/device-auth/sessions/:sessionId", c.PollDeviceAuthSession)

	authz := v1.Group("")
	authz.Use(middleware.BearerAuth())
	authz.GET("/users/me", c.Me)
	authz.GET("/users/me/workspaces", c.MeWorkspaces)
	authz.GET("/users/me/oauth-identities", c.ListOAuthIdentities)
	authz.POST("/users/me/password-reset/send-code", GetTypedHandler(c.PasswordResetSendCode))
	authz.POST("/users/me/password-reset/confirm", GetTypedHandler(c.PasswordResetConfirm))
	authz.POST("/users/me/request-email-verification", c.RequestEmailVerification)

	authz.GET("/users/me/api-keys", c.MeListAPIKeys)
	authz.POST("/users/me/api-keys", GetTypedHandler(c.MeCreateAPIKey))
	authz.PATCH("/users/me/api-keys/:keyPublicId", GetTypedHandler(c.MeUpdateAPIKey))
	authz.DELETE("/users/me/api-keys/:keyPublicId", c.MeDeleteAPIKey)

	authz.POST("/device-auth/sessions/:sessionId/complete", c.CompleteDeviceAuthSession)

	authz.GET("/users/me/credits/balance", c.CreditsBalance)
	authz.GET("/users/me/credits/preflight", c.CreditsPreflight) // 积分预检： 估算所需积分，是否需要充值
	authz.GET("/users/me/credits/ledger", c.CreditsLedger)
	authz.GET("/users/me/credits/meter-rules", c.CreditsMeterRules)
	authz.GET("/users/me/credits/usage", c.CreditsUsage)
	authz.GET("/users/me/credits/packages", c.CreditsPackages)
	authz.POST("/users/me/credits/checkout", GetTypedHandler(c.CreditsCheckout))
	authz.GET("/users/me/credits/orders/:orderId", c.CreditsOrder)
	authz.GET("/users/me/referral", c.MeReferral)

	// Sage — AI observability agent
	authz.POST("/workspaces/:workspaceId/sage/messages", c.SageWorkspaceMessage)      // Sage 工作空间消息： see发送消息到 Sage
	authz.GET("/workspaces/:workspaceId/sage/conversations", c.ListSageConversations) // Sage 工作空间对话列表

	authz.GET("/sage/llm-profiles", c.ListSageLLMProfiles)                      // Sage LLM 配置列表
	authz.GET("/sage/analysis-preview", c.SageAnalysisPreview)                  // Sage 分析预览
	authz.POST("/workspaces/:workspaceId/sage/jobs", c.CreateSageAnalysisJob)   // Sage 创建分析任务
	authz.GET("/sage/jobs/:job_id", c.GetSageAnalysisJob)                       // Sage 分析任务详情
	authz.GET("/sage/jobs/:job_id/result", c.GetSageAnalysisJobResult)          // Sage 分析任务结果
	authz.POST("/sage/jobs/:job_id/cancel", c.CancelSageAnalysisJob)            // Sage 取消分析任务
	authz.POST("/sage/recommendations/:id/actions", c.SageRecommendationAction) // Sage 推荐操作

	authz.POST("/workspaces/:workspaceId/sage/conversations", c.CreateSageConversation)       // Sage 工作空间创建对话
	authz.DELETE("/workspaces/:workspaceId/sage/conversations", c.DeleteAllSageConversations) // Sage 工作空间删除所有对话
	authz.GET("/sage/conversations/:id", c.GetSageConversation)                               // Sage 对话详情
	authz.DELETE("/sage/conversations/:id", c.DeleteSageConversation)                         // Sage 删除对话
	authz.POST("/sage/conversations/:id/messages", c.SageConversationMessage)                 // Sage 对话消息

	internal := v1.Group("/internal/credits")
	internal.Use(middleware.RequireInternalToken())
	internal.GET("/balance/:userPublicID", c.InternalCreditsBalance)
	internal.GET("/meter-rules", c.InternalCreditsMeterRules)
	internal.POST("/consume", GetTypedHandler(c.InternalCreditsConsume))
	internal.GET("/check", c.InternalCreditsCheck)

	internalOps := v1.Group("/internal")
	internalOps.Use(middleware.RequireInternalToken())
	internalOps.POST("/sage/archive", GetTypedHandler(c.InternalSageArchive))
	internalOps.POST("/sage/retention/purge", GetTypedHandler(c.InternalSageArchive))
	internalOps.POST("/sage/retention/clamp-owner", c.InternalSageRetentionClampOwner)
	internalOps.GET("/site-announcements", c.InternalListSiteAnnouncements)
	internalOps.POST("/site-announcements", GetTypedHandler(c.InternalCreateSiteAnnouncement))
	internalOps.PATCH("/site-announcements/:id", GetTypedHandler(c.InternalUpdateSiteAnnouncement))
	internalOps.DELETE("/site-announcements/:id", c.InternalDeleteSiteAnnouncement)

	v1.POST("/webhooks/stripe", c.StripeWebhook)
	v1.POST("/webhooks/wechat-pay", c.WeChatPayWebhook)
	v1.POST("/webhooks/alipay", c.AlipayWebhook)
}
