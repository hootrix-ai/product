package sageretention

import (
	"context"
	"log"
	"time"

	"hootrix-main-backend/service/siteretention"
)

// ExpiresAtForOwner computes write-time expiry for a Sage message.
func ExpiresAtForOwner(ctx context.Context, ownerPublicID string, createdAt time.Time) time.Time {
	createdAt = createdAt.UTC()
	days, err := siteretention.EffectiveRetentionDaysForOwner(ctx, ownerPublicID)
	if err != nil {
		log.Printf("[sageretention] effective days for owner=%s: %v; using default", ownerPublicID, err)
		days = siteretention.PolicyFromConfig().DefaultDays
	}
	if days <= 0 {
		days = siteretention.PolicyFromConfig().DefaultDays
	}
	return createdAt.AddDate(0, 0, days)
}
