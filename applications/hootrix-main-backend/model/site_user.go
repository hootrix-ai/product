package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SiteUser 对应设计 §10 `users` 表（与旧表 `user` 区分）。
type SiteUser struct {
	ID                   uint64     `gorm:"primaryKey;autoIncrement"`
	PublicID             string     `gorm:"column:public_id;type:uuid;uniqueIndex:ux_users_public_id;not null"`
	Email                *string    `gorm:"column:email;type:citext;uniqueIndex:ux_users_email,where:email IS NOT NULL"`
	Phone                *string    `gorm:"column:phone;size:20;uniqueIndex:ux_users_phone,where:phone IS NOT NULL"`
	PasswordHash         string     `gorm:"column:password_hash;size:255"`
	EmailVerifiedAt      *time.Time `gorm:"column:email_verified_at"`
	DisplayName          string     `gorm:"column:display_name;size:100"`
	AvatarURL            string     `gorm:"column:avatar_url;size:255"`
	Timezone             string     `gorm:"column:timezone;size:64;not null;default:UTC"`
	Locale               string     `gorm:"column:locale;size:10;not null;default:en-US"`
	PreferredWorkspaceID *uint64    `gorm:"column:preferred_workspace_id;constraint:OnDelete:SET NULL,OnUpdate:CASCADE"`
	CreatedAt            time.Time  `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt            time.Time  `gorm:"column:updated_at;not null;autoUpdateTime"`
}

func (*SiteUser) TableName() string {
	return "users"
}

func (u *SiteUser) BeforeCreate(tx *gorm.DB) error {
	if u.PublicID == "" {
		u.PublicID = uuid.New().String()
	}
	if u.Timezone == "" {
		u.Timezone = "UTC"
	}
	if u.Locale == "" {
		u.Locale = "en-US"
	}
	return nil
}
