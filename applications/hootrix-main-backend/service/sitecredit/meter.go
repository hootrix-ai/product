package sitecredit

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
)

type MeterRulePublic struct {
	Slug           string  `json:"slug"`
	Category       string  `json:"category"`
	DisplayNameEN  string  `json:"display_name_en"`
	DisplayNameZH  string  `json:"display_name_zh"`
	Unit           string  `json:"unit"`
	UnitSize       float64 `json:"unit_size"`
	CreditsPerUnit float64 `json:"credits_per_unit"`
	RouteKey       string  `json:"route_key,omitempty"`
}

func loadMeterRule(ctx context.Context, db *gorm.DB, slug string) (*model.SiteCreditMeterRule, *httpv1.APIError) {
	rules, apiErr := loadEnabledMeterRules(ctx, db)
	if apiErr != nil {
		return nil, apiErr
	}
	for i := range rules {
		if rules[i].Slug == slug {
			return &rules[i], nil
		}
	}
	return nil, &httpv1.APIError{Code: "unknown_meter_rule", HTTPStatus: 400, MessageEN: "Unknown meter rule.", MessageZH: "未知的计费规则。"}
}

func loadEnabledMeterRules(ctx context.Context, db *gorm.DB) ([]model.SiteCreditMeterRule, *httpv1.APIError) {
	if db == nil {
		return nil, internalErr()
	}
	if cached := loadMeterRulesFromCache(ctx); cached != nil {
		return cached, nil
	}
	now := time.Now().UTC()
	var rules []model.SiteCreditMeterRule
	err := db.Where("enabled = ? AND effective_from <= ? AND (effective_to IS NULL OR effective_to > ?)", true, now, now).
		Order("sort_order ASC, id ASC").
		Find(&rules).Error
	if err != nil {
		return nil, internalErr()
	}
	saveMeterRulesToCache(ctx, rules)
	return rules, nil
}

func loadMeterRulesFromCache(ctx context.Context) []model.SiteCreditMeterRule {
	if resource.Redis == nil {
		return nil
	}
	raw, err := resource.Redis.Get(ctx, meterRulesCacheKey).Bytes()
	if err != nil {
		return nil
	}
	var rules []model.SiteCreditMeterRule
	if json.Unmarshal(raw, &rules) != nil {
		return nil
	}
	return rules
}

func saveMeterRulesToCache(ctx context.Context, rules []model.SiteCreditMeterRule) {
	if resource.Redis == nil {
		return
	}
	raw, _ := json.Marshal(rules)
	_ = resource.Redis.Set(ctx, meterRulesCacheKey, raw, meterRulesCacheTTL).Err()
}

func ListMeterRules(ctx context.Context, db *gorm.DB) ([]MeterRulePublic, *httpv1.APIError) {
	rules, apiErr := loadEnabledMeterRules(ctx, db)
	if apiErr != nil {
		return nil, apiErr
	}
	out := make([]MeterRulePublic, 0, len(rules))
	for _, r := range rules {
		out = append(out, MeterRulePublic{
			Slug:           r.Slug,
			Category:       r.Category,
			DisplayNameEN:  r.DisplayNameEN,
			DisplayNameZH:  r.DisplayNameZH,
			Unit:           r.Unit,
			UnitSize:       r.UnitSize,
			CreditsPerUnit: r.CreditsPerUnit,
			RouteKey:       r.RouteKey,
		})
	}
	return out, nil
}

func FindMeterRuleByRoute(ctx context.Context, db *gorm.DB, routeKey string) (*model.SiteCreditMeterRule, *httpv1.APIError) {
	if routeKey == "" {
		return nil, nil
	}
	rules, apiErr := loadEnabledMeterRules(ctx, db)
	if apiErr != nil {
		return nil, apiErr
	}
	for i := range rules {
		if rules[i].RouteKey == routeKey {
			return &rules[i], nil
		}
	}
	return nil, nil
}
