package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	CreditLedgerTypeSignUp         = "sign_up"
	CreditLedgerTypePurchase       = "purchase"
	CreditLedgerTypeReferralReward = "referral_reward"
	CreditLedgerTypeInvitedBonus   = "invited_bonus"
	CreditLedgerTypeAdminGrant     = "admin_grant"
	CreditLedgerTypeConsumption    = "consumption"

	CreditLedgerStatusActive    = "active"
	CreditLedgerStatusExpired   = "expired"
	CreditLedgerStatusExhausted = "exhausted"
)

// SiteCreditLedger grant lots and consumption rows.
type SiteCreditLedger struct {
	ID                 uint64     `gorm:"primaryKey;autoIncrement"`
	PublicID           string     `gorm:"column:public_id;type:uuid;uniqueIndex:ux_credit_ledger_public_id;not null"`
	UserID             uint64     `gorm:"column:user_id;index:ix_credit_ledger_user_id;index:idx_credit_ledger_consume,priority:1;not null"`
	Type               string     `gorm:"column:type;size:32;not null"`
	OriginalCredits    float64    `gorm:"column:original_credits;type:decimal(18,4);not null;default:0"`
	RemainingCredits   float64    `gorm:"column:remaining_credits;type:decimal(18,4);not null;default:0"`
	Amount             float64    `gorm:"column:amount;type:decimal(18,4);not null;default:0"`
	Status             string     `gorm:"column:status;size:16;not null;default:active;index:idx_credit_ledger_consume,priority:2"`
	GrantedAt          time.Time  `gorm:"column:granted_at;not null;index:idx_credit_ledger_consume,priority:4"`
	ExpiresAt          *time.Time `gorm:"column:expires_at;index:idx_credit_ledger_consume,priority:3"`
	IdempotencyKey     *string    `gorm:"column:idempotency_key;size:128;uniqueIndex:ux_credit_ledger_idempotency"`
	PaymentOrderID     *uint64    `gorm:"column:payment_order_id;index"`
	AmountPaidCents    *int64     `gorm:"column:amount_paid_cents"`
	Currency           string     `gorm:"column:currency;size:3"`
	InvoicePDFURL      string     `gorm:"column:invoice_pdf_url;size:2048"`
	ProviderReceiptRef string     `gorm:"column:provider_receipt_ref;size:128"`
	MetadataJSON       string     `gorm:"column:metadata_json;type:text"`
	CreatedAt          time.Time  `gorm:"column:created_at"`
}

func (*SiteCreditLedger) TableName() string { return "credit_ledger" }

func (r *SiteCreditLedger) BeforeCreate(tx *gorm.DB) error {
	if r.PublicID == "" {
		r.PublicID = uuid.New().String()
	}
	if r.GrantedAt.IsZero() {
		r.GrantedAt = time.Now().UTC()
	}
	if r.Status == "" {
		r.Status = CreditLedgerStatusActive
	}
	return nil
}

// SiteUserCreditAccount balance snapshot for fast reads.
type SiteUserCreditAccount struct {
	UserID           uint64    `gorm:"primaryKey;column:user_id"`
	AvailableBalance float64   `gorm:"column:available_balance;type:decimal(18,4);not null;default:0"`
	Deficit          bool      `gorm:"column:deficit;not null;default:false"`
	UpdatedAt        time.Time `gorm:"column:updated_at"`
}

func (*SiteUserCreditAccount) TableName() string { return "user_credit_accounts" }

// SiteReferralCode per-user referral code.
type SiteReferralCode struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement"`
	UserID        uint64    `gorm:"column:user_id;uniqueIndex:ux_referral_codes_user_id;not null"`
	Code          string    `gorm:"column:code;size:32;uniqueIndex:ux_referral_codes_code;not null"`
	TotalReferred int       `gorm:"column:total_referred;not null;default:0"`
	CreatedAt     time.Time `gorm:"column:created_at"`
}

func (*SiteReferralCode) TableName() string { return "referral_codes" }

