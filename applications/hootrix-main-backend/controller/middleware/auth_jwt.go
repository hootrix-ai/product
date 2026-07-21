package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"hootrix-main-backend/internal/auth"
	"hootrix-main-backend/internal/context"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/service/siteauth"
)

// MainSiteBearerAuth 主站 `/api/v1`：仅校验 `Authorization: Bearer <access>`（与旧版逗号双 token 头分离）。
func BearerAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader("Authorization")
		if raw == "" {
			httpv1.WriteError(c, &httpv1.APIError{
				Code:       "unauthenticated",
				HTTPStatus: 401,
				MessageEN:  "Missing bearer token.",
				MessageZH:  "缺少 Bearer 令牌。",
			})
			c.Abort()
			return
		}
		raw = strings.TrimSpace(raw)
		const prefix = "Bearer "
		if !strings.HasPrefix(strings.ToLower(raw), strings.ToLower(prefix)) {
			httpv1.WriteError(c, &httpv1.APIError{
				Code:       "unauthenticated",
				HTTPStatus: 401,
				MessageEN:  "Authorization header must be Bearer token.",
				MessageZH:  "Authorization 须为 Bearer 令牌。",
			})
			c.Abort()
			return
		}
		token := strings.TrimSpace(raw[len(prefix):])
		if token == "" {
			httpv1.WriteError(c, &httpv1.APIError{
				Code:       "unauthenticated",
				HTTPStatus: 401,
				MessageEN:  "Missing bearer token.",
				MessageZH:  "缺少 Bearer 令牌。",
			})
			c.Abort()
			return
		}
		claims, err := auth.ValidAccessToken(token)
		if err != nil {
			httpv1.WriteError(c, &httpv1.APIError{
				Code:       "unauthenticated",
				HTTPStatus: 401,
				MessageEN:  "Invalid or expired access token.",
				MessageZH:  "访问令牌无效或已过期。",
			})
			c.Abort()
			return
		}
		if resource.DB == nil {
			httpv1.WriteError(c, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Database unavailable.", MessageZH: "数据库不可用。"})
			c.Abort()
			return
		}
		internalID, apiErr := siteauth.ResolveInternalIDByPublicID(resource.DB, claims.UserID)
		if apiErr != nil {
			httpv1.WriteError(c, apiErr)
			c.Abort()
			return
		}
		appCtx := context.GetAppContext(c)
		appCtx.UserID = internalID
		appCtx.Email = claims.Email
		appCtx.Phone = claims.Phone
		context.SetAppContext(c, appCtx)
		c.Next()
	}
}
