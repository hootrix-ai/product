package middleware

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"hootrix-main-backend/controller"
	"hootrix-main-backend/internal/auth"
	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/context"
	"hootrix-main-backend/internal/errors"
	"hootrix-main-backend/internal/mainsite"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/service/siteauth"
	"hootrix-main-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const mainSiteCORSAllowHeaders = "Authorization, Content-Type, Accept, Accept-Language"
const mainSiteCORSAllowMethods = "GET, POST, PUT, PATCH, DELETE, OPTIONS"

const HeaderXBceRequestID = ""

// MainSiteBrowserCORS 允许主站前端（hootrix.ai 等）跨域访问 api.hootrix.ai。
// 配置 app.MainSite.CORSOrigin：逗号分隔；未配置时从 PublicFrontBaseURL 推导并附带常见主域别名。
func MainSiteBrowserCORS() gin.HandlerFunc {
	allowed := loadMainSiteCORSOrigins()
	return func(c *gin.Context) {
		origin := strings.TrimSpace(c.GetHeader("Origin"))
		if origin != "" && mainSiteOriginAllowed(origin, allowed) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", mainSiteCORSAllowMethods)
			c.Header("Access-Control-Allow-Headers", mainSiteCORSAllowHeaders)
			c.Header("Access-Control-Max-Age", "86400")
			c.Header("Vary", "Origin")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func loadMainSiteCORSOrigins() []string {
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

	raw := strings.TrimSpace(config.GetString("app.MainSite.CORSOrigin"))
	if raw != "" {
		for _, part := range strings.Split(raw, ",") {
			add(part)
		}
	}

	// Trace 控制台与主站共用 JWT /users/me，须允许 Trace 控制台源
	appendDefaultTraceWebOrigins(add)

	if len(out) == 0 {
		front := mainsite.PublicFrontBaseURL()
		if front != "" {
			add(front)
			if u, err := url.Parse(front); err == nil && u.Host != "" {
				host := strings.ToLower(u.Hostname())
				if strings.HasPrefix(host, "www.") {
					add(strings.Replace(front, "://www.", "://", 1))
				} else if !isMainSiteLoopbackWebOrigin(front) {
					add(strings.Replace(front, "://", "://www.", 1))
				}
			}
		}
		traceApp := mainsite.TraceAppPublicURL()
		if traceApp != "" {
			add(traceApp)
		}
	}
	return out
}

func appendDefaultTraceWebOrigins(add func(string)) {
	for _, origin := range mainsite.TraceWebOrigins() {
		add(origin)
	}
}

func mainSiteOriginAllowed(origin string, allowed []string) bool {
	if isMainSiteLoopbackWebOrigin(origin) {
		return true
	}
	for _, a := range allowed {
		if strings.EqualFold(strings.TrimSpace(a), origin) {
			return true
		}
	}
	return false
}

func isMainSiteLoopbackWebOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	h := strings.ToLower(strings.TrimSpace(u.Hostname()))
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}

// CheckAuth 检查是否登陆
func CheckAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头中获取 Authorization 头部  格式 aToken,rToken
		authorization := c.GetHeader("Authorization")
		if authorization == "" {
			controller.AbortWithWriteErrorResponse(c, errors.AuthFail("您未登陆"))
			return
		}
		tokens := strings.Split(authorization, ",")
		if len(tokens) < 2 {
			controller.AbortWithWriteErrorResponse(c, errors.AuthFail("您未登陆"))
			return
		}

		aToken := tokens[0]
		rToken := tokens[1]

		if aToken == "" || rToken == "" {
			controller.AbortWithWriteErrorResponse(c, errors.AuthFail("您未登陆"))
			return
		}

		//token 校验
		mc, err := auth.ValidAccessToken(aToken)

		//因为 token 过期 ，可以进入到 refreshToken 进行判断
		if errors.Is(err, jwt.ErrTokenExpired) {
			//如果解析失败，可能是因为 token 过期 ，可以进入到 refreshToken 进行判断
			newAToken, newRToken, err := auth.RefreshToken(aToken, rToken)
			if err != nil {
				controller.AbortWithWriteErrorResponse(c, err)
				return
			}
			//将新 token 返还给前端
			c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, PUT, OPTIONS")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Writer.Header().Set("newToken", fmt.Sprintf("%s,%s", newAToken, newRToken))
			c.Next()
			return
		} else if err != nil {
			controller.AbortWithWriteErrorResponse(c, errors.AuthFail(err.Error()))
			return
		}

		//传递到 context 中
		appCtx := context.GetAppContext(c)
		if resource.DB != nil {
			if internalID, apiErr := siteauth.ResolveInternalIDByPublicID(resource.DB, mc.UserID); apiErr == nil {
				appCtx.UserID = internalID
			}
		}
		if appCtx.UserID == 0 {
			controller.AbortWithWriteErrorResponse(c, errors.AuthFail("您未登陆"))
			return
		}
		appCtx.Phone = mc.Phone
		appCtx.Email = mc.Email
		context.SetAppContext(c, appCtx)
		c.Next()
	}
}

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader(HeaderXBceRequestID)
		if requestID == "" {
			requestID = utils.GenUUID()
		}

		// 写入appCtx
		appCtx := context.GetAppContext(c)
		appCtx.RequestID = requestID
		context.SetAppContext(c, appCtx)
		c.Next()
	}
}
