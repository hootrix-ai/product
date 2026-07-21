package sitecredit

import (
	"context"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
)

type LedgerEntryPublic struct {
	PublicID           string   `json:"id"`
	Type               string   `json:"type"`
	OriginalCredits    float64  `json:"original_credits,omitempty"`
	RemainingCredits   float64  `json:"remaining_credits,omitempty"`
	Amount             float64  `json:"amount,omitempty"`
	Status             string   `json:"status"`
	GrantedAt          string   `json:"granted_at"`
	ExpiresAt          *string  `json:"expires_at,omitempty"`
	AmountPaidCents    *int64   `json:"amount_paid_cents,omitempty"`
	Currency           string   `json:"currency,omitempty"`
	InvoicePDFURL      string   `json:"invoice_pdf_url,omitempty"`
	ProviderReceiptRef string                   `json:"provider_receipt_ref,omitempty"`
	ConsumptionDetail *LedgerConsumptionDetail `json:"consumption_detail,omitempty"`
}

type LedgerPage struct {
	Items      []LedgerEntryPublic `json:"items"`
	Page       int                 `json:"page"`
	PageSize   int                 `json:"page_size"`
	TotalCount int64               `json:"total_count"`
}

func ListLedger(ctx context.Context, db *gorm.DB, userID uint64, page, pageSize int) (*LedgerPage, *httpv1.APIError) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	var total int64
	if err := db.Model(&model.SiteCreditLedger{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, internalErr()
	}
	var rows []model.SiteCreditLedger
	offset := (page - 1) * pageSize
	if err := db.Where("user_id = ?", userID).Order("granted_at DESC, id DESC").Offset(offset).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, internalErr()
	}
	items := make([]LedgerEntryPublic, 0, len(rows))
	for _, r := range rows {
		items = append(items, ledgerToPublic(r))
	}
	return &LedgerPage{Items: items, Page: page, PageSize: pageSize, TotalCount: total}, nil
}

func ledgerToPublic(r model.SiteCreditLedger) LedgerEntryPublic {
	e := LedgerEntryPublic{
		PublicID:           r.PublicID,
		Type:               r.Type,
		Status:             r.Status,
		GrantedAt:          r.GrantedAt.UTC().Format(time.RFC3339),
		AmountPaidCents:    r.AmountPaidCents,
		Currency:           r.Currency,
		InvoicePDFURL:      r.InvoicePDFURL,
		ProviderReceiptRef: r.ProviderReceiptRef,
	}
	if r.Type == model.CreditLedgerTypeConsumption {
		e.Amount = r.Amount
		e.ConsumptionDetail = consumptionDetailFromMetadata(r.MetadataJSON)
	} else {
		e.OriginalCredits = r.OriginalCredits
		e.RemainingCredits = r.RemainingCredits
	}
	if r.ExpiresAt != nil {
		s := r.ExpiresAt.UTC().Format(time.RFC3339)
		e.ExpiresAt = &s
	}
	return e
}

func ExpireLots(ctx context.Context, db *gorm.DB) error {
	now := time.Now().UTC()
	var userIDs []uint64
	if err := db.Model(&model.SiteCreditLedger{}).
		Where("status = ? AND expires_at IS NOT NULL AND expires_at <= ?", model.CreditLedgerStatusActive, now).
		Distinct("user_id").
		Pluck("user_id", &userIDs).Error; err != nil {
		return err
	}
	if err := db.Model(&model.SiteCreditLedger{}).
		Where("status = ? AND expires_at IS NOT NULL AND expires_at <= ?", model.CreditLedgerStatusActive, now).
		Update("status", model.CreditLedgerStatusExpired).Error; err != nil {
		return err
	}
	for _, uid := range userIDs {
		var u model.SiteUser
		if db.Where("id = ?", uid).First(&u).Error == nil {
			_ = db.Transaction(func(tx *gorm.DB) error {
				return syncAccountSnapshot(tx, uid)
			})
			invalidateBalanceCache(ctx, u.PublicID)
		}
	}
	return nil
}

func ListPackages(ctx context.Context, db *gorm.DB) ([]model.SiteCreditPackage, *httpv1.APIError) {
	var pkgs []model.SiteCreditPackage
	if err := db.Where("enabled = ?", true).Order("sort_order ASC").Find(&pkgs).Error; err != nil {
		return nil, internalErr()
	}
	return pkgs, nil
}

func GrantSignupBonus(ctx context.Context, db *gorm.DB, u *model.SiteUser) *httpv1.APIError {
	exp := time.Now().UTC().AddDate(0, 0, grantValidityDays())
	_, apiErr := Grant(ctx, db, GrantInput{
		UserID:         u.ID,
		UserPublicID:   u.PublicID,
		Type:           model.CreditLedgerTypeSignUp,
		Credits:        signupGrantCredits(),
		ExpiresAt:      &exp,
		IdempotencyKey: "sign_up:" + u.PublicID,
	})
	return apiErr
}
