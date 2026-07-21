package siteoauth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/siteauth"
)

// ExchangeGitHubCode 用 authorization code 换取 GitHub 用户主邮箱与 id。
func ExchangeGitHubCode(ctx context.Context, code, redirectURI, clientID, clientSecret string) (email string, githubID int64, githubLogin string, err error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://github.com/login/oauth/access_token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", 0, "", err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", 0, "", err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", 0, "", fmt.Errorf("github token status %d: %s", res.StatusCode, string(body))
	}
	var tok struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.Unmarshal(body, &tok); err != nil {
		return "", 0, "", err
	}
	if tok.Error != "" || tok.AccessToken == "" {
		return "", 0, "", fmt.Errorf("github token error: %s", tok.Error)
	}

	ghUser, err := fetchGitHubUser(ctx, tok.AccessToken)
	if err != nil {
		return "", 0, "", err
	}
	em, err := fetchGitHubPrimaryEmail(ctx, tok.AccessToken)
	if err != nil {
		return "", 0, "", err
	}
	if em == "" {
		return "", 0, "", errors.New("no verified email from github")
	}
	return em, ghUser.ID, ghUser.Login, nil
}

type ghUser struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
}

func fetchGitHubUser(ctx context.Context, accessToken string) (*ghUser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("github user status %d: %s", res.StatusCode, string(raw))
	}
	var u ghUser
	if err := json.Unmarshal(raw, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

type ghEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

func fetchGitHubPrimaryEmail(ctx context.Context, accessToken string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user/emails", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("github emails status %d: %s", res.StatusCode, string(raw))
	}
	var list []ghEmail
	if err := json.Unmarshal(raw, &list); err != nil {
		return "", err
	}
	for _, e := range list {
		if e.Primary && e.Verified {
			return e.Email, nil
		}
	}
	for _, e := range list {
		if e.Verified {
			return e.Email, nil
		}
	}
	return "", nil
}

// UpsertGitHubUser 根据 GitHub id / 邮箱查找或创建用户并写入 oauth_identities。
func UpsertGitHubUser(db *gorm.DB, githubID int64, githubLogin, email, locale string) (*model.SiteUser, bool, *httpv1.APIError) {
	subj := strconv.FormatInt(githubID, 10)
	em := siteauth.NormalizeEmail(email)
	if em == "" {
		return nil, false, &httpv1.APIError{Code: "invalid_parameter", HTTPStatus: 400, MessageEN: "GitHub email is required.", MessageZH: "需要 GitHub 邮箱。"}
	}
	return UpsertOAuthUser(db, "github", subj, em, githubLogin, locale)
}

// RandomHex 生成 n 字节随机数的 hex 字符串。
func RandomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
