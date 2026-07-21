package siteforgotpassword

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/siteauth"
	"hootrix-main-backend/service/sitemail"
)

const (
	otpTTL         = 10 * time.Minute
	sendCooldown   = 60 * time.Second
	maxVerifyTries = 5
)

func redisOTPKey(email string) string {
	return fmt.Sprintf("hootrix:site:forgot_pwd_otp:v1:%s", siteauth.NormalizeEmail(email))
}

func redisCDKey(email string) string {
	return fmt.Sprintf("hootrix:site:forgot_pwd_otp_cd:v1:%s", siteauth.NormalizeEmail(email))
}

func redisAttemptsKey(email string) string {
	return fmt.Sprintf("hootrix:site:forgot_pwd_otp_try:v1:%s", siteauth.NormalizeEmail(email))
}

func hashOTP(email, code string) string {
	var buf strings.Builder
	buf.Write(config.SigningKey())
	fmt.Fprintf(&buf, "|forgot_pwd_otp|%s|%s", siteauth.NormalizeEmail(email), strings.TrimSpace(code))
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

func requireRedis() *httpv1.APIError {
	if resource.Redis == nil {
		return &httpv1.APIError{Code: "unavailable", HTTPStatus: 503, MessageEN: "Verification service unavailable.", MessageZH: "验证服务暂不可用。"}
	}
	return nil
}

func exposeResetOtpDev() bool {
	if v := strings.TrimSpace(strings.ToLower(os.Getenv("HOOTRIX_EXPOSE_PASSWORD_RESET_OTP"))); v == "1" || v == "true" || v == "yes" {
		return true
	}
	if config.GetEnv() == "local" {
		return true
	}
	if config.GetBool("app.MainSite.ExposePasswordResetOtp") {
		return true
	}
	rm := strings.ToLower(strings.TrimSpace(config.GetString("app.RunMode")))
	return rm == "dev" || rm == "debug" || rm == "test"
}

// SendResetCode emails a 6-digit reset code when the account exists and has a local password.
func SendResetCode(ctx context.Context, db *gorm.DB, email string) (plain string, apiErr *httpv1.APIError) {
	if apiErr := requireRedis(); apiErr != nil {
		return "", apiErr
	}
	em := siteauth.NormalizeEmail(email)
	if em == "" {
		return "", &httpv1.APIError{
			Code:       "invalid_parameter",
			HTTPStatus: 400,
			MessageEN:  "Invalid email address.",
			MessageZH:  "邮箱格式无效。",
			Details:    map[string]interface{}{"field": "email"},
		}
	}

	cdKey := redisCDKey(em)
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

	var u model.SiteUser
	err = db.Where("email = ?", em).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	if u.PasswordHash == "" {
		return "", nil
	}

	code, err := genSixDigit()
	if err != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Code generation failed.", MessageZH: "验证码生成失败。"}
	}

	otpKey := redisOTPKey(em)
	h := hashOTP(em, code)
	if err := resource.Redis.Set(ctx, otpKey, h, otpTTL).Err(); err != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not store verification code.", MessageZH: "无法保存验证码。"}
	}
	_ = resource.Redis.Del(ctx, redisAttemptsKey(em)).Err()
	if err := resource.Redis.Set(ctx, cdKey, "1", sendCooldown).Err(); err != nil {
		_ = resource.Redis.Del(ctx, otpKey).Err()
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not store rate limit.", MessageZH: "无法记录发送频率。"}
	}

	toAddr := ""
	if u.Email != nil {
		toAddr = strings.TrimSpace(*u.Email)
	}
	if toAddr == "" {
		return "", nil
	}

	mailConfigured := sitemail.Configured()
	mailSent := false
	if mailConfigured {
		subject := "Reset your Hootrix password"
		html := sitemail.ResetPasswordCodeHTML(code)
		if sendErr := sitemail.Send(toAddr, subject, html, "html"); sendErr != nil {
			log.Printf("siteforgotpassword: smtp send to %s failed: %v", toAddr, sendErr)
		} else {
			mailSent = true
		}
	}
	if !mailSent {
		if exposeResetOtpDev() {
			return code, nil
		}
		_ = resource.Redis.Del(ctx, otpKey, cdKey).Err()
		if mailConfigured {
			return "", &httpv1.APIError{
				Code:       "email_send_failed",
				HTTPStatus: 503,
				MessageEN:  "Could not send reset email. Please try again later.",
				MessageZH:  "重置邮件发送失败，请稍后重试。",
			}
		}
		return "", &httpv1.APIError{
			Code:       "email_unavailable",
			HTTPStatus: 503,
			MessageEN:  "Email reset is not available. Configure MainSite.SMTP or contact support.",
			MessageZH:  "邮件重置暂不可用，请配置 SMTP 或联系支持。",
		}
	}

	return code, nil
}

