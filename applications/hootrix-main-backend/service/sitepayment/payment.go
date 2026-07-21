package sitepayment

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/sitecredit"
)

type CheckoutResult struct {
	OrderID     string `json:"order_id"`
	Provider    string `json:"provider"`
	CheckoutURL string `json:"checkout_url,omitempty"`
	CodeURL     string `json:"code_url,omitempty"`
	Status      string `json:"status"`
}

type OrderPublic struct {
	ID                    string  `json:"id"`
	PackageSlug           string  `json:"package_slug"`
	Provider              string  `json:"provider"`
	Status                string  `json:"status"`
	AmountCents           int64   `json:"amount_cents"`
	Currency              string  `json:"currency"`
	CheckoutURL           string  `json:"checkout_url,omitempty"`
	CodeURL               string  `json:"code_url,omitempty"`
	ExpiresAt             string  `json:"expires_at"`
	PaidAt                *string `json:"paid_at,omitempty"`
	ProviderTransactionID string  `json:"provider_transaction_id,omitempty"`
}

func newOutTradeNo() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("hx_%s_%s", time.Now().UTC().Format("20060102150405"), hex.EncodeToString(b))
}

func siteBaseURL() string {
	if v := strings.TrimSpace(os.Getenv("MAIN_SITE_PUBLIC_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "http://localhost:3000"
}

func billingReturnURL(orderPublicID string) string {
	return fmt.Sprintf("%s/settings/billing?order_id=%s", siteBaseURL(), orderPublicID)
}

func CreateCheckout(ctx context.Context, db *gorm.DB, u *model.SiteUser, packageSlug, provider, idempotencyKey string) (*CheckoutResult, *httpv1.APIError) {
	packageSlug = strings.TrimSpace(strings.ToLower(packageSlug))
	provider = strings.TrimSpace(strings.ToLower(provider))
	if packageSlug == "" || provider == "" {
		return nil, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Package and provider required.", MessageZH: "须指定套餐与支付方式。"}
	}
	var pkg model.SiteCreditPackage
	if err := db.Where("slug = ? AND enabled = ?", packageSlug, true).First(&pkg).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "Package not found.", MessageZH: "套餐不存在。"}
		}
		return nil, internalErr()
	}
	if idempotencyKey != "" {
		var existing model.SiteCreditPaymentOrder
		if err := db.Where("idempotency_key = ? AND user_id = ?", idempotencyKey, u.ID).First(&existing).Error; err == nil {
			return orderToCheckout(&existing), nil
		}
	}

	var amount int64
	var currency string
	switch provider {
	case model.PaymentProviderStripe:
		amount = pkg.PriceUSDCents
		currency = "USD"
	case model.PaymentProviderWeChatPay, model.PaymentProviderAlipay:
		amount = pkg.PriceCNYCents
		currency = "CNY"
	default:
		return nil, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Unsupported payment provider.", MessageZH: "不支持的支付方式。"}
	}

	order := model.SiteCreditPaymentOrder{
		PublicID:     uuid.New().String(),
		UserID:       u.ID,
		PackageSlug:  pkg.Slug,
		Provider:     provider,
		Status:       model.PaymentOrderStatusPending,
		AmountCents:  amount,
		Currency:     currency,
		OutTradeNo:   newOutTradeNo(),
		ExpiresAt:    time.Now().UTC().Add(sitecredit.PaymentOrderTTL()),
	}
	if idempotencyKey != "" {
		k := idempotencyKey
		order.IdempotencyKey = &k
	}

	var apiErr *httpv1.APIError
	switch provider {
	case model.PaymentProviderStripe:
		apiErr = initStripeCheckout(ctx, db, u, &pkg, &order)
	case model.PaymentProviderWeChatPay:
		apiErr = initWeChatNative(ctx, &order, &pkg)
	case model.PaymentProviderAlipay:
		apiErr = initAlipayCheckout(ctx, &order, &pkg)
	default:
		apiErr = &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "Unsupported provider.", MessageZH: "不支持的支付方式。"}
	}
	if apiErr != nil {
		return nil, apiErr
	}
	if err := db.Create(&order).Error; err != nil {
		log.Printf("[sitepayment] create order failed: %v", err)
		return nil, internalErr()
	}
	return orderToCheckout(&order), nil
}

func orderToCheckout(o *model.SiteCreditPaymentOrder) *CheckoutResult {
	return &CheckoutResult{
		OrderID:     o.PublicID,
		Provider:    o.Provider,
		CheckoutURL: o.CheckoutURL,
		CodeURL:     o.CodeURL,
		Status:      o.Status,
	}
}

