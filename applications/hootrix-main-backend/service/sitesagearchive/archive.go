package sitesagearchive

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/model"
)

const DefaultRetentionDays = 90

// ArchiveResult summarizes a retention archive run.
type ArchiveResult struct {
	RetentionDays int    `json:"retention_days"`
	ArchivedCount int64  `json:"archived_count"`
	Cutoff        string `json:"cutoff"`
}

// ArchiveOldMessages moves sage_messages older than retentionDays to sage_messages_archive.
func ArchiveOldMessages(db *gorm.DB, retentionDays int) (*ArchiveResult, error) {
	if db == nil {
		return nil, fmt.Errorf("database unavailable")
	}
	if retentionDays <= 0 {
		retentionDays = DefaultRetentionDays
	}
	cutoff := time.Now().UTC().AddDate(0, 0, -retentionDays)

	if err := db.Exec(fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (LIKE %s INCLUDING ALL)
	`, model.TableSageMessagesArchive, model.TableSageMessages)).Error; err != nil {
		return nil, err
	}

	sql := fmt.Sprintf(`
		WITH moved AS (
			DELETE FROM %s WHERE created_at < ? RETURNING *
		)
		INSERT INTO %s SELECT * FROM moved
	`, model.TableSageMessages, model.TableSageMessagesArchive)

	res := db.Exec(sql, cutoff)
	if res.Error != nil {
		return nil, res.Error
	}

	return &ArchiveResult{
		RetentionDays: retentionDays,
		ArchivedCount: res.RowsAffected,
		Cutoff:        cutoff.Format(time.RFC3339),
	}, nil
}
