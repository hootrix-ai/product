package sitepasswordreset

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/siteauth"
)

const (
	ChannelEmail = "email"
	ChannelPhone = "phone"
)

func redisOTPKey(channel string, userID uint64) string {
	return fmt.Sprintf("hootrix:site:pwd_otp:v1:%s:%d", channel, userID)
}

func redisCDKey(channel string, userID uint64) string {
	return fmt.Sprintf("hootrix:site:pwd_otp_cd:v1:%s:%d", channel, userID)
}

func hashOTP(userID uint64, channel, code string) string {
	var buf strings.Builder
	buf.Write(config.SigningKey())
	fmt.Fprintf(&buf, "|pwd_otp|%s|%d|%s", channel, userID, strings.TrimSpace(code))
	sum := sha256.Sum256([]byte(buf.String()))
	return hex.EncodeToString(sum[:])
}

func genSixDigit() (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	n := binary.BigEndian.Uint32(b[:]) % 1000000
	return fmt.Sprintf("%06d", n), nil
}

// NormalizePhone strips non-digits for comparison.
func NormalizePhone(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// SendPasswordResetOTP issues a short-lived code (stored hashed in Redis). plain is empty on failure.
func SendPasswordResetOTP(ctx context.Context, db *gorm.DB, userID uint64, channel, phoneFromClient string) (plain string, apiErr *httpv1.APIError) {
	if resource.Redis == nil {
		return "", &httpv1.APIError{Code: "unavailable", HTTPStatus: 503, MessageEN: "Verification service unavailable.", MessageZH: "验证服务暂不可用。"}
	}
	channel = strings.TrimSpace(strings.ToLower(channel))
	var u model.SiteUser
	if err := db.First(&u, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "User not found.", MessageZH: "用户不存在。"}
		}
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}

	switch channel {
	case ChannelEmail:
		if u.Email == nil || strings.TrimSpace(*u.Email) == "" {
			return "", &httpv1.APIError{
				Code:       "email_required",
				HTTPStatus: 400,
				MessageEN:  "No email on file.",
				MessageZH:  "账号未绑定邮箱。",
				Details:    map[string]interface{}{"field": "channel"},
			}
		}
	case ChannelPhone:
		if u.Phone == nil || strings.TrimSpace(*u.Phone) == "" {
			return "", &httpv1.APIError{
				Code:       "phone_not_bound",
				HTTPStatus: 400,
				MessageEN:  "No phone number on file. Use email verification instead.",
				MessageZH:  "尚未绑定手机号，请使用邮件验证。",
				Details:    map[string]interface{}{"field": "channel"},
			}
		}
		pc := NormalizePhone(phoneFromClient)
		if pc == "" || pc != NormalizePhone(*u.Phone) {
			return "", &httpv1.APIError{
				Code:       "phone_mismatch",
				HTTPStatus: 400,
				MessageEN:  "Phone number does not match your account.",
				MessageZH:  "手机号与账号绑定不一致。",
				Details:    map[string]interface{}{"field": "phone"},
			}
		}
	default:
		return "", &httpv1.APIError{
			Code:       "invalid_parameter",
			HTTPStatus: 400,
			MessageEN:  "Invalid channel.",
			MessageZH:  "无效的验证方式。",
			Details:    map[string]interface{}{"field": "channel"},
		}
	}

	cdKey := redisCDKey(channel, userID)
	n, err := resource.Redis.Exists(ctx, cdKey).Result()
	if err != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not check rate limit.", MessageZH: "无法校验发送频率。"}
	}
	if n > 0 {
		return "", &httpv1.APIError{
			Code:       "rate_limited",
			HTTPStatus: 429,
			MessageEN:  "Please wait before requesting another code.",
			MessageZH:  "请稍后再获取验证码。",
		}
	}

	code, err := genSixDigit()
	if err != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Code generation failed.", MessageZH: "验证码生成失败。"}
	}
	h := hashOTP(userID, channel, code)
	otpKey := redisOTPKey(channel, userID)
	if err := resource.Redis.Set(ctx, otpKey, h, 10*time.Minute).Err(); err != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not store verification code.", MessageZH: "无法保存验证码。"}
	}
	if err := resource.Redis.Set(ctx, cdKey, "1", 60*time.Second).Err(); err != nil {
		_ = resource.Redis.Del(ctx, otpKey).Err()
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not store rate limit.", MessageZH: "无法记录发送频率。"}
	}
	return code, nil
}

// ConfirmPasswordResetOTP verifies the code and updates the password hash.
func ConfirmPasswordResetOTP(ctx context.Context, db *gorm.DB, userID uint64, channel, code, newPassword, confirmPassword string) *httpv1.APIError {
	if resource.Redis == nil {
		return &httpv1.APIError{Code: "unavailable", HTTPStatus: 503, MessageEN: "Verification service unavailable.", MessageZH: "验证服务暂不可用。"}
	}
	channel = strings.TrimSpace(strings.ToLower(channel))
	if channel != ChannelEmail && channel != ChannelPhone {
		return &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid channel.", MessageZH: "无效的验证方式。", Details: map[string]interface{}{"field": "channel"}}
	}
	if strings.TrimSpace(newPassword) != strings.TrimSpace(confirmPassword) {
		return &httpv1.APIError{
			Code:       "password_mismatch",
			HTTPStatus: 400,
			MessageEN:  "New password and confirmation do not match.",
			MessageZH:  "两次输入的新密码不一致。",
			Details:    map[string]interface{}{"field": "confirm_password"},
		}
	}
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid verification code.", MessageZH: "验证码无效。", Details: map[string]interface{}{"field": "code"}}
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid verification code.", MessageZH: "验证码无效。", Details: map[string]interface{}{"field": "code"}}
		}
	}

	otpKey := redisOTPKey(channel, userID)
	stored, err := resource.Redis.Get(ctx, otpKey).Result()
	if err != nil {
		if err == redis.Nil {
			return &httpv1.APIError{Code: "invalid_code", HTTPStatus: 400, MessageEN: "Invalid or expired verification code.", MessageZH: "验证码无效或已过期。", Details: map[string]interface{}{"field": "code"}}
		}
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Verification failed.", MessageZH: "验证失败。"}
	}
	want := hashOTP(userID, channel, code)
	if subtle.ConstantTimeCompare([]byte(stored), []byte(want)) != 1 {
		return &httpv1.APIError{Code: "invalid_code", HTTPStatus: 400, MessageEN: "Invalid or expired verification code.", MessageZH: "验证码无效或已过期。", Details: map[string]interface{}{"field": "code"}}
	}
	if apiErr := siteauth.SetPassword(db, userID, newPassword); apiErr != nil {
		return apiErr
	}
	_ = resource.Redis.Del(ctx, otpKey).Err()
	_ = resource.Redis.Del(ctx, redisCDKey(channel, userID)).Err()
	return nil
}
