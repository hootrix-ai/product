package siteregister

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/siteauth"
	"hootrix-main-backend/service/sitemail"
	"hootrix-main-backend/service/sitereferral"
	"hootrix-main-backend/service/siteworkspace"
)

const (
	otpTTL       = 10 * time.Minute
	sendCooldown = 60 * time.Second
	maxVerifyTry = 5
)

type pendingRegistration struct {
	DisplayName  string `json:"display_name"`
	PasswordHash string `json:"password_hash"`
	Locale       string `json:"locale"`
	ReferralCode string `json:"referral_code"`
}

func redisPendingKey(email string) string {
	return fmt.Sprintf("hootrix:site:register_pending:v1:%s", siteauth.NormalizeEmail(email))
}

func redisOTPKey(email string) string {
	return fmt.Sprintf("hootrix:site:register_otp:v1:%s", siteauth.NormalizeEmail(email))
}

func redisCDKey(email string) string {
	return fmt.Sprintf("hootrix:site:register_otp_cd:v1:%s", siteauth.NormalizeEmail(email))
}

func redisTryKey(email string) string {
	return fmt.Sprintf("hootrix:site:register_otp_try:v1:%s", siteauth.NormalizeEmail(email))
}

func hashOTP(email, code string) string {
	var buf strings.Builder
	buf.Write(config.SigningKey())
	fmt.Fprintf(&buf, "|register_otp|%s|%s", siteauth.NormalizeEmail(email), strings.TrimSpace(code))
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

func exposeRegisterOtpDev() bool {
	if v := strings.TrimSpace(strings.ToLower(os.Getenv("HOOTRIX_EXPOSE_REGISTER_OTP"))); v == "1" || v == "true" || v == "yes" {
		return true
	}
	if v := strings.TrimSpace(strings.ToLower(os.Getenv("HOOTRIX_EXPOSE_LOGIN_OTP"))); v == "1" || v == "true" || v == "yes" {
		return true
	}
	if config.GetEnv() == "local" {
		return true
	}
	if config.GetBool("app.MainSite.ExposeLoginOtp") {
		return true
	}
	rm := strings.ToLower(strings.TrimSpace(config.GetString("app.RunMode")))
	return rm == "dev" || rm == "debug" || rm == "test"
}

// ExposeRegisterOtpDev for API responses.
func ExposeRegisterOtpDev() bool {
	return exposeRegisterOtpDev()
}

func validateStartInput(email, password, confirmPassword, displayName string, termsAccepted bool) *httpv1.APIError {
	if !termsAccepted {
		return &httpv1.APIError{
			Code:       "terms_required",
			HTTPStatus: 400,
			MessageEN:  "You must accept the Terms of Service and Privacy Policy.",
			MessageZH:  "须同意服务条款与隐私政策后方可注册。",
			Details:    map[string]interface{}{"field": "terms_accepted"},
		}
	}
	if apiErr := siteauth.ValidateUsername(displayName); apiErr != nil {
		return apiErr
	}
	if apiErr := siteauth.ValidateNewPassword(password); apiErr != nil {
		return apiErr
	}
	if strings.TrimSpace(password) != strings.TrimSpace(confirmPassword) {
		return &httpv1.APIError{
			Code:       "password_mismatch",
			HTTPStatus: 400,
			MessageEN:  "Passwords do not match.",
			MessageZH:  "两次输入的密码不一致。",
			Details:    map[string]interface{}{"field": "confirm_password"},
		}
	}
	return nil
}

func emailAlreadyRegistered(db *gorm.DB, email string) (bool, error) {
	em := siteauth.NormalizeEmail(email)
	var u model.SiteUser
	err := db.Where("email = ?", em).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// StartRegistration stores a pending signup and emails a verification code.
func StartRegistration(ctx context.Context, db *gorm.DB, email, password, confirmPassword, displayName, locale string, termsAccepted bool, referralCode string) (plainOTP string, apiErr *httpv1.APIError) {
	if apiErr := requireRedis(); apiErr != nil {
		return "", apiErr
	}
	if apiErr := validateStartInput(email, password, confirmPassword, displayName, termsAccepted); apiErr != nil {
		return "", apiErr
	}
	em := siteauth.NormalizeEmail(email)

	exists, err := emailAlreadyRegistered(db, em)
	if err != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Lookup failed.", MessageZH: "查询失败。"}
	}
	if exists {
		return "", &httpv1.APIError{
			Code:       "email_already_registered",
			HTTPStatus: 409,
			MessageEN:  "An account with this email already exists.",
			MessageZH:  "该邮箱已被注册。",
		}
	}

	if locale != "zh-CN" {
		locale = "en"
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not process password.", MessageZH: "无法处理密码。"}
	}

	plainOTP, apiErr = issueAndStoreOTP(ctx, em)
	if apiErr != nil {
		return "", apiErr
	}

	pending := pendingRegistration{
		DisplayName:  strings.TrimSpace(displayName),
		PasswordHash: string(hash),
		Locale:       locale,
		ReferralCode: strings.TrimSpace(referralCode),
	}
	raw, err := json.Marshal(pending)
	if err != nil {
		_ = clearRegistrationKeys(ctx, em)
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not store registration.", MessageZH: "无法保存注册信息。"}
	}
	if err := resource.Redis.Set(ctx, redisPendingKey(em), raw, otpTTL).Err(); err != nil {
		_ = clearRegistrationKeys(ctx, em)
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not store registration.", MessageZH: "无法保存注册信息。"}
	}

	if sitemail.Configured() {
		toAddr := em
		subject := "Verify your Hootrix email"
		html := sitemail.RegisterVerifyEmailHTML(plainOTP)
		go func() {
			if sendErr := sitemail.Send(toAddr, subject, html, "html"); sendErr != nil {
				log.Printf("siteregister: async smtp send to %s failed: %v", toAddr, sendErr)
			}
		}()
	} else if !exposeRegisterOtpDev() {
		_ = clearRegistrationKeys(ctx, em)
		return "", &httpv1.APIError{
			Code:       "email_unavailable",
			HTTPStatus: 503,
			MessageEN:  "Email verification is not available. Configure MainSite.SMTP or try again later.",
			MessageZH:  "邮件验证暂不可用，请配置 SMTP 后重试。",
		}
	}

	if exposeRegisterOtpDev() {
		return plainOTP, nil
	}
	return "", nil
}

func issueAndStoreOTP(ctx context.Context, em string) (string, *httpv1.APIError) {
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

	code, err := genSixDigit()
	if err != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Code generation failed.", MessageZH: "验证码生成失败。"}
	}
	otpKey := redisOTPKey(em)
	h := hashOTP(em, code)
	if err := resource.Redis.Set(ctx, otpKey, h, otpTTL).Err(); err != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not store verification code.", MessageZH: "无法保存验证码。"}
	}
	_ = resource.Redis.Del(ctx, redisTryKey(em)).Err()
	if err := resource.Redis.Set(ctx, cdKey, "1", sendCooldown).Err(); err != nil {
		_ = resource.Redis.Del(ctx, otpKey).Err()
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not store rate limit.", MessageZH: "无法记录发送频率。"}
	}
	return code, nil
}

