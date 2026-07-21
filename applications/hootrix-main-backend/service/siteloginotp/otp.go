package siteloginotp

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
	checkEmailMax  = 30
	checkEmailWin  = time.Minute
)

func redisOTPKey(email string) string {
	return fmt.Sprintf("hootrix:site:login_otp:v1:%s", siteauth.NormalizeEmail(email))
}

func redisCDKey(email string) string {
	return fmt.Sprintf("hootrix:site:login_otp_cd:v1:%s", siteauth.NormalizeEmail(email))
}

func redisAttemptsKey(email string) string {
	return fmt.Sprintf("hootrix:site:login_otp_try:v1:%s", siteauth.NormalizeEmail(email))
}

func redisCheckIPKey(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		ip = "unknown"
	}
	return fmt.Sprintf("hootrix:site:login_check_ip:v1:%s", ip)
}

func hashOTP(email, code string) string {
	var buf strings.Builder
	buf.Write(config.SigningKey())
	fmt.Fprintf(&buf, "|login_otp|%s|%s", siteauth.NormalizeEmail(email), strings.TrimSpace(code))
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

// ExposeLoginOtpDev is true when login OTP may be returned in API responses instead of email.
func ExposeLoginOtpDev() bool {
	if v := strings.TrimSpace(strings.ToLower(os.Getenv("HOOTRIX_EXPOSE_LOGIN_OTP"))); v == "1" || v == "true" || v == "yes" {
		return true
	}
	// -env local：本机 conf/local，始终允许 dev_otp 回退
	if config.GetEnv() == "local" {
		return true
	}
	if config.GetBool("app.MainSite.ExposeLoginOtp") {
		return true
	}
	rm := strings.ToLower(strings.TrimSpace(config.GetString("app.RunMode")))
	return rm == "dev" || rm == "debug" || rm == "test"
}

// CheckEmail performs anti-abuse checks before revealing the password step.
// Always succeeds from the caller's perspective to avoid account enumeration.
func CheckEmail(ctx context.Context, clientIP string) *httpv1.APIError {
	if apiErr := requireRedis(); apiErr != nil {
		return apiErr
	}
	key := redisCheckIPKey(clientIP)
	pipe := resource.Redis.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, checkEmailWin)
	if _, err := pipe.Exec(ctx); err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not check rate limit.", MessageZH: "无法校验请求频率。"}
	}
	if incr.Val() > checkEmailMax {
		return &httpv1.APIError{
			Code:       "rate_limited",
			HTTPStatus: 429,
			MessageEN:  "Too many requests. Please try again later.",
			MessageZH:  "请求过于频繁，请稍后再试。",
		}
	}
	return nil
}

// SendLoginCode issues a login OTP and sends it via email when the account exists.
// Returns the plaintext code only for dev exposure; always returns nil APIError on accepted path.
func SendLoginCode(ctx context.Context, db *gorm.DB, email string) (plain string, apiErr *httpv1.APIError) {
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
			// Anti-enumeration: pretend success without sending.
			return "", nil
		}
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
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
		subject := "Your Hootrix login code"
		html := sitemail.LoginCodeHTML(code)
		if sendErr := sitemail.Send(toAddr, subject, html, "html"); sendErr != nil {
			log.Printf("siteloginotp: smtp send to %s failed: %v", toAddr, sendErr)
		} else {
			mailSent = true
		}
	}
	if !mailSent {
		if ExposeLoginOtpDev() {
			return code, nil
		}
		_ = resource.Redis.Del(ctx, otpKey, cdKey).Err()
		if mailConfigured {
			return "", &httpv1.APIError{
				Code:       "email_send_failed",
				HTTPStatus: 503,
				MessageEN:  "Could not send verification email. Please try again later.",
				MessageZH:  "验证码邮件发送失败，请稍后重试。",
			}
		}
		return "", &httpv1.APIError{
			Code:       "email_unavailable",
			HTTPStatus: 503,
			MessageEN:  "Email verification is not available. Configure MainSite.SMTP (Enabled=true) or use password login.",
			MessageZH:  "邮件验证暂不可用，请在配置中启用 MainSite.SMTP（Enabled=true），或使用密码登录。",
		}
	}

	return code, nil
}

// VerifyLoginCode validates the OTP and returns the authenticated user.
func VerifyLoginCode(ctx context.Context, db *gorm.DB, email, code string) (*model.SiteUser, *httpv1.APIError) {
	if apiErr := requireRedis(); apiErr != nil {
		return nil, apiErr
	}
	em := siteauth.NormalizeEmail(email)
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return nil, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid verification code.", MessageZH: "验证码无效。", Details: map[string]interface{}{"field": "code"}}
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return nil, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid verification code.", MessageZH: "验证码无效。", Details: map[string]interface{}{"field": "code"}}
		}
	}

	tryKey := redisAttemptsKey(em)
	tries, err := resource.Redis.Get(ctx, tryKey).Int()
	if err != nil && err != redis.Nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Verification failed.", MessageZH: "验证失败。"}
	}
	if tries >= maxVerifyTries {
		return nil, &httpv1.APIError{Code: "invalid_code", HTTPStatus: 400, MessageEN: "Too many attempts. Request a new code.", MessageZH: "尝试次数过多，请重新获取验证码。", Details: map[string]interface{}{"field": "code"}}
	}

	otpKey := redisOTPKey(em)
	stored, err := resource.Redis.Get(ctx, otpKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, &httpv1.APIError{Code: "invalid_code", HTTPStatus: 400, MessageEN: "Invalid or expired verification code.", MessageZH: "验证码无效或已过期。", Details: map[string]interface{}{"field": "code"}}
		}
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Verification failed.", MessageZH: "验证失败。"}
	}

	want := hashOTP(em, code)
	if subtle.ConstantTimeCompare([]byte(stored), []byte(want)) != 1 {
		_ = resource.Redis.Incr(ctx, tryKey).Err()
		_ = resource.Redis.Expire(ctx, tryKey, otpTTL).Err()
		return nil, &httpv1.APIError{Code: "invalid_code", HTTPStatus: 400, MessageEN: "Invalid or expired verification code.", MessageZH: "验证码无效或已过期。", Details: map[string]interface{}{"field": "code"}}
	}

	var u model.SiteUser
	if err := db.Where("email = ?", em).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &httpv1.APIError{Code: "invalid_code", HTTPStatus: 400, MessageEN: "Invalid or expired verification code.", MessageZH: "验证码无效或已过期。", Details: map[string]interface{}{"field": "code"}}
		}
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}

	_ = resource.Redis.Del(ctx, otpKey, tryKey, redisCDKey(em)).Err()
	return &u, nil
}
