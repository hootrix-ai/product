package controller

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/service/siteapikey"
)

func readIntrospectAPIKey(c *gin.Context) string {
	for _, key := range []string{"X-Api-Key", "X-API-Key", "x-api-key"} {
		if v := strings.TrimSpace(c.GetHeader(key)); v != "" {
			return v
		}
	}
	raw := strings.TrimSpace(c.GetHeader("Authorization"))
	const prefix = "Bearer "
	if len(raw) >= len(prefix) && strings.EqualFold(raw[:len(prefix)], prefix) {
		return strings.TrimSpace(raw[len(prefix):])
	}
	return ""
}

// IntrospectAPIKey POST /api/v1/auth/api-key/introspect
func (SiteAPIV1Controller) IntrospectAPIKey(c *gin.Context) {
	rawKey := readIntrospectAPIKey(c)
	if rawKey == "" {
		httpv1.WriteError(c, &httpv1.APIError{
			Code:       "unauthenticated",
			HTTPStatus: 401,
			MessageEN:  "Missing API key.",
			MessageZH:  "缺少 API Key。",
		})
		return
	}

	if resource.DB == nil {
		httpv1.WriteError(c, &httpv1.APIError{
			Code:       "internal",
			HTTPStatus: 500,
			MessageEN:  "Database unavailable.",
			MessageZH:  "数据库不可用。",
		})
		return
	}

	requiredScope := strings.TrimSpace(c.Query("required_scope"))
	var (
		res    *siteapikey.IntrospectResult
		apiErr *httpv1.APIError
	)
	if requiredScope != "" {
		res, apiErr = siteapikey.IntrospectWithRequiredScope(c.Request.Context(), resource.DB, rawKey, requiredScope)
	} else {
		res, apiErr = siteapikey.Introspect(c.Request.Context(), resource.DB, rawKey)
	}
	if apiErr != nil {
		httpv1.WriteError(c, apiErr)
		return
	}

	httpv1.WriteJSON(c, http.StatusOK, gin.H{
		"active":  res.Active,
		"user_id": res.UserID,
		"key_id":  res.KeyID,
		"scopes":  res.Scopes,
	})
}
