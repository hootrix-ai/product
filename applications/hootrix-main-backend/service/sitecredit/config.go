package sitecredit

import (
	"os"
	"strconv"
	"strings"
	"time"

	"hootrix-main-backend/internal/config"
)

func signupGrantCredits() float64 {
	return envFloat("CREDIT_SIGNUP_GRANT", 100)
}

func referralGrantCredits() float64 {
	return envFloat("CREDIT_REFERRAL_GRANT", 100)
}

// ReferralGrantAmount for sitereferral package.
func ReferralGrantAmount() float64 {
	return referralGrantCredits()
}

func grantValidityDays() int {
	v := envInt("CREDIT_GRANT_VALIDITY_DAYS", 365)
	if v <= 0 {
		return 365
	}
	return v
}

func purchaseValidityDays() int {
	v := envInt("CREDIT_PURCHASE_VALIDITY_DAYS", 365)
	if v <= 0 {
		return 365
	}
	return v
}

func paymentOrderTTL() time.Duration {
	m := envInt("PAYMENT_ORDER_TTL_MINUTES", 30)
	if m <= 0 {
		m = 30
	}
	return time.Duration(m) * time.Minute
}

// PaymentOrderTTL exported for sitepayment.
func PaymentOrderTTL() time.Duration {
	return paymentOrderTTL()
}

// PurchaseValidityDays exported for sitepayment.
func PurchaseValidityDays() int {
	return purchaseValidityDays()
}

func creditsInternalToken() string {
	if v := strings.TrimSpace(os.Getenv("CREDITS_INTERNAL_TOKEN")); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("MAIN_API_INTERNAL_TOKEN")); v != "" {
		return v
	}
	return strings.TrimSpace(config.GetString("app.MainSite.InternalToken"))
}

func envFloat(key string, def float64) float64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return f
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func roundCredits(v float64) float64 {
	return float64(int64(v*10000+0.5)) / 10000
}
