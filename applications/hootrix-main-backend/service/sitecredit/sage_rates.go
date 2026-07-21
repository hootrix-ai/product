package sitecredit

import (
	"sort"

	"hootrix-main-backend/service/sage/cfg"
)

// SageTokenRatePublic is one model row for Billing UI.
type SageTokenRatePublic struct {
	Model              string  `json:"model"`
	CreditsPer1kInput  float64 `json:"credits_per_1k_input"`
	CreditsPer1kOutput float64 `json:"credits_per_1k_output"`
}

// ListSageTokenRates returns reference token prices converted to credits.
func ListSageTokenRates() []SageTokenRatePublic {
	pricing := cfg.LoadCreditPricing()
	names := make([]string, 0, len(pricing.Models))
	for name := range pricing.Models {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]SageTokenRatePublic, 0, len(names))
	for _, name := range names {
		rates := pricing.ResolveModelRates("", name)
		out = append(out, SageTokenRatePublic{
			Model:              name,
			CreditsPer1kInput:  roundCredits(pricing.CalculateTokenCredits(rates, 1000, 0)),
			CreditsPer1kOutput: roundCredits(pricing.CalculateTokenCredits(rates, 0, 1000)),
		})
	}
	return out
}
