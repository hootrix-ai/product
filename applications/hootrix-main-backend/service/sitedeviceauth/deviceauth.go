package sitedeviceauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/mainsite"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/siteapikey"
	"hootrix-main-backend/service/siteauth"
	"hootrix-main-backend/service/siteoauth"
	"hootrix-main-backend/service/siteworkspace"
)

const (
	sessionPrefix = "hootrix:device_auth:"
	sessionTTL    = 5 * time.Minute
	defaultKeyName = "OpenClaw Hootrix Trace"
)

type SessionStatus string

const (
	StatusPending   SessionStatus = "pending"
	StatusCompleted SessionStatus = "completed"
)

type Session struct {
	PollToken      string        `json:"poll_token"`
	ClientID       string        `json:"client_id"`
	InstallChannel string        `json:"install_channel"`
	Deployment     string        `json:"deployment"`
	Status         SessionStatus `json:"status"`
	UserID         uint64        `json:"user_id,omitempty"`
	Bundle         *Bundle       `json:"bundle,omitempty"`
}

type Bundle struct {
	User          map[string]interface{} `json:"user"`
	WorkspaceName string                 `json:"workspace_name"`
	APIKey        string                 `json:"api_key"`
	APIURL        string                 `json:"api_url"`
}

type CreateResult struct {
	SessionID  string `json:"session_id"`
	PollToken  string `json:"poll_token"`
	ConnectURL string `json:"connect_url"`
	ExpiresIn  int    `json:"expires_in"`
}

type PollResult struct {
	Status SessionStatus `json:"status"`
	Bundle *Bundle       `json:"bundle,omitempty"`
}

func redisKey(sessionID string) string {
	return sessionPrefix + sessionID
}

func mainSiteFrontBase() string {
	return mainsite.PublicFrontBaseURL()
}

// connectPageBase is where the CLI browser flow should land (may differ from marketing PublicFrontBaseURL in local dev).
func connectPageBase() string {
	if v := strings.TrimSpace(config.GetString("app.MainSite.PublicConnectBaseURL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	api := mainsite.PublicAPIBaseURL()
	if strings.Contains(api, "127.0.0.1") || strings.Contains(api, "localhost") {
		return "http://127.0.0.1:9822"
	}
	return mainSiteFrontBase()
}

func traceCollectorPublicURL() string {
	return mainsite.TraceCollectorPublicURL()
}

func loadSession(ctx context.Context, sessionID string) (*Session, error) {
	if resource.Redis == nil {
		return nil, errors.New("redis unavailable")
	}
	raw, err := resource.Redis.Get(ctx, redisKey(sessionID)).Result()
	if err != nil {
		return nil, err
	}
	var s Session
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func saveSession(ctx context.Context, sessionID string, s *Session) error {
	if resource.Redis == nil {
		return errors.New("redis unavailable")
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return resource.Redis.Set(ctx, redisKey(sessionID), raw, sessionTTL).Err()
}

// CreateSession registers a short-lived device authorization session for CLI polling.
func CreateSession(ctx context.Context, clientID, installChannel, deployment string) (*CreateResult, *httpv1.APIError) {
	if resource.Redis == nil {
		return nil, &httpv1.APIError{
			Code:       "service_unavailable",
			HTTPStatus: 503,
			MessageEN:  "Device authorization is temporarily unavailable.",
			MessageZH:  "设备授权暂不可用。",
		}
	}
	cid := strings.TrimSpace(clientID)
	if cid == "" {
		cid = "openclaw-hootrix-trace"
	}
	dep := strings.TrimSpace(strings.ToLower(deployment))
	if dep == "" {
		dep = "cloud"
	}
	pollToken, err := siteoauth.RandomHex(24)
	if err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Session init failed.", MessageZH: "会话初始化失败。"}
	}
	sessionID := uuid.NewString()
	s := &Session{
		PollToken:      pollToken,
		ClientID:       cid,
		InstallChannel: strings.TrimSpace(installChannel),
		Deployment:     dep,
		Status:         StatusPending,
	}
	if err := saveSession(ctx, sessionID, s); err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not save session.", MessageZH: "无法保存会话。"}
	}
	connectURL := connectPageBase() + "/connect?session=" + url.QueryEscape(sessionID)
	return &CreateResult{
		SessionID:  sessionID,
		PollToken:  pollToken,
		ConnectURL: connectURL,
		ExpiresIn:  int(sessionTTL.Seconds()),
	}, nil
}

// PollSession returns pending status or a one-time completed bundle for the CLI.
func PollSession(ctx context.Context, sessionID, pollToken string) (*PollResult, *httpv1.APIError) {
	s, err := loadSession(ctx, sessionID)
	if err == redis.Nil {
		return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "Session not found or expired.", MessageZH: "会话不存在或已过期。"}
	}
	if err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Session lookup failed.", MessageZH: "会话查询失败。"}
	}
	if pollToken == "" || s.PollToken != pollToken {
		return nil, &httpv1.APIError{Code: "forbidden", HTTPStatus: 403, MessageEN: "Invalid poll token.", MessageZH: "轮询令牌无效。"}
	}
	if s.Status == StatusPending {
		return &PollResult{Status: StatusPending}, nil
	}
	if s.Status != StatusCompleted || s.Bundle == nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Session state invalid.", MessageZH: "会话状态异常。"}
	}
	bundle := *s.Bundle
	_ = resource.Redis.Del(ctx, redisKey(sessionID)).Err()
	return &PollResult{Status: StatusCompleted, Bundle: &bundle}, nil
}

