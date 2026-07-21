package siteapikey

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
)

const (
	introspectRateLimitMax = 120
	introspectRateWindow   = time.Minute
)

// IntrospectResult is returned when an API key is active.
type IntrospectResult struct {
	Active bool
	UserID string // users.public_id
	KeyID  string
	Scopes []string
}

func hashAPIKey(raw string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(raw)))
	return hex.EncodeToString(sum[:])
}

func introspectRateKey(hash string) string {
	return fmt.Sprintf("hootrix:api_key_introspect:v1:%s", hash)
}

func checkIntrospectRateLimit(ctx context.Context, secretHash string) *httpv1.APIError {
	if resource.Redis == nil {
		return nil
	}
	key := introspectRateKey(secretHash)
	n, err := resource.Redis.Incr(ctx, key).Result()
	if err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not check rate limit.", MessageZH: "无法校验请求频率。"}
	}
	if n == 1 {
		_ = resource.Redis.Expire(ctx, key, introspectRateWindow).Err()
	}
	if n > introspectRateLimitMax {
		return &httpv1.APIError{Code: "rate_limited", HTTPStatus: 429, MessageEN: "Too many introspection requests.", MessageZH: "自省请求过于频繁。"}
	}
	return nil
}

// Introspect validates a raw API key and returns the owning platform user id.
// user_id = created_by_user_id; workspace_id is intentionally omitted.
func Introspect(ctx context.Context, db *gorm.DB, rawKey string) (*IntrospectResult, *httpv1.APIError) {
	if db == nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Database unavailable.", MessageZH: "数据库不可用。"}
	}
	rawKey = strings.TrimSpace(rawKey)
	if rawKey == "" || !strings.HasPrefix(rawKey, keyPrefix) {
		return nil, &httpv1.APIError{Code: "unauthenticated", HTTPStatus: 401, MessageEN: "Invalid API key.", MessageZH: "API Key 无效。"}
	}
	hash := hashAPIKey(rawKey)
	if apiErr := checkIntrospectRateLimit(ctx, hash); apiErr != nil {
		return nil, apiErr
	}

	var k model.SiteAPIKey
	err := db.Where("secret_hash = ?", hash).First(&k).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &httpv1.APIError{Code: "unauthenticated", HTTPStatus: 401, MessageEN: "Invalid API key.", MessageZH: "API Key 无效。"}
		}
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	if k.RevokedAt != nil {
		return nil, &httpv1.APIError{Code: "unauthenticated", HTTPStatus: 401, MessageEN: "API key revoked.", MessageZH: "API Key 已吊销。"}
	}

	now := time.Now().UTC()
	_ = db.Model(&k).Update("last_used_at", now).Error

	var u model.SiteUser
	if err := db.First(&u, k.CreatedByUserID).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "User lookup failed.", MessageZH: "用户查询失败。"}
	}

	return &IntrospectResult{
		Active: true,
		UserID: u.PublicID,
		KeyID:  k.PublicID,
		Scopes: ParseScopes(k.Scopes),
	}, nil
}

// IntrospectWithRequiredScope validates the key and ensures it carries requiredScope.
func IntrospectWithRequiredScope(ctx context.Context, db *gorm.DB, rawKey, requiredScope string) (*IntrospectResult, *httpv1.APIError) {
	res, apiErr := Introspect(ctx, db, rawKey)
	if apiErr != nil {
		return nil, apiErr
	}
	if !HasScope(res.Scopes, requiredScope) {
		return nil, &httpv1.APIError{Code: "forbidden", HTTPStatus: 403, MessageEN: "API key scope insufficient.", MessageZH: "API Key 权限不足。"}
	}
	return res, nil
}

// ConstantTimeEqual compares two strings in constant time.
func ConstantTimeEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
