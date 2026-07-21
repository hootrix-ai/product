package sitecredit

import (
	"context"

	"gorm.io/gorm"

	"hootrix-main-backend/internal/httpv1"
	"hootrix-main-backend/service/sage/cfg"
)

type PreflightInput struct {
	MeterSlug       string
	Quantity        float64
	Amount          float64
	Model           string
	ProfileID       string
	InputTokensEst  int
	OutputTokensEst int
}

type PreflightResult struct {
	Tier              CreditTier `json:"tier"`
	Allowed           bool       `json:"allowed"`
	Deficit           bool       `json:"deficit"`
	AvailableCredits  float64    `json:"available_credits"`
	RequiredCredits   float64    `json:"required_credits"`
	SoftThreshold     float64    `json:"soft_threshold"`
	MeterSlug         string     `json:"meter_slug,omitempty"`
	PreflightRequired bool       `json:"preflight_required"`
}

func Preflight(ctx context.Context, db *gorm.DB, userPublicID string, in PreflightInput) (*PreflightResult, *httpv1.APIError) {
	bal, apiErr := GetBalanceByPublicID(ctx, db, userPublicID)
	if apiErr != nil {
		return nil, apiErr
	}
	tier := ClassifyTier(bal.Available)
	required := in.Amount
	if required <= 0 && (in.InputTokensEst > 0 || in.OutputTokensEst > 0) {
		pricing := cfg.LoadCreditPricing()
		rates := pricing.ResolveModelRates(in.ProfileID, in.Model)
		required = pricing.CalculateTokenCredits(rates, in.InputTokensEst, in.OutputTokensEst)
	}
	if required <= 0 && in.MeterSlug != "" && in.Quantity > 0 {
		var calcErr *httpv1.APIError
		required, calcErr = CalculateCharge(ctx, db, in.MeterSlug, in.Quantity)
		if calcErr != nil {
			return nil, calcErr
		}
	}
	allowed := true
	if tier == TierRed && meterBlockedOnDeficit(in.MeterSlug) {
		allowed = false
	}
	if tier == TierYellow && meterRequiresPreflight(in.MeterSlug) && required > 0 && bal.Available < required {
		allowed = false
	}
	return &PreflightResult{
		Tier:              tier,
		Allowed:           allowed,
		Deficit:           bal.Deficit,
		AvailableCredits:  bal.Available,
		RequiredCredits:   required,
		SoftThreshold:     softThreshold(),
		MeterSlug:         in.MeterSlug,
		PreflightRequired: meterRequiresPreflight(in.MeterSlug),
	}, nil
}

// RequireSageLLM blocks Sage LLM when preflight fails (red deficit or yellow insufficient balance).
func RequireSageLLM(ctx context.Context, db *gorm.DB, userPublicID, model, profileID string) *httpv1.APIError {
	res, apiErr := Preflight(ctx, db, userPublicID, PreflightInput{
		MeterSlug:       "ai_agent.tokens",
		Model:           model,
		ProfileID:       profileID,
		InputTokensEst:  1000,
		OutputTokensEst: 500,
	})
	if apiErr != nil {
		return apiErr
	}
	if !res.Allowed {
		return deficitAPIError(res)
	}
	return nil
}

func deficitAPIError(res *PreflightResult) *httpv1.APIError {
	return &httpv1.APIError{
		Code:       "credit_deficit",
		HTTPStatus: 402,
		MessageEN:  "Credit balance depleted. Please top up.",
		MessageZH:  "积分余额不足，请充值。",
		Details: map[string]interface{}{
			"deficit":            res.Deficit,
			"tier":               res.Tier,
			"available_credits":  res.AvailableCredits,
			"required_credits": res.RequiredCredits,
			"meter_slug":         res.MeterSlug,
		},
	}
}
