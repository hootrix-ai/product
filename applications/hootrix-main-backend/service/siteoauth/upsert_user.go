package siteoauth

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/siteauth"
	"hootrix-main-backend/service/siteworkspace"
)

// UpsertOAuthUser 按 provider+subject 查找或创建用户并写入 oauth_identities。
// 第二个返回值表示是否新建了用户账号（非绑定已有邮箱）。
func UpsertOAuthUser(db *gorm.DB, provider, subject, email, displayName, locale string) (*model.SiteUser, bool, *httpv1.APIError) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	subject = strings.TrimSpace(subject)
	if provider == "" || subject == "" {
		return nil, false, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "OAuth subject is required.", MessageZH: "OAuth 主体无效。"}
	}
	em := siteauth.NormalizeEmail(email)
	if locale != "zh-CN" {
		locale = "en"
	}
	dn := strings.TrimSpace(displayName)
	if len(dn) > 255 {
		dn = dn[:255]
	}

	var ident model.SiteOAuthIdentity
	if err := db.Where("provider = ? AND subject = ?", provider, subject).First(&ident).Error; err == nil {
		var u model.SiteUser
		if err := db.First(&u, ident.UserID).Error; err != nil {
			return nil, false, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "User load failed.", MessageZH: "加载用户失败。"}
		}
		return &u, false, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Lookup failed.", MessageZH: "查询失败。"}
	}

	if em != "" {
		var existing model.SiteUser
		if err := db.Where("email = ?", em).First(&existing).Error; err == nil {
			ident = model.SiteOAuthIdentity{
				UserID:   existing.ID,
				Provider: provider,
				Subject:  subject,
				Email:    em,
			}
			if err := db.Create(&ident).Error; err != nil {
				return nil, false, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not link OAuth account.", MessageZH: "无法绑定社交账号。"}
			}
			return &existing, false, nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Lookup failed.", MessageZH: "查询失败。"}
		}
	}

	now := time.Now().UTC()
	var emailPtr *string
	if em != "" {
		emailPtr = &em
	}
	u := &model.SiteUser{
		Email:           emailPtr,
		PasswordHash:    "",
		Locale:          locale,
		DisplayName:     dn,
		EmailVerifiedAt: nil,
	}
	if emailPtr != nil {
		u.EmailVerifiedAt = &now
	}

	txErr := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(u).Error; err != nil {
			return err
		}
		if err := siteworkspace.CreatePersonalWorkspace(tx, u.ID); err != nil {
			return err
		}
		ident = model.SiteOAuthIdentity{
			UserID:   u.ID,
			Provider: provider,
			Subject:  subject,
			Email:    em,
		}
		return tx.Create(&ident).Error
	})
	if txErr != nil {
		if strings.Contains(strings.ToLower(txErr.Error()), "duplicate") {
			return nil, false, &httpv1.APIError{Code: "email_already_registered", HTTPStatus: 409, MessageEN: "Email already in use.", MessageZH: "该邮箱已被占用。"}
		}
		return nil, false, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Registration failed.", MessageZH: "注册失败。"}
	}
	if err := db.First(u, u.ID).Error; err != nil {
		return nil, false, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Reload failed.", MessageZH: "刷新用户失败。"}
	}
	return u, true, nil
}
