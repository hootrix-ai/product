package sitecredit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
)

type GrantInput struct {
	UserID         uint64
	UserPublicID   string
	Type           string
	Credits        float64
	ExpiresAt      *time.Time
	IdempotencyKey string
	PaymentOrderID *uint64
	AmountPaidCents *int64
	Currency       string
	InvoicePDFURL  string
	ProviderReceiptRef string
	Metadata       map[string]interface{}
}

type BalanceResult struct {
	Available     float64 `json:"available"`
	Deficit       bool    `json:"deficit"`
	UsedThisMonth float64 `json:"used_this_month"`
	NextResetAt   string  `json:"next_reset_at"`
}

func syncAccountSnapshot(tx *gorm.DB, userID uint64) error {
	var activeSum float64
	now := time.Now().UTC()
	err := tx.Model(&model.SiteCreditLedger{}).
		Where("user_id = ? AND type != ? AND status = ? AND remaining_credits > 0 AND (expires_at IS NULL OR expires_at > ?)",
			userID, model.CreditLedgerTypeConsumption, model.CreditLedgerStatusActive, now).
		Select("COALESCE(SUM(remaining_credits), 0)").
		Scan(&activeSum).Error
	if err != nil {
		return err
	}
	activeSum = roundCredits(activeSum)
	deficit := activeSum <= 0
	var acct model.SiteUserCreditAccount
	err = tx.Where("user_id = ?", userID).First(&acct).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		acct = model.SiteUserCreditAccount{UserID: userID, AvailableBalance: activeSum, Deficit: deficit, UpdatedAt: now}
		return tx.Create(&acct).Error
	}
	if err != nil {
		return err
	}
	return tx.Model(&acct).Updates(map[string]interface{}{
		"available_balance": activeSum,
		"deficit":           deficit,
		"updated_at":        now,
	}).Error
}

func Grant(ctx context.Context, db *gorm.DB, in GrantInput) (*model.SiteCreditLedger, *httpv1.APIError) {
	if db == nil {
		return nil, internalErr()
	}
	var row *model.SiteCreditLedger
	txErr := db.Transaction(func(tx *gorm.DB) error {
		var apiErr *httpv1.APIError
		row, apiErr = grantOnDB(ctx, tx, in)
		if apiErr != nil {
			return fmt.Errorf("%s", apiErr.Code)
		}
		return nil
	})
	if txErr != nil {
		if row == nil {
			return nil, internalErr()
		}
	}
	return row, nil
}

func grantOnDB(ctx context.Context, tx *gorm.DB, in GrantInput) (*model.SiteCreditLedger, *httpv1.APIError) {
	if in.UserID == 0 || in.Credits <= 0 {
		return nil, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Invalid grant.", MessageZH: "赠额参数无效。"}
	}
	credits := roundCredits(in.Credits)
	if in.IdempotencyKey != "" {
		var existing model.SiteCreditLedger
		if err := tx.Where("idempotency_key = ?", in.IdempotencyKey).First(&existing).Error; err == nil {
			return &existing, nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, internalErr()
		}
	}
	metaJSON := ""
	if in.Metadata != nil {
		b, _ := json.Marshal(in.Metadata)
		metaJSON = string(b)
	}
	expires := in.ExpiresAt
	if expires == nil && in.Type != model.CreditLedgerTypeConsumption {
		t := time.Now().UTC().AddDate(0, 0, grantValidityDays())
		if in.Type == model.CreditLedgerTypePurchase {
			t = time.Now().UTC().AddDate(0, 0, purchaseValidityDays())
		}
		expires = &t
	}
	row := model.SiteCreditLedger{
		UserID:             in.UserID,
		Type:               in.Type,
		OriginalCredits:    credits,
		RemainingCredits:   credits,
		Status:             model.CreditLedgerStatusActive,
		GrantedAt:          time.Now().UTC(),
		ExpiresAt:          expires,
		PaymentOrderID:     in.PaymentOrderID,
		AmountPaidCents:    in.AmountPaidCents,
		Currency:           in.Currency,
		InvoicePDFURL:      in.InvoicePDFURL,
		ProviderReceiptRef: in.ProviderReceiptRef,
		MetadataJSON:       metaJSON,
	}
	if in.IdempotencyKey != "" {
		k := in.IdempotencyKey
		row.IdempotencyKey = &k
	}
	if err := tx.Create(&row).Error; err != nil {
		return nil, internalErr()
	}
	if err := syncAccountSnapshot(tx, in.UserID); err != nil {
		return nil, internalErr()
	}
	if in.UserPublicID != "" {
		invalidateBalanceCache(ctx, in.UserPublicID)
	}
	return &row, nil
}

