package httpv1

import (
	"strings"

	"github.com/gin-gonic/gin"
)

const ctxLocaleKey = "hootrix.locale"

// AcceptLanguage 解析 `Accept-Language`（§9.1），仅产出 `en` 或 `zh-CN`。
func AcceptLanguage() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(ctxLocaleKey, pickLocale(c.GetHeader("Accept-Language")))
		c.Next()
	}
}

func pickLocale(header string) string {
	h := strings.ToLower(strings.TrimSpace(header))
	if strings.Contains(h, "zh-cn") || strings.HasPrefix(h, "zh-hans") || strings.Contains(h, "zh_cn") {
		return "zh-CN"
	}
	return "en"
}

// Locale 返回当前请求的文案语言（`en` | `zh-CN`）。
func Locale(c *gin.Context) string {
	v, ok := c.Get(ctxLocaleKey)
	if !ok {
		return "en"
	}
	s, _ := v.(string)
	if s == "zh-CN" {
		return "zh-CN"
	}
	return "en"
}
