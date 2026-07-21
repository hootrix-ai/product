package sitecredit

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
)

type UsageDayPoint struct {
	Date    string             `json:"date"`
	ByMeter map[string]float64 `json:"by_meter"`
	Total   float64            `json:"total"`
}

type UsageHistoryResult struct {
	Days  int             `json:"days"`
	Items []UsageDayPoint `json:"items"`
}

func ListUsageHistory(ctx context.Context, db *gorm.DB, userID uint64, days int) (*UsageHistoryResult, *httpv1.APIError) {
	if db == nil {
		return nil, internalErr()
	}
	if days <= 0 {
		days = 30
	}
	if days > 90 {
		days = 90
	}
	now := time.Now().UTC()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))

	var rows []model.SiteCreditLedger
	if err := db.Where("user_id = ? AND type = ? AND granted_at >= ?", userID, model.CreditLedgerTypeConsumption, start).
		Order("granted_at ASC").
		Find(&rows).Error; err != nil {
		return nil, internalErr()
	}

	byDate := map[string]map[string]float64{}
	for _, row := range rows {
		day := row.GrantedAt.UTC().Format("2006-01-02")
		if byDate[day] == nil {
			byDate[day] = map[string]float64{}
		}
		slug := consumptionMeterSlug(row.MetadataJSON)
		byDate[day][slug] = roundCredits(byDate[day][slug] + row.Amount)
	}

	items := make([]UsageDayPoint, 0, days)
	for i := 0; i < days; i++ {
		day := start.AddDate(0, 0, i).Format("2006-01-02")
		meters := byDate[day]
		if meters == nil {
			meters = map[string]float64{}
		}
		total := 0.0
		for _, v := range meters {
			total = roundCredits(total + v)
		}
		items = append(items, UsageDayPoint{Date: day, ByMeter: meters, Total: total})
	}
	return &UsageHistoryResult{Days: days, Items: items}, nil
}

func consumptionMeterSlug(metadataJSON string) string {
	metadataJSON = strings.TrimSpace(metadataJSON)
	if metadataJSON == "" {
		return "unknown"
	}
	var meta map[string]interface{}
	if json.Unmarshal([]byte(metadataJSON), &meta) != nil {
		return "unknown"
	}
	if slug, ok := meta["meter_slug"].(string); ok && strings.TrimSpace(slug) != "" {
		return strings.TrimSpace(slug)
	}
	return "unknown"
}
