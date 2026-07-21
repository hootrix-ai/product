package model

import (
	"time"
)

const (
	SiteTokenKindPasswordReset = "password_reset"
	SiteTokenKindEmailVerify   = "email_verify"
)

// SiteAccountToken 一次性账户令牌（重置密码、邮箱验证等），仅存 token 的 SHA256。
type SiteAccountToken struct {
	ID        uint64     `gorm:"primaryKey;autoIncrement"`
	UserID    uint64     `gorm:"column:user_id;not null;index:idx_site_account_tokens_user;index:idx_site_account_tokens_user_kind_exp,priority:1"`
	Kind      string     `gorm:"column:kind;size:32;not null;uniqueIndex:ux_site_account_tokens_kind_hash,priority:1;index:idx_site_account_tokens_user_kind_exp,priority:2"`
	TokenHash string     `gorm:"column:token_hash;size:64;not null;uniqueIndex:ux_site_account_tokens_kind_hash,priority:2"`
	ExpiresAt time.Time  `gorm:"column:expires_at;not null;index:idx_site_account_tokens_user_kind_exp,priority:3"`
	UsedAt    *time.Time `gorm:"column:used_at"`
	CreatedAt time.Time  `gorm:"column:created_at"`
}

func (*SiteAccountToken) TableName() string {
	return "site_account_tokens"
}