// SiteCreditMeterRule configurable usage pricing.
type SiteCreditMeterRule struct {
	ID             uint64     `gorm:"primaryKey;autoIncrement"`
	Slug           string     `gorm:"column:slug;size:64;uniqueIndex:ux_credit_meter_rules_slug;not null"`
	Category       string     `gorm:"column:category;size:32;not null;index:ix_credit_meter_rules_category"`
	DisplayNameEN  string     `gorm:"column:display_name_en;size:255;not null"`
	DisplayNameZH  string     `gorm:"column:display_name_zh;size:255;not null"`
	Unit           string     `gorm:"column:unit;size:32;not null"`
	UnitSize       float64    `gorm:"column:unit_size;type:decimal(18,4);not null;default:1"`
	CreditsPerUnit float64    `gorm:"column:credits_per_unit;type:decimal(18,4);not null"`
	RouteKey       string     `gorm:"column:route_key;size:128"`
	Enabled        bool       `gorm:"column:enabled;not null;default:true"`
	EffectiveFrom  time.Time  `gorm:"column:effective_from;not null"`
	EffectiveTo    *time.Time `gorm:"column:effective_to"`
	SortOrder      int        `gorm:"column:sort_order;not null;default:0"`
	MetadataJSON   string     `gorm:"column:metadata_json;type:text"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

func (*SiteCreditMeterRule) TableName() string { return "credit_meter_rules" }

// SiteCreditPackage purchasable credit bundles.
type SiteCreditPackage struct {
	ID              uint64    `gorm:"primaryKey;autoIncrement"`
	Slug            string    `gorm:"column:slug;size:32;uniqueIndex:ux_credit_packages_slug;not null"`
	Credits         float64   `gorm:"column:credits;type:decimal(18,4);not null"`
	PriceUSDCents   int64     `gorm:"column:price_usd_cents;not null"`
	PriceCNYCents   int64     `gorm:"column:price_cny_cents;not null"`
	SavingsLabelEN  string    `gorm:"column:savings_label_en;size:64"`
	SavingsLabelZH  string    `gorm:"column:savings_label_zh;size:64"`
	StripePriceID   string    `gorm:"column:stripe_price_id;size:128"`
	Enabled         bool      `gorm:"column:enabled;not null;default:true"`
	SortOrder       int       `gorm:"column:sort_order;not null;default:0"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}

func (*SiteCreditPackage) TableName() string { return "credit_packages" }

const (
	PaymentProviderStripe    = "stripe"
	PaymentProviderWeChatPay = "wechat_pay"
	PaymentProviderAlipay    = "alipay"

	PaymentOrderStatusPending  = "pending"
	PaymentOrderStatusPaid     = "paid"
	PaymentOrderStatusFailed   = "failed"
	PaymentOrderStatusExpired  = "expired"
	PaymentOrderStatusRefunded = "refunded"
)

// SiteCreditPaymentOrder unified checkout order.
type SiteCreditPaymentOrder struct {
	ID                    uint64     `gorm:"primaryKey;autoIncrement"`
	PublicID              string     `gorm:"column:public_id;type:uuid;uniqueIndex:ux_credit_payment_orders_public_id;not null"`
	UserID                uint64     `gorm:"column:user_id;index:ix_credit_payment_orders_user_id;not null"`
	PackageSlug           string     `gorm:"column:package_slug;size:32;not null"`
	Provider              string     `gorm:"column:provider;size:16;not null"`
	Status                string     `gorm:"column:status;size:16;not null;default:pending"`
	AmountCents           int64      `gorm:"column:amount_cents;not null"`
	Currency              string     `gorm:"column:currency;size:3;not null"`
	OutTradeNo            string     `gorm:"column:out_trade_no;size:64;uniqueIndex:ux_credit_payment_orders_out_trade_no;not null"`
	ProviderTransactionID string     `gorm:"column:provider_transaction_id;size:128"`
	CheckoutURL           string     `gorm:"column:checkout_url;type:text"`
	CodeURL               string     `gorm:"column:code_url;type:text"`
	PaidAt                *time.Time `gorm:"column:paid_at"`
	ExpiresAt             time.Time  `gorm:"column:expires_at;not null"`
	IdempotencyKey        *string    `gorm:"column:idempotency_key;size:128;uniqueIndex:ux_credit_payment_orders_idempotency"`
	NotifyPayloadJSON     string     `gorm:"column:notify_payload_json;type:text"`
	LedgerID              *uint64    `gorm:"column:ledger_id"`
	CreatedAt             time.Time  `gorm:"column:created_at"`
	UpdatedAt             time.Time  `gorm:"column:updated_at"`
}

func (*SiteCreditPaymentOrder) TableName() string { return "credit_payment_orders" }

func (o *SiteCreditPaymentOrder) BeforeCreate(tx *gorm.DB) error {
	if o.PublicID == "" {
		o.PublicID = uuid.New().String()
	}
	return nil
}
