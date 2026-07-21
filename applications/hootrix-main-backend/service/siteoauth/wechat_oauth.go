package siteoauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ExchangeWechatCode 网站应用 snsapi_login：返回 subject（unionid 优先）、昵称；邮箱通常为空。
func ExchangeWechatCode(ctx context.Context, code, appID, appSecret string) (subject, nickname string, err error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	tokenURL := "https://api.weixin.qq.com/sns/oauth2/access_token?" + url.Values{
		"appid":      {appID},
		"secret":     {appSecret},
		"code":       {code},
		"grant_type": {"authorization_code"},
	}.Encode()
	reqTok, err := http.NewRequestWithContext(ctx, http.MethodGet, tokenURL, nil)
	if err != nil {
		return "", "", err
	}
	res, err := http.DefaultClient.Do(reqTok)
	if err != nil {
		return "", "", err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", "", fmt.Errorf("wechat token status %d: %s", res.StatusCode, string(raw))
	}
	var tok struct {
		AccessToken  string `json:"access_token"`
		ExpiresIn    int    `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
		OpenID       string `json:"openid"`
		Scope        string `json:"scope"`
		UnionID      string `json:"unionid"`
		ErrCode      int    `json:"errcode"`
		ErrMsg       string `json:"errmsg"`
	}
	if err := json.Unmarshal(raw, &tok); err != nil {
		return "", "", err
	}
	if tok.ErrCode != 0 {
		return "", "", fmt.Errorf("wechat token err %d: %s", tok.ErrCode, tok.ErrMsg)
	}
	if tok.AccessToken == "" || tok.OpenID == "" {
		return "", "", fmt.Errorf("wechat token missing fields")
	}
	subj := strings.TrimSpace(tok.UnionID)
	if subj == "" {
		subj = tok.OpenID
	}
	req2, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://api.weixin.qq.com/sns/userinfo?"+url.Values{
			"access_token": {tok.AccessToken},
			"openid":       {tok.OpenID},
			"lang":         {"zh_CN"},
		}.Encode(), nil)
	if err != nil {
		return subj, "", nil
	}
	res2, err := http.DefaultClient.Do(req2)
	if err != nil {
		return subj, "", nil
	}
	defer res2.Body.Close()
	raw2, _ := io.ReadAll(res2.Body)
	var info struct {
		Nickname string `json:"nickname"`
		ErrCode  int    `json:"errcode"`
		ErrMsg   string `json:"errmsg"`
	}
	if json.Unmarshal(raw2, &info) == nil && info.Nickname != "" {
		return subj, strings.TrimSpace(info.Nickname), nil
	}
	return subj, "", nil
}