func clearRegistrationKeys(ctx context.Context, em string) error {
	return resource.Redis.Del(ctx, redisPendingKey(em), redisOTPKey(em), redisCDKey(em), redisTryKey(em)).Err()
}

// ResendRegistrationCode resends OTP if a pending registration exists.
func ResendRegistrationCode(ctx context.Context, email string) (plainOTP string, apiErr *httpv1.APIError) {
	if apiErr := requireRedis(); apiErr != nil {
		return "", apiErr
	}
	em := siteauth.NormalizeEmail(email)
	n, err := resource.Redis.Exists(ctx, redisPendingKey(em)).Result()
	if err != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Lookup failed.", MessageZH: "查询失败。"}
	}
	if n == 0 {
		return "", &httpv1.APIError{
			Code:       "registration_expired",
			HTTPStatus: 400,
			MessageEN:  "Registration session expired. Please start again.",
			MessageZH:  "注册会话已过期，请重新开始。",
		}
	}

	plainOTP, apiErr = issueAndStoreOTP(ctx, em)
	if apiErr != nil {
		return "", apiErr
	}

	if sitemail.Configured() {
		subject := "Verify your Hootrix email"
		html := sitemail.RegisterVerifyEmailHTML(plainOTP)
		if sendErr := sitemail.Send(em, subject, html, "html"); sendErr != nil {
			log.Printf("siteregister: resend smtp to %s failed: %v", em, sendErr)
			if !exposeRegisterOtpDev() {
				return "", &httpv1.APIError{
					Code:       "email_send_failed",
					HTTPStatus: 503,
					MessageEN:  "Could not send verification email.",
					MessageZH:  "验证码邮件发送失败。",
				}
			}
		}
	} else if !exposeRegisterOtpDev() {
		return "", &httpv1.APIError{Code: "email_unavailable", HTTPStatus: 503, MessageEN: "Email verification unavailable.", MessageZH: "邮件验证暂不可用。"}
	}
	return plainOTP, nil
}