func GetOrder(ctx context.Context, db *gorm.DB, userID uint64, orderPublicID string) (*OrderPublic, *httpv1.APIError) {
	var o model.SiteCreditPaymentOrder
	if err := db.Where("public_id = ? AND user_id = ?", orderPublicID, userID).First(&o).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "Order not found.", MessageZH: "订单不存在。"}
		}
		return nil, internalErr()
	}
	if o.Status == model.PaymentOrderStatusPending {
		synced := false
		switch o.Provider {
		case model.PaymentProviderAlipay:
			synced = TrySyncAlipayOrder(ctx, db, &o)
		case model.PaymentProviderStripe:
			synced = TrySyncStripeOrder(ctx, db, &o)
		}
		if synced {
			if err := db.Where("public_id = ? AND user_id = ?", orderPublicID, userID).First(&o).Error; err != nil {
				return nil, internalErr()
			}
		}
	}
	return orderToPublic(&o), nil
}

func orderToPublic(o *model.SiteCreditPaymentOrder) *OrderPublic {
	out := &OrderPublic{
		ID:                    o.PublicID,
		PackageSlug:           o.PackageSlug,
		Provider:              o.Provider,
		Status:                o.Status,
		AmountCents:           o.AmountCents,
		Currency:              o.Currency,
		CheckoutURL:           o.CheckoutURL,
		CodeURL:               o.CodeURL,
		ExpiresAt:             o.ExpiresAt.UTC().Format(time.RFC3339),
		ProviderTransactionID: o.ProviderTransactionID,
	}
	if o.PaidAt != nil {
		s := o.PaidAt.UTC().Format(time.RFC3339)
		out.PaidAt = &s
	}
	return out
}

func MarkPaid(ctx context.Context, db *gorm.DB, outTradeNo, providerTxnID, notifyPayload string) (*model.SiteCreditPaymentOrder, *httpv1.APIError) {
	var order model.SiteCreditPaymentOrder
	if err := db.Where("out_trade_no = ?", outTradeNo).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "Order not found.", MessageZH: "订单不存在。"}
		}
		return nil, internalErr()
	}
	if order.Status == model.PaymentOrderStatusPaid {
		return &order, nil
	}
	if order.Status != model.PaymentOrderStatusPending {
		return nil, &httpv1.APIError{Code: "invalid_state", HTTPStatus: 409, MessageEN: "Order not payable.", MessageZH: "订单不可支付。"}
	}

	var u model.SiteUser
	if err := db.Where("id = ?", order.UserID).First(&u).Error; err != nil {
		return nil, internalErr()
	}
	var pkg model.SiteCreditPackage
	if err := db.Where("slug = ?", order.PackageSlug).First(&pkg).Error; err != nil {
		return nil, internalErr()
	}

	now := time.Now().UTC()
	var ledgerID uint64
	txErr := db.Transaction(func(tx *gorm.DB) error {
		paid := now
		updates := map[string]interface{}{
			"status":                  model.PaymentOrderStatusPaid,
			"paid_at":                 &paid,
			"provider_transaction_id": providerTxnID,
			"notify_payload_json":     notifyPayload,
			"updated_at":              now,
		}
		if err := tx.Model(&order).Updates(updates).Error; err != nil {
			return err
		}
		exp := now.AddDate(0, 0, sitecredit.PurchaseValidityDays())
		amt := order.AmountCents
		ledger, apiErr := sitecredit.GrantInTx(ctx, tx, sitecredit.GrantInput{
			UserID:             u.ID,
			UserPublicID:       u.PublicID,
			Type:               model.CreditLedgerTypePurchase,
			Credits:            pkg.Credits,
			ExpiresAt:          &exp,
			IdempotencyKey:     "purchase:" + order.PublicID,
			PaymentOrderID:     &order.ID,
			AmountPaidCents:    &amt,
			Currency:           order.Currency,
			ProviderReceiptRef: providerTxnID,
			Metadata: map[string]interface{}{
				"package_slug": pkg.Slug,
				"provider":     order.Provider,
			},
		})
		if apiErr != nil {
			return fmt.Errorf(apiErr.MessageEN)
		}
		ledgerID = ledger.ID
		return tx.Model(&order).Update("ledger_id", ledgerID).Error
	})
	if txErr != nil {
		log.Printf("[sitepayment] mark paid transaction failed out_trade_no=%s: %v", outTradeNo, txErr)
		return nil, internalErr()
	}
	order.Status = model.PaymentOrderStatusPaid
	order.PaidAt = &now
	order.ProviderTransactionID = providerTxnID
	order.LedgerID = &ledgerID
	sitecredit.InvalidateBalanceCache(ctx, u.PublicID)
	return &order, nil
}

func ExpirePendingOrders(ctx context.Context, db *gorm.DB) error {
	now := time.Now().UTC()
	return db.Model(&model.SiteCreditPaymentOrder{}).
		Where("status = ? AND expires_at <= ?", model.PaymentOrderStatusPending, now).
		Update("status", model.PaymentOrderStatusExpired).Error
}

func internalErr() *httpv1.APIError {
	return &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Payment service error.", MessageZH: "支付服务错误。"}
}
