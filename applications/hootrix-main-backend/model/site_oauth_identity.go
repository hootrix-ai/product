package model

import (
	"time"
)

// SiteOAuthIdentity 对应设计 §10 `oauth_identities`（社交登录绑定）。
type SiteOAuthIdentity struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement"`
	UserID    uint64    `gorm:"column:user_id;not null;index:idx_site_oauth_user"`
	Provider  string    `gorm:"column:provider;size:32;not null;uniqueIndex:ux_site_oauth_provider_subject,priority:1"`
	Subject   string    `gorm:"column:subject;size:191;not null;uniqueIndex:ux_site_oauth_provider_subject,priority:2"`
	Email     string    `gorm:"column:email;size:320"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (*SiteOAuthIdentity) TableName() string {
	return "oauth_identities"
}
