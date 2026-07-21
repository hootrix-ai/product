package siteauth

import (
	"errors"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
)

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NormalizeEmail 导出供 OAuth 等包与注册逻辑一致的邮箱归一化。
func NormalizeEmail(email string) string {
	return normalizeEmail(email)
}

func Register(db *gorm.DB, email, password, displayName, locale string, termsAccepted bool) (*model.SiteUser, *httpv1.APIError) {
	if !termsAccepted {
		return nil, &httpv1.APIError{
			Code:       "terms_required",
			HTTPStatus: 400,
			MessageEN:  "You must accept the Terms of Service and Privacy Policy.",
			MessageZH:  "须同意服务条款与隐私政策后方可注册。",
			Details:    map[string]interface{}{"field": "terms_accepted"},
		}
	}
	if apiErr := ValidateUsername(displayName); apiErr != nil {
		return nil, apiErr
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, &httpv1.APIError{
			Code:       "invalid_parameter",
			HTTPStatus: 400,
			MessageEN:  "Invalid email address.",
			MessageZH:  "邮箱格式无效。",
			Details:    map[string]interface{}{"field": "email"},
		}
	}
	if apiErr := ValidateNewPassword(password); apiErr != nil {
		return nil, apiErr
	}
	if locale != "zh-CN" {
		locale = "en"
	}
	em := normalizeEmail(email)
	displayName = strings.TrimSpace(displayName)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, &httpv1.APIError{
			Code:       "internal",
			HTTPStatus: 500,
			MessageEN:  "Could not process password.",
			MessageZH:  "无法处理密码。",
		}
	}
	ptr := em
	u := &model.SiteUser{
		Email:        &ptr,
		PasswordHash: string(hash),
		DisplayName:  displayName,
		Locale:       locale,
	}
	if err := db.Create(u).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return nil, &httpv1.APIError{
				Code:       "email_already_registered",
				HTTPStatus: 409,
				MessageEN:  "An account with this email already exists.",
				MessageZH:  "该邮箱已被注册。",
			}
		}
		return nil, &httpv1.APIError{
			Code:       "internal",
			HTTPStatus: 500,
			MessageEN:  "Registration failed.",
			MessageZH:  "注册失败。",
		}
	}
	return u, nil
}

func Login(db *gorm.DB, email, password string) (*model.SiteUser, *httpv1.APIError) {
	em := normalizeEmail(email)
	var u model.SiteUser
	if err := db.Where("email = ?", em).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &httpv1.APIError{
				Code:       "invalid_credentials",
				HTTPStatus: 401,
				MessageEN:  "Incorrect email or password.",
				MessageZH:  "邮箱或密码错误。",
			}
		}
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Login failed.", MessageZH: "登录失败。"}
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, &httpv1.APIError{
			Code:       "invalid_credentials",
			HTTPStatus: 401,
			MessageEN:  "Incorrect email or password.",
			MessageZH:  "邮箱或密码错误。",
		}
	}
	return &u, nil
}

func GetByID(db *gorm.DB, id uint64) (*model.SiteUser, *httpv1.APIError) {
	var u model.SiteUser
	if err := db.First(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "User not found.", MessageZH: "用户不存在。"}
		}
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	return &u, nil
}

// ResolveInternalIDByPublicID maps users.public_id to the internal users.id for DB relations.
func ResolveInternalIDByPublicID(db *gorm.DB, publicID string) (uint64, *httpv1.APIError) {
	publicID = strings.TrimSpace(publicID)
	if publicID == "" {
		return 0, &httpv1.APIError{Code: "unauthenticated", HTTPStatus: 401, MessageEN: "Invalid user identity.", MessageZH: "用户身份无效。"}
	}
	var u model.SiteUser
	if err := db.Where("public_id = ?", publicID).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, &httpv1.APIError{Code: "unauthenticated", HTTPStatus: 401, MessageEN: "User not found.", MessageZH: "用户不存在。"}
		}
		return 0, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	return u.ID, nil
}

// SetPassword 更新用户本地密码哈希（OTP 等已验证场景）；不校验旧密码。
func SetPassword(db *gorm.DB, userID uint64, newPassword string) *httpv1.APIError {
	if len(newPassword) < 8 {
		return &httpv1.APIError{
			Code:       "invalid_parameter",
			HTTPStatus: 400,
			MessageEN:  "New password must be at least 8 characters.",
			MessageZH:  "新密码长度至少 8 位。",
			Details:    map[string]interface{}{"field": "new_password"},
		}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not process password.", MessageZH: "无法处理密码。"}
	}
	now := time.Now().UTC()
	if err := db.Model(&model.SiteUser{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"password_hash": string(hash),
		"updated_at":    now,
	}).Error; err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Update failed.", MessageZH: "更新失败。"}
	}
	return nil
}

// UserToPublic 返回可对外 JSON 序列化的用户摘要（不含密码哈希）。
func UserToPublic(u *model.SiteUser) map[string]interface{} {
	email := ""
	if u.Email != nil {
		email = *u.Email
	}
	phone := ""
	if u.Phone != nil {
		phone = strings.TrimSpace(*u.Phone)
	}
	verified := u.EmailVerifiedAt != nil
	return map[string]interface{}{
		"id":             u.PublicID,
		"email":          email,
		"phone":          phone,
		"display_name":   u.DisplayName,
		"avatar_url":     u.AvatarURL,
		"timezone":       u.Timezone,
		"locale":         u.Locale,
		"email_verified": verified,
		"created_at":     u.CreatedAt.UTC().Format(time.RFC3339),
	}
}
