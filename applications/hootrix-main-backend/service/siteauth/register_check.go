package siteauth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
)

const (
	registerCheckMax  = 30
	registerCheckWin  = time.Minute
)

func redisRegisterCheckIPKey(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		ip = "unknown"
	}
	return fmt.Sprintf("hootrix:site:register_check_ip:v1:%s", ip)
}

// CheckRegisterStep validates profile fields, rate-limits, and reports if the email is already registered.
func CheckRegisterStep(ctx context.Context, db *gorm.DB, clientIP, email, displayName string) (emailRegistered bool, apiErr *httpv1.APIError) {
	if resource.Redis == nil {
		return false, &httpv1.APIError{Code: "unavailable", HTTPStatus: 503, MessageEN: "Service temporarily unavailable.", MessageZH: "服务暂不可用。"}
	}
	if apiErr := ValidateUsername(displayName); apiErr != nil {
		return false, apiErr
	}
	if _, err := mail.ParseAddress(strings.TrimSpace(email)); err != nil {
		return false, &httpv1.APIError{
			Code:       "invalid_parameter",
			HTTPStatus: 400,
			MessageEN:  "Invalid email address.",
			MessageZH:  "邮箱格式无效。",
			Details:    map[string]interface{}{"field": "email"},
		}
	}
	key := redisRegisterCheckIPKey(clientIP)
	pipe := resource.Redis.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, registerCheckWin)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not check rate limit.", MessageZH: "无法校验请求频率。"}
	}
	if incr.Val() > registerCheckMax {
		return false, &httpv1.APIError{
			Code:       "rate_limited",
			HTTPStatus: 429,
			MessageEN:  "Too many requests. Please try again later.",
			MessageZH:  "请求过于频繁，请稍后再试。",
		}
	}
	em := normalizeEmail(email)
	var u model.SiteUser
	err := db.Where("email = ?", em).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Lookup failed.", MessageZH: "查询失败。"}
	}
	return true, nil
}
