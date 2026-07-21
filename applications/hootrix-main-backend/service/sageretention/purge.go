package sageretention

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/model"
	"hootrix-main-backend/service/siteretention"
)

// PurgeResult summarizes one sage retention run.
type PurgeResult struct {
	MessagesDeleted      int64 `json:"messages_deleted"`
	ConversationsDeleted int64 `json:"conversations_deleted"`
	ArchiveRowsPurged    int64 `json:"archive_rows_purged"`
	DryRun               bool  `json:"dry_run"`
}

// PurgeOptions controls sage message retention.
type PurgeOptions struct {
	DryRun bool
}

// PurgeAll purges sage messages/conversations/archive rows past write-time expires_at.
func PurgeAll(db *gorm.DB, opts PurgeOptions) (*PurgeResult, error) {
	if db == nil {
		return nil, fmt.Errorf("database unavailable")
	}
	now := time.Now().UTC()
	res := &PurgeResult{DryRun: opts.DryRun}
	n, err := purgeExpiredMessages(db, now, opts.DryRun)
	if err != nil {
		return res, err
	}
	res.MessagesDeleted = n
	empty, err := purgeEmptyConversations(db, opts.DryRun)
	if err != nil {
		return res, err
	}
	res.ConversationsDeleted = empty
	archived, err := purgeExpiredArchive(db, now, opts.DryRun)
	if err != nil {
		return res, err
	}
	res.ArchiveRowsPurged = archived
	return res, nil
}

func purgeEmptyConversations(db *gorm.DB, dryRun bool) (int64, error) {
	if dryRun {
		var n int64
		err := db.Raw(fmt.Sprintf(`
			SELECT COUNT(*) FROM %s c
			WHERE NOT EXISTS (
				SELECT 1 FROM %s m WHERE m.conversation_id = c.id
			)
		`, model.TableSageConversations, model.TableSageMessages)).Scan(&n).Error
		return n, err
	}
	res := db.Exec(fmt.Sprintf(`
		DELETE FROM %s c
		WHERE NOT EXISTS (
			SELECT 1 FROM %s m WHERE m.conversation_id = c.id
		)
	`, model.TableSageConversations, model.TableSageMessages))
	return res.RowsAffected, res.Error
}

// PurgeOldMessages hard-deletes sage messages older than retentionDays for all users (legacy API).
func PurgeOldMessages(db *gorm.DB, retentionDays int, dryRun bool) (*PurgeResult, error) {
	if retentionDays <= 0 {
		retentionDays = siteretention.PolicyFromConfig().DefaultDays
	}
	return PurgeAll(db, PurgeOptions{DryRun: dryRun})
}
