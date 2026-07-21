package siteoauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// ExchangeGoogleCode 用 authorization code 换取已验证邮箱与 OIDC sub。
func ExchangeGoogleCode(ctx context.Context, code, redirectURI, clientID, clientSecret string) (email, subject, displayName string, err error) {
	ctx, cancel := context.WithTimeout(ctx, OAuthExchangeTimeout)
	defer cancel()
	client := OAuthHTTPClient()
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("grant_type", "authorization_code")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", "", "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := client.Do(req)
	if err != nil {
		return "", "", "", fmt.Errorf("google token request: %w", err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", "", "", fmt.Errorf("google token status %d: %s", res.StatusCode, string(body))
	}
	var tok struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"`
	}
	if err := json.Unmarshal(body, &tok); err != nil {
		return "", "", "", err
	}
	if tok.Error != "" || tok.AccessToken == "" {
		if tok.ErrorDesc != "" {
			return "", "", "", fmt.Errorf("google token error: %s (%s)", tok.Error, tok.ErrorDesc)
		}
		return "", "", "", fmt.Errorf("google token error: %s", tok.Error)
	}
	req2, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://openidconnect.googleapis.com/v1/userinfo", nil)
	if err != nil {
		return "", "", "", err
	}
	req2.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	res2, err := client.Do(req2)
	if err != nil {
		return "", "", "", err
	}
	defer res2.Body.Close()
	raw, _ := io.ReadAll(res2.Body)
	if res2.StatusCode < 200 || res2.StatusCode >= 300 {
		return "", "", "", fmt.Errorf("google userinfo status %d: %s", res2.StatusCode, string(raw))
	}
	var u struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
	}
	if err := json.Unmarshal(raw, &u); err != nil {
		return "", "", "", err
	}
	if strings.TrimSpace(u.Sub) == "" {
		return "", "", "", fmt.Errorf("google missing sub")
	}
	em := strings.TrimSpace(u.Email)
	if em == "" || !u.EmailVerified {
		return "", "", "", fmt.Errorf("google missing or unverified email")
	}
	return em, u.Sub, strings.TrimSpace(u.Name), nil
}
