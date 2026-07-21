package sitepayment

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"

	"gorm.io/gorm"
)

var alipayHTTPClient = &http.Client{Timeout: 15 * time.Second}

func alipayConfigured() bool {
	_, err := loadAlipayPrivateKeyPEM()
	return strings.TrimSpace(os.Getenv("ALIPAY_APP_ID")) != "" && err == nil
}

func loadAlipayPrivateKeyPEM() ([]byte, error) {
	if inline := strings.TrimSpace(os.Getenv("ALIPAY_PRIVATE_KEY")); inline != "" {
		return normalizeAlipayPrivateKeyPEM([]byte(inline)), nil
	}
	path := strings.TrimSpace(os.Getenv("ALIPAY_PRIVATE_KEY_PATH"))
	if path == "" {
		return nil, fmt.Errorf("ALIPAY_PRIVATE_KEY_PATH is empty")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read ALIPAY_PRIVATE_KEY_PATH: %w", err)
	}
	return normalizeAlipayPrivateKeyPEM(raw), nil
}

// normalizeAlipayPrivateKeyPEM accepts full PEM or sandbox one-line base64 body.
func normalizeAlipayPrivateKeyPEM(raw []byte) []byte {
	s := strings.TrimSpace(string(raw))
	if strings.Contains(s, "BEGIN") {
		return []byte(s)
	}
	// Strip accidental quotes / whitespace from copy-paste.
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, s)
	if s == "" {
		return raw
	}
	return []byte("-----BEGIN RSA PRIVATE KEY-----\n" + s + "\n-----END RSA PRIVATE KEY-----\n")
}

func loadAlipayPrivateKey() (*rsa.PrivateKey, error) {
	raw, err := loadAlipayPrivateKeyPEM()
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		if looksLikeAlipayPublicKeyMaterial(raw) {
			return nil, fmt.Errorf("file looks like an Alipay application PUBLIC key; use the matching application PRIVATE key from sandbox console")
		}
		return nil, fmt.Errorf("invalid PEM in Alipay private key")
	}
	if block.Type == "PUBLIC KEY" || block.Type == "RSA PUBLIC KEY" {
		return nil, fmt.Errorf("ALIPAY_PRIVATE_KEY_PATH points to a public key file; use the application private key instead")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		key2, err2 := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err2 != nil {
			if pub, pubErr := x509.ParsePKIXPublicKey(block.Bytes); pubErr == nil {
				_ = pub
				return nil, fmt.Errorf("ALIPAY_PRIVATE_KEY_PATH contains a public key; paste/download the application private key instead")
			}
			return nil, fmt.Errorf("parse Alipay private key: %w", err)
		}
		return key2, nil
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("Alipay private key is not RSA")
	}
	return rsaKey, nil
}

func looksLikeAlipayPublicKeyMaterial(raw []byte) bool {
	s := strings.TrimSpace(string(raw))
	s = strings.TrimPrefix(s, "-----BEGIN PUBLIC KEY-----")
	s = strings.TrimPrefix(s, "-----BEGIN RSA PUBLIC KEY-----")
	s = strings.TrimSuffix(s, "-----END PUBLIC KEY-----")
	s = strings.TrimSuffix(s, "-----END RSA PUBLIC KEY-----")
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, s)
	return strings.HasPrefix(s, "MIIBIjAN") || strings.HasPrefix(s, "MIGfMA")
}

