package sageretention

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/model"
)

// ClampResult summarizes clamping sage message expiry after policy shorten.
type ClampResult struct {
	MessagesClamped int64 `json:"messages_clamped"`
}

// ClampMessagesForOwner reduces expires_at for messages beyond the new retention window.
func ClampMessagesForOwner(db *gorm.DB, ownerPublicID string, retentionDays int) (*ClampResult, error) {
	if db == nil {
		return nil, fmt.Errorf("database unavailable")
	}
	ownerPublicID = strings.TrimSpace(ownerPublicID)
	if ownerPublicID == "" || retentionDays <= 0 {
		return nil, fmt.Errorf("invalid owner or retention days")
	}
	var user model.SiteUser
	if err := db.Where("public_id = ?", ownerPublicID).First(&user).Error; err != nil {
		return nil, err
	}
	res := db.Exec(fmt.Sprintf(`
		UPDATE %s m
		SET expires_at = LEAST(m.expires_at, m.created_at + make_interval(days => ?))
		FROM %s c
		WHERE m.conversation_id = c.id
		  AND c.user_id = ?
		  AND m.expires_at IS NOT NULL
		  AND m.created_at IS NOT NULL
		  AND m.expires_at > m.created_at + make_interval(days => ?)
	`, model.TableSageMessages, model.TableSageConversations), retentionDays, user.ID, retentionDays)
	if res.Error != nil {
		return nil, res.Error
	}
	return &ClampResult{MessagesClamped: res.RowsAffected}, nil
}

// purgeExpiredMessages deletes sage messages whose write-time expires_at has passed.
func purgeExpiredMessages(db *gorm.DB, now time.Time, dryRun bool) (int64, error) {
	if dryRun {
		var n int64
		err := db.Raw(fmt.Sprintf(`
			SELECT COUNT(*) FROM %s
			WHERE expires_at IS NOT NULL AND expires_at <= ?
		`, model.TableSageMessages), now).Scan(&n).Error
		return n, err
	}
	res := db.Exec(fmt.Sprintf(`
		DELETE FROM %s WHERE expires_at IS NOT NULL AND expires_at <= ?
	`, model.TableSageMessages), now)
	return res.RowsAffected, res.Error
}

func purgeExpiredArchive(db *gorm.DB, now time.Time, dryRun bool) (int64, error) {
	if dryRun {
		var n int64
		err := db.Raw(fmt.Sprintf(`
			SELECT COUNT(*) FROM %s
			WHERE expires_at IS NOT NULL AND expires_at <= ?
		`, model.TableSageMessagesArchive), now).Scan(&n).Error
		return n, err
	}
	res := db.Exec(fmt.Sprintf(`
		DELETE FROM %s WHERE expires_at IS NOT NULL AND expires_at <= ?
	`, model.TableSageMessagesArchive), now)
	return res.RowsAffected, res.Error
}