// CompleteRegistration verifies the code, creates the user, and returns the new user.
func CompleteRegistration(ctx context.Context, db *gorm.DB, email, code string) (*model.SiteUser, *httpv1.APIError) {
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

	tryKey := redisTryKey(em)
	tries, err := resource.Redis.Get(ctx, tryKey).Int()
	if err != nil && err != redis.Nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Verification failed.", MessageZH: "验证失败。"}
	}
	if tries >= maxVerifyTry {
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

	pendingRaw, err := resource.Redis.Get(ctx, redisPendingKey(em)).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, &httpv1.APIError{Code: "registration_expired", HTTPStatus: 400, MessageEN: "Registration session expired. Please start again.", MessageZH: "注册会话已过期，请重新开始。"}
		}
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not load registration.", MessageZH: "无法读取注册信息。"}
	}
	var pending pendingRegistration
	if err := json.Unmarshal([]byte(pendingRaw), &pending); err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not load registration.", MessageZH: "无法读取注册信息。"}
	}

	exists, err := emailAlreadyRegistered(db, em)
	if err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Lookup failed.", MessageZH: "查询失败。"}
	}
	if exists {
		_ = clearRegistrationKeys(ctx, em)
		return nil, &httpv1.APIError{
			Code:       "email_already_registered",
			HTTPStatus: 409,
			MessageEN:  "An account with this email already exists.",
			MessageZH:  "该邮箱已被注册。",
		}
	}

	now := time.Now().UTC()
	var u *model.SiteUser
	txErr := db.Transaction(func(tx *gorm.DB) error {
		ptr := em
		u = &model.SiteUser{
			Email:           &ptr,
			PasswordHash:    pending.PasswordHash,
			DisplayName:     pending.DisplayName,
			Locale:          pending.Locale,
			EmailVerifiedAt: &now,
		}
		if err := tx.Create(u).Error; err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
				return &httpv1.APIError{
					Code:       "email_already_registered",
					HTTPStatus: 409,
					MessageEN:  "An account with this email already exists.",
					MessageZH:  "该邮箱已被注册。",
				}
			}
			return err
		}
		return siteworkspace.CreatePersonalWorkspace(tx, u.ID)
	})
	if txErr != nil {
		if ae, ok := txErr.(*httpv1.APIError); ok {
			return nil, ae
		}
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Registration failed.", MessageZH: "注册失败。"}
	}

	_ = clearRegistrationKeys(ctx, em)
	if apiErr := sitereferral.FinalizeNewUserSignup(ctx, db, u, pending.ReferralCode); apiErr != nil {
		return nil, apiErr
	}
	return u, nil
}
