package siteoauth

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"hootrix-main-backend/internal/resource"
)

const (
	oauthStatePrefix = "hootrix:oauth_state:"
	oauthDonePrefix  = "hootrix:oauth_done:"
)

type oauthStatePayload struct {
	Locale       string `json:"locale"`
	ReturnTo     string `json:"return_to,omitempty"`
	ReferralCode string `json:"referral_code,omitempty"`
}

// SaveOAuthState 保存 OAuth state → locale + optional return_to + referral_code（TTL 15m）。
func SaveOAuthState(ctx context.Context, state, locale, returnTo, referralCode string) error {
	payload := oauthStatePayload{
		Locale:       locale,
		ReturnTo:     strings.TrimSpace(returnTo),
		ReferralCode: strings.TrimSpace(referralCode),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return resource.Redis.Set(ctx, oauthStatePrefix+state, string(raw), 15*time.Minute).Err()
}

// ConsumeOAuthState 读取并删除 state；不存在时返回 redis.Nil。
func ConsumeOAuthState(ctx context.Context, state string) (locale string, returnTo string, referralCode string, err error) {
	key := oauthStatePrefix + state
	s, err := resource.Redis.Get(ctx, key).Result()
	if err != nil {
		return "", "", "", err
	}
	_ = resource.Redis.Del(ctx, key).Err()
	var payload oauthStatePayload
	if jsonErr := json.Unmarshal([]byte(s), &payload); jsonErr == nil && payload.Locale != "" {
		return payload.Locale, payload.ReturnTo, payload.ReferralCode, nil
	}
	// 兼容旧值：仅存 locale 字符串。
	return s, "", "", nil
}

// SaveCompletionCode 保存一次性登录码 → user id（TTL 5m）。
func SaveCompletionCode(ctx context.Context, code string, userID uint64) error {
	return resource.Redis.Set(ctx, oauthDonePrefix+code, strconv.FormatUint(userID, 10), 5*time.Minute).Err()
}

// ConsumeCompletionUserID 读取并删除一次性登录码，返回用户 id。
func ConsumeCompletionUserID(ctx context.Context, code string) (uint64, error) {
	key := oauthDonePrefix + code
	s, err := resource.Redis.GetDel(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(s, 10, 64)
}
