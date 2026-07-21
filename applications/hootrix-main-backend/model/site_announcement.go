package model

import (
	"time"
)

// SiteAnnouncement 主站顶部/营销区通告（运营配置，公开只读接口返回）。
type SiteAnnouncement struct {
	ID uint64 `gorm:"primaryKey;autoIncrement" json:"id"`

	// TagType: "text" | "image"
	TagType     string `gorm:"column:tag_type;size:16;not null;default:text" json:"tag_type"`
	TagText     string `gorm:"column:tag_text;size:64" json:"tag_text"`
	TagImageURL string `gorm:"column:tag_image_url;size:2048" json:"tag_image_url"`

	Message string `gorm:"column:message;size:512;not null" json:"message"`

	// TargetURL: 外链 https://…；站内路径 /pricing#enterprise；纯锚点 #section-id
	TargetURL  string `gorm:"column:target_url;size:2048;not null;default:''" json:"target_url"`
	IsExternal bool   `gorm:"column:is_external;not null;default:false" json:"is_external"`

	// Locale: "" 表示全语言展示；否则与 Accept-Language 解析结果匹配（如 en、zh-CN）
	Locale string `gorm:"column:locale;size:16;not null;default:''" json:"locale"`

	SortOrder int `gorm:"column:sort_order;not null;default:0" json:"sort_order"`
	Enabled   bool `gorm:"column:enabled;not null;default:true" json:"-"`

	StartsAt *time.Time `gorm:"column:starts_at" json:"-"`
	EndsAt   *time.Time `gorm:"column:ends_at" json:"-"`

	CreatedAt time.Time `gorm:"column:created_at" json:"-"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"-"`
}

func (SiteAnnouncement) TableName() string {
	return "site_announcements"
}
