package siteannouncement

import (
	"time"

	"hootrix-main-backend/model"

	"gorm.io/gorm"
)

// ListActiveForLocale 返回当前时间在有效期内、已启用、语言匹配的通告（按 sort_order）。
func ListActiveForLocale(db *gorm.DB, locale string) ([]model.SiteAnnouncement, error) {
	if db == nil {
		return nil, nil
	}
	now := time.Now().UTC()
	var rows []model.SiteAnnouncement
	q := db.Model(&model.SiteAnnouncement{}).
		Where("enabled = ?", true).
		Where("(starts_at IS NULL OR starts_at <= ?)", now).
		Where("(ends_at IS NULL OR ends_at >= ?)", now).
		Where("(locale = ? OR locale = '' OR locale IS NULL)", locale).
		Order("sort_order ASC, id ASC")

	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
