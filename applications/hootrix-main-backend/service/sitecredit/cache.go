package sitecredit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"hootrix-main-backend/internal/resource"
)

const balanceCacheTTL = 60 * time.Second

type balanceCache struct {
	Available float64 `json:"available"`
	Deficit   bool    `json:"deficit"`
}

func balanceCacheKey(userPublicID string) string {
	return fmt.Sprintf("hootrix:credits:balance:v1:%s", userPublicID)
}

func invalidateBalanceCache(ctx context.Context, userPublicID string) {
	if resource.Redis == nil || userPublicID == "" {
		return
	}
	_ = resource.Redis.Del(ctx, balanceCacheKey(userPublicID)).Err()
}

func InvalidateBalanceCache(ctx context.Context, userPublicID string) {
	invalidateBalanceCache(ctx, userPublicID)
}

func setBalanceCache(ctx context.Context, userPublicID string, available float64, deficit bool) {
	if resource.Redis == nil || userPublicID == "" {
		return
	}
	raw, _ := json.Marshal(balanceCache{Available: available, Deficit: deficit})
	_ = resource.Redis.Set(ctx, balanceCacheKey(userPublicID), raw, balanceCacheTTL).Err()
}

func getBalanceCache(ctx context.Context, userPublicID string) (available float64, deficit bool, ok bool) {
	if resource.Redis == nil || userPublicID == "" {
		return 0, false, false
	}
	raw, err := resource.Redis.Get(ctx, balanceCacheKey(userPublicID)).Bytes()
	if err != nil {
		return 0, false, false
	}
	var bc balanceCache
	if json.Unmarshal(raw, &bc) != nil {
		return 0, false, false
	}
	return bc.Available, bc.Deficit, true
}

const meterRulesCacheKey = "hootrix:credits:meter_rules:v1"
const meterRulesCacheTTL = 300 * time.Second

func invalidateMeterRulesCache(ctx context.Context) {
	if resource.Redis == nil {
		return
	}
	_ = resource.Redis.Del(ctx, meterRulesCacheKey).Err()
}

func InvalidateMeterRulesCache(ctx context.Context) {
	invalidateMeterRulesCache(ctx)
}
