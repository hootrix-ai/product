package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SiteAPIKey 对应设计 §10 `api_keys`（仅存 secret 哈希）。
type SiteAPIKey struct {
	ID              uint64     `gorm:"primaryKey;autoIncrement"`
	PublicID        string     `gorm:"column:public_id;type:uuid;uniqueIndex:ux_site_api_keys_public_id;not null"`
	WorkspaceID     uint64     `gorm:"column:workspace_id;not null;index:idx_site_api_keys_workspace"`
	CreatedByUserID uint64     `gorm:"column:created_by_user_id;not null"`
	Name            string     `gorm:"column:name;size:128;not null"`
	Prefix          string     `gorm:"column:prefix;size:64;not null;index:idx_site_api_keys_prefix"`
	SecretHash      string     `gorm:"column:secret_hash;size:128;not null;uniqueIndex:ux_site_api_keys_secret_hash"`
	Scopes          string     `gorm:"column:scopes;size:512"`
	LastUsedAt      *time.Time `gorm:"column:last_used_at"`
	RevokedAt       *time.Time `gorm:"column:revoked_at"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
}

func (*SiteAPIKey) TableName() string {
	return "api_keys"
}

func (k *SiteAPIKey) BeforeCreate(tx *gorm.DB) error {
	if k.PublicID == "" {
		k.PublicID = uuid.New().String()
	}
	return nil
}
