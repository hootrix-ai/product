package siteoauth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type douyinTokenResp struct {
	Data struct {
		AccessToken string `json:"access_token"`
		OpenID      string `json:"open_id"`
		ExpiresIn   int    `json:"expires_in"`
		ErrorCode   int    `json:"error_code"`
		Description string `json:"description"`
	} `json:"data"`
	Message string `json:"message"`
}

type douyinUserResp struct {
	Data struct {
		OpenID      string `json:"open_id"`
		UnionID     string `json:"union_id"`
		Nickname    string `json:"nickname"`
		ErrorCode   int    `json:"error_code"`
		Description string `json:"description"`
	} `json:"data"`
	Message string `json:"message"`
}

// ExchangeDouyinCode 抖音 OAuth2：返回 subject（union_id 优先）、昵称。
func ExchangeDouyinCode(ctx context.Context, code, redirectURI, clientKey, clientSecret string) (subject, nickname string, err error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	body := map[string]string{
		"client_key":    clientKey,
		"client_secret": clientSecret,
		"code":          code,
		"grant_type":    "authorization_code",
	}
	if redirectURI != "" {
		body["redirect_uri"] = redirectURI
	}
	jb, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://open.douyin.com/oauth/access_token/", bytes.NewReader(jb))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", "", fmt.Errorf("douyin token status %d: %s", res.StatusCode, string(raw))
	}
	var tr douyinTokenResp
	if err := json.Unmarshal(raw, &tr); err != nil {
		return "", "", err
	}
	if tr.Data.ErrorCode != 0 {
		return "", "", fmt.Errorf("douyin token err %d: %s", tr.Data.ErrorCode, tr.Data.Description)
	}
	if tr.Data.AccessToken == "" || tr.Data.OpenID == "" {
		return "", "", fmt.Errorf("douyin token missing fields")
	}
	subj := strings.TrimSpace(tr.Data.OpenID)
	q := url.Values{}
	q.Set("access_token", tr.Data.AccessToken)
	q.Set("open_id", tr.Data.OpenID)
	req2, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://open.douyin.com/oauth/userinfo/?"+q.Encode(), nil)
	if err != nil {
		return subj, "", nil
	}
	res2, err := http.DefaultClient.Do(req2)
	if err != nil {
		return subj, "", nil
	}
	defer res2.Body.Close()
	raw2, _ := io.ReadAll(res2.Body)
	var ur douyinUserResp
	if json.Unmarshal(raw2, &ur) != nil {
		return subj, "", nil
	}
	if ur.Data.ErrorCode != 0 {
		return subj, "", nil
	}
	if strings.TrimSpace(ur.Data.UnionID) != "" {
		subj = ur.Data.UnionID
	}
	return subj, strings.TrimSpace(ur.Data.Nickname), nil
}
