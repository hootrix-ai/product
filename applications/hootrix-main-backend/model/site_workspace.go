package model

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SiteWorkspace 对应设计 §10 `workspaces`。
type SiteWorkspace struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement"`
	PublicID  string    `gorm:"column:public_id;type:uuid;uniqueIndex:ux_site_workspaces_public_id;not null"`
	Name      string    `gorm:"column:name;size:255;not null"`
	Slug      string    `gorm:"column:slug;size:255;uniqueIndex:ux_site_workspaces_slug;not null"`
	Plan      string    `gorm:"column:plan;size:64;not null;default:free"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (*SiteWorkspace) TableName() string {
	return "workspaces"
}

func (w *SiteWorkspace) BeforeCreate(tx *gorm.DB) error {
	if w.PublicID == "" {
		w.PublicID = uuid.New().String()
	}
	if w.Slug == "" {
		base := strings.ReplaceAll(w.PublicID, "-", "")
		if len(base) > 12 {
			base = base[:12]
		}
		w.Slug = "ws-" + base
	}
	if w.Plan == "" {
		w.Plan = "free"
	}
	return nil
}

// SiteWorkspaceMember 对应 `workspace_members`。
type SiteWorkspaceMember struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement"`
	WorkspaceID uint64    `gorm:"column:workspace_id;not null;uniqueIndex:ux_site_ws_member_ws_user,priority:1"`
	UserID      uint64    `gorm:"column:user_id;not null;uniqueIndex:ux_site_ws_member_ws_user,priority:2"`
	Role        string    `gorm:"column:role;size:32;not null"`
	CreatedAt   time.Time `gorm:"column:created_at"`
}

func (*SiteWorkspaceMember) TableName() string {
	return "workspace_members"
}
