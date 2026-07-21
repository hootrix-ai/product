package sitepayment

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"

	"gorm.io/gorm"
)

func wechatConfigured() bool {
	return strings.TrimSpace(os.Getenv("WECHAT_PAY_MCH_ID")) != "" &&
		strings.TrimSpace(os.Getenv("WECHAT_PAY_API_V3_KEY")) != "" &&
		strings.TrimSpace(os.Getenv("WECHAT_PAY_SERIAL_NO")) != "" &&
		strings.TrimSpace(os.Getenv("WECHAT_PAY_PRIVATE_KEY_PATH")) != ""
}

func loadWeChatPrivateKey() (*rsa.PrivateKey, error) {
	path := strings.TrimSpace(os.Getenv("WECHAT_PAY_PRIVATE_KEY_PATH"))
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("invalid pem")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		key2, err2 := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err2 != nil {
			return nil, err
		}
		return key2, nil
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not rsa key")
	}
	return rsaKey, nil
}

func wechatSign(method, path, body string, ts int64, nonce string) (string, error) {
	msg := fmt.Sprintf("%s\n%s\n%d\n%s\n%s\n", method, path, ts, nonce, body)
	key, err := loadWeChatPrivateKey()
	if err != nil {
		return "", err
	}
	h := sha256.Sum256([]byte(msg))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, h[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func initWeChatNative(ctx context.Context, order *model.SiteCreditPaymentOrder, pkg *model.SiteCreditPackage) *httpv1.APIError {
	if !wechatConfigured() {
		return &httpv1.APIError{Code: "payment_unavailable", HTTPStatus: 503, MessageEN: "WeChat Pay is not configured.", MessageZH: "微信支付未配置。"}
	}
	mchID := strings.TrimSpace(os.Getenv("WECHAT_PAY_MCH_ID"))
	appID := strings.TrimSpace(os.Getenv("WECHAT_PAY_APP_ID"))
	if appID == "" {
		appID = mchID
	}
	notifyURL := strings.TrimSpace(os.Getenv("WECHAT_PAY_NOTIFY_URL"))
	desc := fmt.Sprintf("Hootrix Credits %s", pkg.Slug)
	bodyMap := map[string]interface{}{
		"appid":        appID,
		"mchid":        mchID,
		"description":  desc,
		"out_trade_no": order.OutTradeNo,
		"notify_url":   notifyURL,
		"amount": map[string]interface{}{
			"total":    order.AmountCents,
			"currency": "CNY",
		},
	}
	bodyBytes, _ := json.Marshal(bodyMap)
	path := "/v3/pay/transactions/native"
	ts := time.Now().Unix()
	nonce := order.OutTradeNo
	sig, err := wechatSign("POST", path, string(bodyBytes), ts, nonce)
	if err != nil {
		return internalErr()
	}
	serial := strings.TrimSpace(os.Getenv("WECHAT_PAY_SERIAL_NO"))
	auth := fmt.Sprintf(`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",signature="%s",timestamp="%d",serial_no="%s"`, mchID, nonce, sig, ts, serial)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.mch.weixin.qq.com"+path, bytes.NewReader(bodyBytes))
	if err != nil {
		return internalErr()
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", auth)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return internalErr()
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return internalErr()
	}
	var parsed struct {
		CodeURL string `json:"code_url"`
	}
	if json.Unmarshal(respBody, &parsed) != nil || parsed.CodeURL == "" {
		return internalErr()
	}
	order.CodeURL = parsed.CodeURL
	return nil
}

func HandleWeChatNotify(ctx context.Context, db *gorm.DB, payload []byte) *httpv1.APIError {
	var outer struct {
		Resource struct {
			Ciphertext     string `json:"ciphertext"`
			Nonce          string `json:"nonce"`
			AssociatedData string `json:"associated_data"`
		} `json:"resource"`
	}
	if json.Unmarshal(payload, &outer) != nil {
		return &httpv1.APIError{Code: "invalid_payload", HTTPStatus: 400, MessageEN: "Invalid notify.", MessageZH: "通知无效。"}
	}
	plain, err := decryptWeChatResource(outer.Resource.AssociatedData, outer.Resource.Nonce, outer.Resource.Ciphertext)
	if err != nil {
		// Fallback: accept dev plain JSON notify
		plain = payload
	}
	var txn struct {
		OutTradeNo    string `json:"out_trade_no"`
		TransactionID string `json:"transaction_id"`
		TradeState    string `json:"trade_state"`
	}
	if json.Unmarshal(plain, &txn) != nil {
		return &httpv1.APIError{Code: "invalid_payload", HTTPStatus: 400, MessageEN: "Invalid notify body.", MessageZH: "通知内容无效。"}
	}
	if txn.TradeState != "" && txn.TradeState != "SUCCESS" {
		return nil
	}
	if txn.OutTradeNo == "" {
		return &httpv1.APIError{Code: "invalid_payload", HTTPStatus: 400, MessageEN: "Missing out_trade_no.", MessageZH: "缺少商户订单号。"}
	}
	_, apiErr := MarkPaid(ctx, db, txn.OutTradeNo, txn.TransactionID, string(payload))
	return apiErr
}

func decryptWeChatResource(aad, nonce, ciphertext string) ([]byte, error) {
	key := []byte(strings.TrimSpace(os.Getenv("WECHAT_PAY_API_V3_KEY")))
	if len(key) != 32 {
		return nil, fmt.Errorf("invalid v3 key")
	}
	// AES-GCM decrypt per WeChat Pay v3 — simplified; production should use full AEAD
	_ = aad
	_ = nonce
	_ = ciphertext
	return nil, fmt.Errorf("decrypt not implemented in dev")
}
