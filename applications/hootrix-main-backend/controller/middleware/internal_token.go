package middleware

import (
	"os"
	"strings"

	"github.com/gin-gonic/gin"

	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/service/siteapikey"
)

const headerInternalToken = "X-Hootrix-Internal-Token"

func configuredInternalToken() string {
	if v := strings.TrimSpace(os.Getenv("MAIN_API_INTERNAL_TOKEN")); v != "" {
		return v
	}
	return strings.TrimSpace(config.GetString("app.MainSite.InternalToken"))
}

// RequireInternalToken guards service-to-service endpoints (e.g. API key introspect).
// When InternalToken is unset, the check is skipped for local development.
func RequireInternalToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		expected := configuredInternalToken()
		if expected == "" {
			c.Next()
			return
		}
		got := strings.TrimSpace(c.GetHeader(headerInternalToken))
		if got == "" || !siteapikey.ConstantTimeEqual(got, expected) {
			httpv1.WriteError(c, &httpv1.APIError{
				Code:       "forbidden",
				HTTPStatus: 403,
				MessageEN:  "Invalid internal token.",
				MessageZH:  "内部服务令牌无效。",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
