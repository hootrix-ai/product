package sitepayment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"

	"gorm.io/gorm"
)

func stripeSecretKey() string {
	return strings.TrimSpace(os.Getenv("STRIPE_SECRET_KEY"))
}

func initStripeCheckout(ctx context.Context, _ *gorm.DB, u *model.SiteUser, pkg *model.SiteCreditPackage, order *model.SiteCreditPaymentOrder) *httpv1.APIError {
	key := stripeSecretKey()
	if key == "" {
		return &httpv1.APIError{Code: "payment_unavailable", HTTPStatus: 503, MessageEN: "Stripe is not configured.", MessageZH: "Stripe 未配置。"}
	}
	successURL := billingReturnURL(order.PublicID) + "&status=success"
	cancelURL := billingReturnURL(order.PublicID) + "&status=cancel"

	form := url.Values{}
	form.Set("mode", "payment")
	form.Set("success_url", successURL)
	form.Set("cancel_url", cancelURL)
	form.Set("client_reference_id", order.OutTradeNo)
	form.Set("metadata[out_trade_no]", order.OutTradeNo)
	form.Set("metadata[user_public_id]", u.PublicID)
	form.Set("metadata[package_slug]", pkg.Slug)
	if pkg.StripePriceID != "" {
		form.Set("line_items[0][price]", pkg.StripePriceID)
		form.Set("line_items[0][quantity]", "1")
	} else {
		form.Set("line_items[0][price_data[currency]", "usd")
		form.Set("line_items[0][price_data[unit_amount]", fmt.Sprintf("%d", pkg.PriceUSDCents))
		form.Set("line_items[0][price_data[product_data[name]]", fmt.Sprintf("Hootrix Credits — %s", pkg.Slug))
		form.Set("line_items[0][quantity]", "1")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.stripe.com/v1/checkout/sessions", strings.NewReader(form.Encode()))
	if err != nil {
		return internalErr()
	}
	req.SetBasicAuth(key, "")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return internalErr()
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return internalErr()
	}
	var parsed struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if json.Unmarshal(body, &parsed) != nil || parsed.URL == "" {
		return internalErr()
	}
	order.CheckoutURL = parsed.URL
	order.ProviderTransactionID = parsed.ID
	return nil
}

func stripeWebhookSecret() string {
	return strings.TrimSpace(os.Getenv("STRIPE_WEBHOOK_SECRET"))
}

func stripeConfigured() bool {
	return stripeSecretKey() != ""
}

type stripeCheckoutSession struct {
	ID                string            `json:"id"`
	ClientReferenceID string            `json:"client_reference_id"`
	PaymentStatus     string            `json:"payment_status"`
	Metadata          map[string]string `json:"metadata"`
}

func retrieveStripeCheckoutSession(ctx context.Context, sessionID string) (*stripeCheckoutSession, []byte, error) {
	key := stripeSecretKey()
	if key == "" {
		return nil, nil, fmt.Errorf("stripe not configured")
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return nil, nil, fmt.Errorf("missing session id")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.stripe.com/v1/checkout/sessions/"+url.PathEscape(sessionID), nil)
	if err != nil {
		return nil, nil, err
	}
	req.SetBasicAuth(key, "")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, body, fmt.Errorf("stripe session retrieve http %d", resp.StatusCode)
	}
	var parsed stripeCheckoutSession
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, body, err
	}
	return &parsed, body, nil
}

// TrySyncStripeOrder polls Stripe Checkout Session status (used when webhook is unreachable in dev).
func TrySyncStripeOrder(ctx context.Context, db *gorm.DB, order *model.SiteCreditPaymentOrder) bool {
	if order == nil || order.Provider != model.PaymentProviderStripe || order.Status != model.PaymentOrderStatusPending {
		return false
	}
	if !stripeConfigured() {
		return false
	}
	sessionID := strings.TrimSpace(order.ProviderTransactionID)
	if sessionID == "" {
		return false
	}
	sess, raw, err := retrieveStripeCheckoutSession(ctx, sessionID)
	if err != nil {
		log.Printf("[stripe] session retrieve %s: %v", order.OutTradeNo, err)
		return false
	}
	if sess.PaymentStatus != "paid" && sess.PaymentStatus != "no_payment_required" {
		return false
	}
	if _, apiErr := MarkPaid(ctx, db, order.OutTradeNo, sess.ID, string(raw)); apiErr != nil {
		log.Printf("[stripe] mark paid from session %s: %s", order.OutTradeNo, apiErr.MessageEN)
		return false
	}
	return true
}

// VerifyStripeWebhookSignature validates Stripe-Signature when STRIPE_WEBHOOK_SECRET is set.
func VerifyStripeWebhookSignature(payload []byte, sigHeader string) *httpv1.APIError {
	secret := stripeWebhookSecret()
	if secret == "" {
		return nil
	}
	sigHeader = strings.TrimSpace(sigHeader)
	if sigHeader == "" {
		return &httpv1.APIError{Code: "invalid_signature", HTTPStatus: 400, MessageEN: "Missing Stripe signature.", MessageZH: "缺少 Stripe 签名。"}
	}
	var ts int64
	var v1 string
	for _, part := range strings.Split(sigHeader, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "t":
			ts, _ = strconv.ParseInt(kv[1], 10, 64)
		case "v1":
			v1 = kv[1]
		}
	}
	if ts == 0 || v1 == "" {
		return &httpv1.APIError{Code: "invalid_signature", HTTPStatus: 400, MessageEN: "Invalid Stripe signature.", MessageZH: "Stripe 签名无效。"}
	}
	if time.Since(time.Unix(ts, 0)) > 5*time.Minute || time.Until(time.Unix(ts, 0)) > 5*time.Minute {
		return &httpv1.APIError{Code: "invalid_signature", HTTPStatus: 400, MessageEN: "Stripe signature expired.", MessageZH: "Stripe 签名已过期。"}
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(fmt.Sprintf("%d.", ts)))
	_, _ = mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(v1)) {
		return &httpv1.APIError{Code: "invalid_signature", HTTPStatus: 400, MessageEN: "Invalid Stripe signature.", MessageZH: "Stripe 签名无效。"}
	}
	return nil
}

func HandleStripeWebhook(ctx context.Context, db *gorm.DB, payload []byte) *httpv1.APIError {
	var evt struct {
		Type string `json:"type"`
		Data struct {
			Object struct {
				ID                string            `json:"id"`
				ClientReferenceID string            `json:"client_reference_id"`
				PaymentStatus     string            `json:"payment_status"`
				Metadata          map[string]string `json:"metadata"`
			} `json:"object"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &evt); err != nil {
		return &httpv1.APIError{Code: "invalid_payload", HTTPStatus: 400, MessageEN: "Invalid webhook.", MessageZH: "Webhook 无效。"}
	}
	if evt.Type != "checkout.session.completed" {
		return nil
	}
	obj := evt.Data.Object
	if obj.PaymentStatus != "" && obj.PaymentStatus != "paid" {
		return nil
	}
	outTradeNo := obj.Metadata["out_trade_no"]
	if outTradeNo == "" {
		outTradeNo = obj.ClientReferenceID
	}
	if outTradeNo == "" {
		return &httpv1.APIError{Code: "invalid_payload", HTTPStatus: 400, MessageEN: "Missing order reference.", MessageZH: "缺少订单引用。"}
	}
	if _, apiErr := MarkPaid(ctx, db, outTradeNo, obj.ID, string(payload)); apiErr != nil {
		log.Printf("[stripe] webhook mark paid out_trade_no=%s: %s", outTradeNo, apiErr.MessageEN)
		return apiErr
	}
	return nil
}