// ConfirmReset verifies the code and sets the new password.
func ConfirmReset(ctx context.Context, db *gorm.DB, email, code, newPassword, confirmPassword string) *httpv1.APIError {
	if apiErr := requireRedis(); apiErr != nil {
		return apiErr
	}
	em := siteauth.NormalizeEmail(email)
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid verification code.", MessageZH: "验证码无效。", Details: map[string]interface{}{"field": "code"}}
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid verification code.", MessageZH: "验证码无效。", Details: map[string]interface{}{"field": "code"}}
		}
	}
	if strings.TrimSpace(newPassword) != strings.TrimSpace(confirmPassword) {
		return &httpv1.APIError{
			Code:       "password_mismatch",
			HTTPStatus: 400,
			MessageEN:  "Passwords do not match.",
			MessageZH:  "两次输入的密码不一致。",
			Details:    map[string]interface{}{"field": "confirm_password"},
		}
	}
	if apiErr := siteauth.ValidateNewPassword(newPassword); apiErr != nil {
		return apiErr
	}

	tryKey := redisAttemptsKey(em)
	tries, err := resource.Redis.Get(ctx, tryKey).Int()
	if err != nil && err != redis.Nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Verification failed.", MessageZH: "验证失败。"}
	}
	if tries >= maxVerifyTries {
		return &httpv1.APIError{Code: "invalid_code", HTTPStatus: 400, MessageEN: "Too many attempts. Request a new code.", MessageZH: "尝试次数过多，请重新获取验证码。", Details: map[string]interface{}{"field": "code"}}
	}

	otpKey := redisOTPKey(em)
	stored, err := resource.Redis.Get(ctx, otpKey).Result()
	if err != nil {
		if err == redis.Nil {
			return &httpv1.APIError{Code: "invalid_code", HTTPStatus: 400, MessageEN: "Invalid or expired verification code.", MessageZH: "验证码无效或已过期。", Details: map[string]interface{}{"field": "code"}}
		}
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Verification failed.", MessageZH: "验证失败。"}
	}
	want := hashOTP(em, code)
	if subtle.ConstantTimeCompare([]byte(stored), []byte(want)) != 1 {
		_ = resource.Redis.Incr(ctx, tryKey).Err()
		_ = resource.Redis.Expire(ctx, tryKey, otpTTL).Err()
		return &httpv1.APIError{Code: "invalid_code", HTTPStatus: 400, MessageEN: "Invalid or expired verification code.", MessageZH: "验证码无效或已过期。", Details: map[string]interface{}{"field": "code"}}
	}

	var u model.SiteUser
	if err := db.Where("email = ?", em).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &httpv1.APIError{Code: "invalid_code", HTTPStatus: 400, MessageEN: "Invalid or expired verification code.", MessageZH: "验证码无效或已过期。", Details: map[string]interface{}{"field": "code"}}
		}
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	if u.PasswordHash == "" {
		return &httpv1.APIError{Code: "invalid_state", HTTPStatus: 400, MessageEN: "This account cannot reset password by email.", MessageZH: "该账号无法通过邮件重置密码。"}
	}

	if apiErr := siteauth.SetPassword(db, u.ID, newPassword); apiErr != nil {
		return apiErr
	}
	_ = resource.Redis.Del(ctx, otpKey, tryKey, redisCDKey(em)).Err()
	return nil
}

// ExposeResetOtpDev for controller responses.
func ExposeResetOtpDev() bool {
	return exposeResetOtpDev()
}