func alipaySign(params map[string]string) (string, error) {
	var keys []string
	for k := range params {
		if k == "sign" || params[k] == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var buf strings.Builder
	for i, k := range keys {
		if i > 0 {
			buf.WriteByte('&')
		}
		buf.WriteString(k)
		buf.WriteByte('=')
		buf.WriteString(params[k])
	}
	key, err := loadAlipayPrivateKey()
	if err != nil {
		return "", err
	}
	h := crypto.SHA256.New()
	h.Write([]byte(buf.String()))
	digest := h.Sum(nil)
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func alipayConfigErr(err error) *httpv1.APIError {
	log.Printf("[alipay] config/sign error: %v", err)
	msg := err.Error()
	if strings.Contains(msg, "public key") || strings.Contains(msg, "PUBLIC key") {
		return &httpv1.APIError{
			Code:       "payment_config_error",
			HTTPStatus: 503,
			MessageEN:  "ALIPAY_PRIVATE_KEY_PATH must be the application private key, not the read-only application public key from the sandbox console.",
			MessageZH:  "ALIPAY_PRIVATE_KEY_PATH 必须是应用私钥。你当前文件内容是应用公钥（沙箱里只能复制的那一串），请在沙箱「接口加签方式 → 公钥模式 → 查看」下载/复制应用私钥。",
		}
	}
	return &httpv1.APIError{
		Code:       "payment_config_error",
		HTTPStatus: 503,
		MessageEN:  "Alipay is misconfigured. Check ALIPAY_APP_ID and ALIPAY_PRIVATE_KEY_PATH (application private key, not Alipay public key).",
		MessageZH:  "支付宝配置有误：请检查 ALIPAY_APP_ID 与 ALIPAY_PRIVATE_KEY_PATH（须为应用私钥，不是支付宝公钥）。",
	}
}

func alipayGateway() string {
	gateway := strings.TrimSpace(os.Getenv("ALIPAY_GATEWAY"))
	if gateway == "" {
		gateway = "https://openapi.alipay.com/gateway.do"
	}
	return gateway
}

func alipayTimestamp() string {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	return time.Now().In(loc).Format("2006-01-02 15:04:05")
}

func alipayGatewayRequest(ctx context.Context, method string, biz map[string]string) (map[string]interface{}, error) {
	bizJSON, err := json.Marshal(biz)
	if err != nil {
		return nil, err
	}
	params := map[string]string{
		"app_id":      strings.TrimSpace(os.Getenv("ALIPAY_APP_ID")),
		"method":      method,
		"format":      "JSON",
		"charset":     "utf-8",
		"sign_type":   "RSA2",
		"timestamp":   alipayTimestamp(),
		"version":     "1.0",
		"biz_content": string(bizJSON),
	}
	if notifyURL := strings.TrimSpace(os.Getenv("ALIPAY_NOTIFY_URL")); notifyURL != "" {
		params["notify_url"] = notifyURL
	}
	sig, err := alipaySign(params)
	if err != nil {
		return nil, err
	}
	params["sign"] = sig
	vals := url.Values{}
	for k, v := range params {
		vals.Set(k, v)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, alipayGateway(), strings.NewReader(vals.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")

	resp, err := alipayHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("alipay gateway HTTP %d: %s", resp.StatusCode, string(body))
	}
	var outer map[string]json.RawMessage
	if err := json.Unmarshal(body, &outer); err != nil {
		return nil, fmt.Errorf("alipay gateway invalid JSON: %w", err)
	}
	for key, raw := range outer {
		if !strings.HasSuffix(key, "_response") {
			continue
		}
		var inner map[string]interface{}
		if err := json.Unmarshal(raw, &inner); err != nil {
			return nil, err
		}
		return inner, nil
	}
	return nil, fmt.Errorf("alipay gateway missing response envelope")
}

func alipayProviderErr(resp map[string]interface{}) *httpv1.APIError {
	code, _ := resp["code"].(string)
	subCode, _ := resp["sub_code"].(string)
	subMsg, _ := resp["sub_msg"].(string)
	msg, _ := resp["msg"].(string)
	log.Printf("[alipay] API error: code=%s sub_code=%s sub_msg=%s msg=%s", code, subCode, subMsg, msg)
	detail := subMsg
	if detail == "" {
		detail = msg
	}
	if detail == "" {
		detail = code
	}
	return &httpv1.APIError{
		Code:       "payment_provider_error",
		HTTPStatus: 502,
		MessageEN:  fmt.Sprintf("Alipay request failed: %s", detail),
		MessageZH:  fmt.Sprintf("支付宝请求失败：%s", detail),
	}
}

func isAlipaySandbox() bool {
	g := strings.ToLower(alipayGateway())
	return strings.Contains(g, "sandbox") || strings.Contains(g, "alipaydev")
}

func alipaySubject(pkg *model.SiteCreditPackage) string {
	return fmt.Sprintf("Hootrix Credits %s", pkg.Slug)
}

func alipayAmountYuan(cents int64) string {
	return fmt.Sprintf("%.2f", float64(cents)/100.0)
}

// initAlipayCheckout picks the flow per environment:
// - sandbox: page pay (buyer login on cashier is most reliable)
// - production: precreate QR on billing page
func initAlipayCheckout(ctx context.Context, order *model.SiteCreditPaymentOrder, pkg *model.SiteCreditPackage) *httpv1.APIError {
	if isAlipaySandbox() {
		return initAlipayPagePay(ctx, order, pkg)
	}
	return initAlipayPrecreate(ctx, order, pkg)
}

// initAlipayPagePay opens the hosted cashier (FAST_INSTANT_TRADE_PAY).
func initAlipayPagePay(ctx context.Context, order *model.SiteCreditPaymentOrder, pkg *model.SiteCreditPackage) *httpv1.APIError {
	if !alipayConfigured() {
		if _, err := loadAlipayPrivateKeyPEM(); err != nil {
			return alipayConfigErr(err)
		}
		return &httpv1.APIError{Code: "payment_unavailable", HTTPStatus: 503, MessageEN: "Alipay is not configured.", MessageZH: "支付宝未配置。"}
	}
	returnURL := strings.TrimSpace(os.Getenv("ALIPAY_RETURN_URL"))
	if returnURL == "" {
		returnURL = billingReturnURL(order.PublicID)
	}
	biz := map[string]string{
		"out_trade_no":    order.OutTradeNo,
		"product_code":    "FAST_INSTANT_TRADE_PAY",
		"total_amount":    alipayAmountYuan(order.AmountCents),
		"subject":         alipaySubject(pkg),
		"timeout_express": "30m",
	}
	params := map[string]string{
		"app_id":      strings.TrimSpace(os.Getenv("ALIPAY_APP_ID")),
		"method":      "alipay.trade.page.pay",
		"format":      "JSON",
		"charset":     "utf-8",
		"sign_type":   "RSA2",
		"timestamp":   alipayTimestamp(),
		"version":     "1.0",
		"return_url":  returnURL,
		"biz_content": mustJSONString(biz),
	}
	if notifyURL := strings.TrimSpace(os.Getenv("ALIPAY_NOTIFY_URL")); notifyURL != "" {
		params["notify_url"] = notifyURL
	}
	sig, err := alipaySign(params)
	if err != nil {
		return alipayConfigErr(err)
	}
	params["sign"] = sig
	vals := url.Values{}
	for k, v := range params {
		vals.Set(k, v)
	}
	order.CheckoutURL = alipayGateway() + "?" + vals.Encode()
	return nil
}

func mustJSONString(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// initAlipayPrecreate uses alipay.trade.precreate (stable QR, default 2h).
func initAlipayPrecreate(ctx context.Context, order *model.SiteCreditPaymentOrder, pkg *model.SiteCreditPackage) *httpv1.APIError {
	if !alipayConfigured() {
		if _, err := loadAlipayPrivateKeyPEM(); err != nil {
			return alipayConfigErr(err)
		}
		return &httpv1.APIError{Code: "payment_unavailable", HTTPStatus: 503, MessageEN: "Alipay is not configured.", MessageZH: "支付宝未配置。"}
	}
	biz := map[string]string{
		"out_trade_no":            order.OutTradeNo,
		"total_amount":            alipayAmountYuan(order.AmountCents),
		"subject":                 alipaySubject(pkg),
		"product_code":            "FACE_TO_FACE_PAYMENT",
		"qr_code_timeout_express": "30m",
	}
	resp, err := alipayGatewayRequest(ctx, "alipay.trade.precreate", biz)
	if err != nil {
		return alipayConfigErr(err)
	}
	if code, _ := resp["code"].(string); code != "10000" {
		return alipayProviderErr(resp)
	}
	qrCode, _ := resp["qr_code"].(string)
	if qrCode == "" {
		log.Printf("[alipay] precreate success but empty qr_code: %+v", resp)
		return &httpv1.APIError{
			Code:       "payment_provider_error",
			HTTPStatus: 502,
			MessageEN:  "Alipay did not return a payment QR code.",
			MessageZH:  "支付宝未返回支付二维码。",
		}
	}
	order.CodeURL = qrCode
	return nil
}

func queryAlipayTrade(ctx context.Context, outTradeNo string) (map[string]interface{}, error) {
	return alipayGatewayRequest(ctx, "alipay.trade.query", map[string]string{
		"out_trade_no": strings.TrimSpace(outTradeNo),
	})
}

// TrySyncAlipayOrder polls Alipay for payment status (used when webhook is unreachable in dev).
func TrySyncAlipayOrder(ctx context.Context, db *gorm.DB, order *model.SiteCreditPaymentOrder) bool {
	if order == nil || order.Provider != model.PaymentProviderAlipay || order.Status != model.PaymentOrderStatusPending {
		return false
	}
	if !alipayConfigured() {
		return false
	}
	resp, err := queryAlipayTrade(ctx, order.OutTradeNo)
	if err != nil {
		log.Printf("[alipay] trade query %s: %v", order.OutTradeNo, err)
		return false
	}
	code, _ := resp["code"].(string)
	if code != "10000" {
		subCode, _ := resp["sub_code"].(string)
		subMsg, _ := resp["sub_msg"].(string)
		log.Printf("[alipay] trade query %s: code=%s sub_code=%s sub_msg=%s", order.OutTradeNo, code, subCode, subMsg)
		return false
	}
	tradeStatus, _ := resp["trade_status"].(string)
	if tradeStatus != "TRADE_SUCCESS" && tradeStatus != "TRADE_FINISHED" {
		return false
	}
	tradeNo, _ := resp["trade_no"].(string)
	raw, _ := json.Marshal(resp)
	if _, apiErr := MarkPaid(ctx, db, order.OutTradeNo, tradeNo, string(raw)); apiErr != nil {
		log.Printf("[alipay] mark paid from query %s: %s", order.OutTradeNo, apiErr.MessageEN)
		return false
	}
	return true
}

func HandleAlipayNotify(ctx context.Context, db *gorm.DB, form url.Values) *httpv1.APIError {
	outTradeNo := form.Get("out_trade_no")
	tradeNo := form.Get("trade_no")
	tradeStatus := form.Get("trade_status")
	if outTradeNo == "" {
		return &httpv1.APIError{Code: "invalid_payload", HTTPStatus: 400, MessageEN: "Missing out_trade_no.", MessageZH: "缺少商户订单号。"}
	}
	if tradeStatus != "" && tradeStatus != "TRADE_SUCCESS" && tradeStatus != "TRADE_FINISHED" {
		return nil
	}
	raw, _ := json.Marshal(form)
	_, apiErr := MarkPaid(ctx, db, outTradeNo, tradeNo, string(raw))
	return apiErr
}
