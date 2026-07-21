package sitetokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
)

const tokenBytes = 32

func randomToken() (plain string, hashHex string, err error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	plain = hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(plain))
	return plain, hex.EncodeToString(sum[:]), nil
}

// RequestPasswordReset 为邮箱密码用户签发重置令牌；用户不存在或无可本地密码时返回 ("", nil)。
func RequestPasswordReset(db *gorm.DB, email string) (plainToken string, apiErr *httpv1.APIError) {
	em := strings.ToLower(strings.TrimSpace(email))
	if em == "" {
		return "", nil
	}
	var u model.SiteUser
	if err := db.Where("email = ?", em).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Lookup failed.", MessageZH: "查询失败。"}
	}
	if u.PasswordHash == "" {
		return "", nil
	}
	plain, hash, err := randomToken()
	if err != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Token generation failed.", MessageZH: "令牌生成失败。"}
	}
	exp := time.Now().UTC().Add(1 * time.Hour)
	txErr := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND kind = ? AND used_at IS NULL", u.ID, model.SiteTokenKindPasswordReset).
			Delete(&model.SiteAccountToken{}).Error; err != nil {
			return err
		}
		tk := &model.SiteAccountToken{
			UserID:    u.ID,
			Kind:      model.SiteTokenKindPasswordReset,
			TokenHash: hash,
			ExpiresAt: exp,
		}
		return tx.Create(tk).Error
	})
	if txErr != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not issue reset token.", MessageZH: "无法签发重置令牌。"}
	}
	return plain, nil
}

// CompletePasswordReset 校验令牌并设置新密码（一次性）。
func CompletePasswordReset(db *gorm.DB, plainToken, newPassword string) *httpv1.APIError {
	plainToken = strings.TrimSpace(plainToken)
	if len(plainToken) < 16 {
		return &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid token.", MessageZH: "令牌无效。", Details: map[string]interface{}{"field": "token"}}
	}
	if len(newPassword) < 8 {
		return &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Password must be at least 8 characters.", MessageZH: "密码长度至少 8 位。", Details: map[string]interface{}{"field": "new_password"}}
	}
	sum := sha256.Sum256([]byte(plainToken))
	hashHex := hex.EncodeToString(sum[:])
	now := time.Now().UTC()
	var row model.SiteAccountToken
	if err := db.Where("kind = ? AND token_hash = ?", model.SiteTokenKindPasswordReset, hashHex).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &httpv1.APIError{Code: "invalid_token", HTTPStatus: 400, MessageEN: "Invalid or expired reset link.", MessageZH: "重置链接无效或已过期。"}
		}
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	if row.UsedAt != nil || !row.ExpiresAt.After(now) {
		return &httpv1.APIError{Code: "invalid_token", HTTPStatus: 400, MessageEN: "Invalid or expired reset link.", MessageZH: "重置链接无效或已过期。"}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not process password.", MessageZH: "无法处理密码。"}
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&row).Updates(map[string]interface{}{
			"used_at": &now,
		}).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.SiteUser{}).Where("id = ?", row.UserID).Updates(map[string]interface{}{
			"password_hash": string(hash),
			"updated_at":    now,
		}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Password reset failed.", MessageZH: "重置密码失败。"}
	}
	return nil
}

// IssueEmailVerificationToken 为已登录用户签发邮箱验证令牌；已验证则返回 ("", nil)。
func IssueEmailVerificationToken(db *gorm.DB, userID uint64) (plainToken string, apiErr *httpv1.APIError) {
	var u model.SiteUser
	if err := db.First(&u, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "User not found.", MessageZH: "用户不存在。"}
		}
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	if u.EmailVerifiedAt != nil {
		return "", nil
	}
	if u.Email == nil || strings.TrimSpace(*u.Email) == "" {
		return "", &httpv1.APIError{Code: "invalid_state", HTTPStatus: 400, MessageEN: "No email on file.", MessageZH: "账号未绑定邮箱。"}
	}
	plain, hash, err := randomToken()
	if err != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Token generation failed.", MessageZH: "令牌生成失败。"}
	}
	exp := time.Now().UTC().Add(48 * time.Hour)
	txErr := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND kind = ? AND used_at IS NULL", u.ID, model.SiteTokenKindEmailVerify).
			Delete(&model.SiteAccountToken{}).Error; err != nil {
			return err
		}
		tk := &model.SiteAccountToken{
			UserID:    u.ID,
			Kind:      model.SiteTokenKindEmailVerify,
			TokenHash: hash,
			ExpiresAt: exp,
		}
		return tx.Create(tk).Error
	})
	if txErr != nil {
		return "", &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not issue verification token.", MessageZH: "无法签发验证令牌。"}
	}
	return plain, nil
}

// VerifyEmailToken 校验邮箱验证令牌并标记邮箱已验证。
func VerifyEmailToken(db *gorm.DB, plainToken string) *httpv1.APIError {
	plainToken = strings.TrimSpace(plainToken)
	if len(plainToken) < 16 {
		return &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid token.", MessageZH: "令牌无效。"}
	}
	sum := sha256.Sum256([]byte(plainToken))
	hashHex := hex.EncodeToString(sum[:])
	now := time.Now().UTC()
	var row model.SiteAccountToken
	if err := db.Where("kind = ? AND token_hash = ?", model.SiteTokenKindEmailVerify, hashHex).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &httpv1.APIError{Code: "invalid_token", HTTPStatus: 400, MessageEN: "Invalid or expired verification link.", MessageZH: "验证链接无效或已过期。"}
		}
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	if row.UsedAt != nil || !row.ExpiresAt.After(now) {
		return &httpv1.APIError{Code: "invalid_token", HTTPStatus: 400, MessageEN: "Invalid or expired verification link.", MessageZH: "验证链接无效或已过期。"}
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&row).Updates(map[string]interface{}{"used_at": &now}).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.SiteUser{}).Where("id = ?", row.UserID).Updates(map[string]interface{}{
			"email_verified_at": now,
			"updated_at":        now,
		}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Verification failed.", MessageZH: "验证失败。"}
	}
	return nil
}