// GrantInTx grants credits within an existing transaction.
func GrantInTx(ctx context.Context, tx *gorm.DB, in GrantInput) (*model.SiteCreditLedger, *httpv1.APIError) {
	return grantOnDB(ctx, tx, in)
}

func monthlyConsumptionUsed(db *gorm.DB, userID uint64) (float64, error) {
	now := time.Now().UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	var sum float64
	err := db.Model(&model.SiteCreditLedger{}).
		Where("user_id = ? AND type = ? AND granted_at >= ?", userID, model.CreditLedgerTypeConsumption, monthStart).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&sum).Error
	if err != nil {
		return 0, err
	}
	return roundCredits(sum), nil
}

func nextMonthlyResetDate(now time.Time) string {
	return time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}

func enrichBalanceResult(db *gorm.DB, userID uint64, res *BalanceResult) *httpv1.APIError {
	now := time.Now().UTC()
	res.NextResetAt = nextMonthlyResetDate(now)
	used, err := monthlyConsumptionUsed(db, userID)
	if err != nil {
		return internalErr()
	}
	res.UsedThisMonth = used
	return nil
}

func GetBalanceByUserID(ctx context.Context, db *gorm.DB, userID uint64, userPublicID string) (*BalanceResult, *httpv1.APIError) {
	now := time.Now().UTC()
	nextReset := nextMonthlyResetDate(now)
	if userPublicID != "" {
		if avail, deficit, ok := getBalanceCache(ctx, userPublicID); ok {
			res := &BalanceResult{Available: avail, Deficit: deficit, NextResetAt: nextReset}
			if apiErr := enrichBalanceResult(db, userID, res); apiErr != nil {
				return nil, apiErr
			}
			return res, nil
		}
	}
	var acct model.SiteUserCreditAccount
	err := db.Where("user_id = ?", userID).First(&acct).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		res := &BalanceResult{Available: 0, Deficit: true, NextResetAt: nextReset}
		if apiErr := enrichBalanceResult(db, userID, res); apiErr != nil {
			return nil, apiErr
		}
		if userPublicID != "" {
			setBalanceCache(ctx, userPublicID, 0, true)
		}
		return res, nil
	}
	if err != nil {
		return nil, internalErr()
	}
	res := &BalanceResult{
		Available:   roundCredits(acct.AvailableBalance),
		Deficit:     acct.Deficit,
		NextResetAt: nextReset,
	}
	if apiErr := enrichBalanceResult(db, userID, res); apiErr != nil {
		return nil, apiErr
	}
	if userPublicID != "" {
		setBalanceCache(ctx, userPublicID, res.Available, res.Deficit)
	}
	return res, nil
}

func GetBalanceByPublicID(ctx context.Context, db *gorm.DB, userPublicID string) (*BalanceResult, *httpv1.APIError) {
	var u model.SiteUser
	if err := db.Where("public_id = ?", userPublicID).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "User not found.", MessageZH: "用户不存在。"}
		}
		return nil, internalErr()
	}
	return GetBalanceByUserID(ctx, db, u.ID, userPublicID)
}

func internalErr() *httpv1.APIError {
	return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Credit service error.", MessageZH: "积分服务错误。"}
}

func ceilDiv(a, b float64) float64 {
	if b <= 0 {
		return 0
	}
	return math.Ceil(a/b - 1e-9)
}
