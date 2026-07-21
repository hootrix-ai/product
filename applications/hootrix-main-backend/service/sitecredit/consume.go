package sitecredit

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
)

type ConsumeInput struct {
	UserID         uint64
	UserPublicID   string
	MeterSlug      string
	Quantity       float64
	Amount         float64 // if > 0, skip CalculateCharge
	IdempotencyKey string
	Metadata       map[string]interface{}
}

func CalculateCharge(ctx context.Context, db *gorm.DB, meterSlug string, quantity float64) (float64, *httpv1.APIError) {
	if quantity <= 0 {
		return 0, nil
	}
	rule, apiErr := loadMeterRule(ctx, db, meterSlug)
	if apiErr != nil {
		return 0, apiErr
	}
	if meterSlug == "storage.spans_per_100" {
		return linearMeterCredits(quantity, rule.UnitSize, rule.CreditsPerUnit), nil
	}
	if meterSlug == "storage.attachment_gb" {
		return CalculateAttachmentCredits(quantity), nil
	}
	units := ceilDiv(quantity, rule.UnitSize)
	amount := roundCredits(units * rule.CreditsPerUnit)
	if amount <= 0 && quantity > 0 {
		amount = roundCredits(rule.CreditsPerUnit)
	}
	return amount, nil
}

// linearMeterCredits bills proportionally (e.g. 17 spans → 0.17 credits at 1 credit / 100 spans).
func linearMeterCredits(quantity, unitSize, creditsPerUnit float64) float64 {
	if quantity <= 0 || unitSize <= 0 {
		return 0
	}
	return roundCredits(quantity / unitSize * creditsPerUnit)
}

func Consume(ctx context.Context, db *gorm.DB, in ConsumeInput) (float64, *httpv1.APIError) {
	if db == nil {
		return 0, internalErr()
	}
	amount := in.Amount
	if amount <= 0 {
		var apiErr *httpv1.APIError
		amount, apiErr = CalculateCharge(ctx, db, in.MeterSlug, in.Quantity)
		if apiErr != nil {
			return 0, apiErr
		}
	}
	if amount <= 0 {
		return 0, nil
	}
	if in.IdempotencyKey != "" {
		var existing model.SiteCreditLedger
		if err := db.Where("idempotency_key = ?", in.IdempotencyKey).First(&existing).Error; err == nil {
			return existing.Amount, nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, internalErr()
		}
	}
	meta := in.Metadata
	if meta == nil {
		meta = map[string]interface{}{}
	}
	if in.MeterSlug != "" {
		meta["meter_slug"] = in.MeterSlug
	}
	if in.Quantity > 0 {
		meta["quantity"] = in.Quantity
	}
	metaJSON, _ := json.Marshal(meta)

	txErr := db.Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		var lots []model.SiteCreditLedger
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND type != ? AND status = ? AND remaining_credits > 0 AND (expires_at IS NULL OR expires_at > ?)",
				in.UserID, model.CreditLedgerTypeConsumption, model.CreditLedgerStatusActive, now).
			Order("expires_at ASC NULLS LAST, granted_at ASC").
			Find(&lots).Error; err != nil {
			return err
		}
		remaining := amount
		for i := range lots {
			if remaining <= 0 {
				break
			}
			lot := lots[i]
			deduct := remaining
			if lot.RemainingCredits < deduct {
				deduct = lot.RemainingCredits
			}
			newRem := roundCredits(lot.RemainingCredits - deduct)
			status := model.CreditLedgerStatusActive
			if newRem <= 0 {
				newRem = 0
				status = model.CreditLedgerStatusExhausted
			}
			if err := tx.Model(&lot).Updates(map[string]interface{}{
				"remaining_credits": newRem,
				"status":            status,
			}).Error; err != nil {
				return err
			}
			remaining = roundCredits(remaining - deduct)
		}
		// Allow negative balance tracking via consumption even if insufficient lots
		cons := model.SiteCreditLedger{
			UserID:    in.UserID,
			Type:      model.CreditLedgerTypeConsumption,
			Amount:    amount,
			Status:    model.CreditLedgerStatusActive,
			GrantedAt: now,
			MetadataJSON: string(metaJSON),
		}
		if in.IdempotencyKey != "" {
			k := in.IdempotencyKey
			cons.IdempotencyKey = &k
		}
		if err := tx.Create(&cons).Error; err != nil {
			return err
		}
		return syncAccountSnapshot(tx, in.UserID)
	})
	if txErr != nil {
		return 0, internalErr()
	}
	if in.UserPublicID != "" {
		invalidateBalanceCache(ctx, in.UserPublicID)
	}
	return amount, nil
}

func CheckDeficit(ctx context.Context, db *gorm.DB, userPublicID string) (bool, *httpv1.APIError) {
	bal, apiErr := GetBalanceByPublicID(ctx, db, userPublicID)
	if apiErr != nil {
		return false, apiErr
	}
	return bal.Deficit, nil
}
