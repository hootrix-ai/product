package siteannouncement

import (
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
)

// AdminList returns all announcements for internal management.
func AdminList(db *gorm.DB) ([]model.SiteAnnouncement, *httpv1.APIError) {
	if db == nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Database unavailable.", MessageZH: "数据库不可用。"}
	}
	var rows []model.SiteAnnouncement
	if err := db.Order("sort_order ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	return rows, nil
}

// AdminCreateInput fields for creating an announcement.
type AdminCreateInput struct {
	TagType     string
	TagText     string
	TagImageURL string
	Message     string
	TargetURL   string
	IsExternal  bool
	Locale      string
	SortOrder   int
	Enabled     bool
	StartsAt    *time.Time
	EndsAt      *time.Time
}

// AdminCreate inserts a new announcement.
func AdminCreate(db *gorm.DB, in AdminCreateInput) (*model.SiteAnnouncement, *httpv1.APIError) {
	if db == nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Database unavailable.", MessageZH: "数据库不可用。"}
	}
	if in.Message == "" {
		return nil, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "message is required.", MessageZH: "message 必填。"}
	}
	now := time.Now().UTC()
	row := model.SiteAnnouncement{
		TagType:     in.TagType,
		TagText:     in.TagText,
		TagImageURL: in.TagImageURL,
		Message:     in.Message,
		TargetURL:   in.TargetURL,
		IsExternal:  in.IsExternal,
		Locale:      in.Locale,
		SortOrder:   in.SortOrder,
		Enabled:     in.Enabled,
		StartsAt:    in.StartsAt,
		EndsAt:      in.EndsAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if row.TagType == "" {
		row.TagType = "text"
	}
	if err := db.Create(&row).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Create failed.", MessageZH: "创建失败。"}
	}
	return &row, nil
}

// AdminUpdateInput partial update fields.
type AdminUpdateInput struct {
	TagType     *string
	TagText     *string
	TagImageURL *string
	Message     *string
	TargetURL   *string
	IsExternal  *bool
	Locale      *string
	SortOrder   *int
	Enabled     *bool
	StartsAt    **time.Time
	EndsAt      **time.Time
}

// AdminUpdate updates an announcement by id.
func AdminUpdate(db *gorm.DB, id uint64, in AdminUpdateInput) (*model.SiteAnnouncement, *httpv1.APIError) {
	if db == nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Database unavailable.", MessageZH: "数据库不可用。"}
	}
	var row model.SiteAnnouncement
	if err := db.First(&row, id).Error; err != nil {
		return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "Not found.", MessageZH: "不存在。"}
	}
	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	if in.TagType != nil {
		updates["tag_type"] = *in.TagType
	}
	if in.TagText != nil {
		updates["tag_text"] = *in.TagText
	}
	if in.TagImageURL != nil {
		updates["tag_image_url"] = *in.TagImageURL
	}
	if in.Message != nil {
		updates["message"] = *in.Message
	}
	if in.TargetURL != nil {
		updates["target_url"] = *in.TargetURL
	}
	if in.IsExternal != nil {
		updates["is_external"] = *in.IsExternal
	}
	if in.Locale != nil {
		updates["locale"] = *in.Locale
	}
	if in.SortOrder != nil {
		updates["sort_order"] = *in.SortOrder
	}
	if in.Enabled != nil {
		updates["enabled"] = *in.Enabled
	}
	if in.StartsAt != nil {
		updates["starts_at"] = *in.StartsAt
	}
	if in.EndsAt != nil {
		updates["ends_at"] = *in.EndsAt
	}
	if err := db.Model(&row).Updates(updates).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Update failed.", MessageZH: "更新失败。"}
	}
	if err := db.First(&row, id).Error; err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Reload failed.", MessageZH: "加载失败。"}
	}
	return &row, nil
}

// AdminDelete removes an announcement.
func AdminDelete(db *gorm.DB, id uint64) *httpv1.APIError {
	if db == nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Database unavailable.", MessageZH: "数据库不可用。"}
	}
	if err := db.Delete(&model.SiteAnnouncement{}, id).Error; err != nil {
		return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Delete failed.", MessageZH: "删除失败。"}
	}
	return nil
}

func RowToAdminJSON(row model.SiteAnnouncement) map[string]interface{} {
	out := map[string]interface{}{
		"id":            row.ID,
		"tag_type":      row.TagType,
		"tag_text":      row.TagText,
		"tag_image_url": row.TagImageURL,
		"message":       row.Message,
		"target_url":    row.TargetURL,
		"is_external":   row.IsExternal,
		"locale":        row.Locale,
		"sort_order":    row.SortOrder,
		"enabled":       row.Enabled,
	}
	if row.StartsAt != nil {
		out["starts_at"] = row.StartsAt.UTC().Format(time.RFC3339)
	}
	if row.EndsAt != nil {
		out["ends_at"] = row.EndsAt.UTC().Format(time.RFC3339)
	}
	return out
}