func roleAllowsAPIKeyManage(role string) bool {
	return role == "owner" || role == "admin"
}

func defaultAPIKeyName() string {
	host, err := os.Hostname()
	if err != nil || strings.TrimSpace(host) == "" {
		return defaultKeyName
	}
	return fmt.Sprintf("%s (%s)", defaultKeyName, strings.TrimSpace(host))
}

func workspaceNameForBundle(ws *model.SiteWorkspace) string {
	slug := strings.TrimSpace(ws.Slug)
	if slug != "" {
		return slug
	}
	return strings.TrimSpace(ws.Name)
}

// CompleteSession binds the logged-in user, creates an API key, and stores the bundle for CLI polling.
func CompleteSession(ctx context.Context, db *gorm.DB, sessionID string, userID uint64) (map[string]interface{}, *httpv1.APIError) {
	s, err := loadSession(ctx, sessionID)
	if err == redis.Nil {
		return nil, &httpv1.APIError{Code: "not_found", HTTPStatus: 404, MessageEN: "Session not found or expired.", MessageZH: "会话不存在或已过期。"}
	}
	if err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Session lookup failed.", MessageZH: "会话查询失败。"}
	}
	if s.Status != StatusPending {
		return nil, &httpv1.APIError{Code: "conflict", HTTPStatus: 409, MessageEN: "Session already completed.", MessageZH: "会话已完成。"}
	}

	ws, apiErr := siteworkspace.ResolvePrimaryWorkspace(db, userID)
	if apiErr != nil {
		return nil, apiErr
	}
	var m model.SiteWorkspaceMember
	if err := db.Where("workspace_id = ? AND user_id = ?", ws.ID, userID).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &httpv1.APIError{Code: "forbidden", HTTPStatus: 403, MessageEN: "Insufficient workspace role.", MessageZH: "工作区权限不足。"}
		}
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Query failed.", MessageZH: "查询失败。"}
	}
	if !roleAllowsAPIKeyManage(m.Role) {
		return nil, &httpv1.APIError{Code: "forbidden", HTTPStatus: 403, MessageEN: "Insufficient workspace role.", MessageZH: "工作区权限不足。"}
	}

	keyBody, apiErr := siteapikey.Create(db, ws.ID, userID, defaultAPIKeyName())
	if apiErr != nil {
		return nil, apiErr
	}
	secret, _ := keyBody["secret"].(string)
	if secret == "" {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "API key creation failed.", MessageZH: "API 密钥创建失败。"}
	}

	u, apiErr := siteauth.GetByID(db, userID)
	if apiErr != nil {
		return nil, apiErr
	}

	s.Status = StatusCompleted
	s.UserID = userID
	s.Bundle = &Bundle{
		User:          siteauth.UserToPublic(u),
		WorkspaceName: workspaceNameForBundle(ws),
		APIKey:        secret,
		APIURL:        traceCollectorPublicURL(),
	}
	if err := saveSession(ctx, sessionID, s); err != nil {
		return nil, &httpv1.APIError{Code: "internal", HTTPStatus: 500, MessageEN: "Could not save session.", MessageZH: "无法保存会话。"}
	}

	return map[string]interface{}{
		"status":          StatusCompleted,
		"user":            siteauth.UserToPublic(u),
		"workspace_name":  workspaceNameForBundle(ws),
		"workspace_display_name": ws.Name,
	}, nil
}
