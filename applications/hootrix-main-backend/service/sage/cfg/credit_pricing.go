package cfg

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
)

// TokenRates holds provider list prices (USD / 1M tokens) or legacy per-1k credit rates.
type TokenRates struct {
	CreditsPer1kInput      float64 `json:"credits_per_1k_input_tokens,omitempty"`
	CreditsPer1kOutput     float64 `json:"credits_per_1k_output_tokens,omitempty"`
	ProviderUSDPer1MInput  float64 `json:"provider_usd_per_1m_input,omitempty"`
	ProviderUSDPer1MOutput float64 `json:"provider_usd_per_1m_output,omitempty"`
}

type modelPrefixRate struct {
	Prefix string `json:"prefix"`
	TokenRates
}

// PricingPolicy configures credit anchor and platform markup.
type PricingPolicy struct {
	MarkupMultiplier   float64 `json:"markup_multiplier"`
	CreditCNYAnchor    float64 `json:"credit_cny_anchor"`
	USDCNYRate         float64 `json:"usd_cny_rate"`
	CreditUSDAnchor    float64 `json:"credit_usd_anchor,omitempty"`
	CreditUSDAnchorNote string `json:"credit_usd_anchor_note,omitempty"`
}

// CreditPricingFile is the Sage per-model token pricing configuration.
type CreditPricingFile struct {
	Version          int                        `json:"version"`
	PricingPolicy    PricingPolicy              `json:"pricing_policy"`
	Default          TokenRates                 `json:"default"`
	Models           map[string]TokenRates      `json:"models"`
	ModelPrefixes    []modelPrefixRate          `json:"model_prefixes"`
	ProfileOverrides map[string]TokenRates      `json:"profile_overrides"`
}

var (
	pricingOnce   sync.Once
	pricingLoaded CreditPricingFile
	pricingPath   string
)

func creditPricingPath() string {
	if v := strings.TrimSpace(os.Getenv("SAGE_CREDIT_PRICING_FILE")); v != "" {
		return v
	}
	return "conf/sage_credit_pricing.json"
}

// LoadCreditPricing loads token pricing from SAGE_CREDIT_PRICING_FILE or conf/sage_credit_pricing.json.
func LoadCreditPricing() CreditPricingFile {
	pricingOnce.Do(func() {
		pricingPath = creditPricingPath()
		data, err := os.ReadFile(pricingPath)
		if err != nil {
			pricingLoaded = defaultCreditPricing()
			return
		}
		var f CreditPricingFile
		if json.Unmarshal(data, &f) != nil {
			pricingLoaded = defaultCreditPricing()
			return
		}
		f.PricingPolicy = normalizePricingPolicy(f.PricingPolicy)
		if !f.Default.hasRates() {
			f.Default = defaultCreditPricing().Default
		}
		pricingLoaded = f
	})
	return pricingLoaded
}

func normalizePricingPolicy(p PricingPolicy) PricingPolicy {
	if p.MarkupMultiplier <= 0 {
		p.MarkupMultiplier = 4
	}
	if p.CreditCNYAnchor <= 0 {
		// Starter package: 1000 credits = ¥68
		p.CreditCNYAnchor = 0.068
	}
	if p.USDCNYRate <= 0 {
		p.USDCNYRate = 7.25
	}
	return p
}

func defaultCreditPricing() CreditPricingFile {
	return CreditPricingFile{
		Version: 1,
		PricingPolicy: normalizePricingPolicy(PricingPolicy{
			MarkupMultiplier: 4,
			CreditCNYAnchor:  0.068,
			USDCNYRate:       7.25,
		}),
		Default: TokenRates{
			ProviderUSDPer1MInput:  0.15,
			ProviderUSDPer1MOutput: 0.60,
		},
		Models: map[string]TokenRates{
			"gpt-4o-mini": {
				ProviderUSDPer1MInput:  0.15,
				ProviderUSDPer1MOutput: 0.60,
			},
		},
	}
}

func (r TokenRates) hasRates() bool {
	return r.CreditsPer1kInput > 0 || r.CreditsPer1kOutput > 0 ||
		r.ProviderUSDPer1MInput > 0 || r.ProviderUSDPer1MOutput > 0
}

func (r TokenRates) usesProviderUSD() bool {
	return r.ProviderUSDPer1MInput > 0 || r.ProviderUSDPer1MOutput > 0
}

// ResolveModelRates returns billing rates for profile and/or model name.
// Resolution order: profile_overrides → models[exact] → longest model_prefix → default.
func (f CreditPricingFile) ResolveModelRates(profileID, model string) TokenRates {
	if profileID = strings.TrimSpace(profileID); profileID != "" {
		if f.ProfileOverrides != nil {
			if r, ok := f.ProfileOverrides[profileID]; ok {
				return r
			}
		}
	}
	key := strings.ToLower(strings.TrimSpace(model))
	if key != "" && f.Models != nil {
		for k, r := range f.Models {
			if strings.EqualFold(k, key) {
				return r
			}
		}
		bestLen := 0
		var best TokenRates
		found := false
		for _, p := range f.ModelPrefixes {
			prefix := strings.ToLower(strings.TrimSpace(p.Prefix))
			if prefix == "" || !strings.HasPrefix(key, prefix) {
				continue
			}
			if len(prefix) >= bestLen {
				bestLen = len(prefix)
				best = p.TokenRates
				found = true
			}
		}
		if found {
			return best
		}
	}
	return f.Default
}

// CalculateTokenCredits computes billable credits from token usage.
// Provider-USD models: token_cost_cny = provider_usd × usd_cny_rate; base = cost_cny / credit_cny_anchor; bill = base × markup.
// Legacy per-1k rates are still supported for older config files.
func (f CreditPricingFile) CalculateTokenCredits(rates TokenRates, inputTokens, outputTokens int) float64 {
	if inputTokens <= 0 && outputTokens <= 0 {
		return 0
	}
	if rates.usesProviderUSD() {
		policy := normalizePricingPolicy(f.PricingPolicy)
		costUSD := float64(inputTokens)/1e6*rates.ProviderUSDPer1MInput +
			float64(outputTokens)/1e6*rates.ProviderUSDPer1MOutput
		costCNY := costUSD * policy.USDCNYRate
		baseCredits := costCNY / policy.CreditCNYAnchor
		return roundPricingCredits(baseCredits * policy.MarkupMultiplier)
	}
	in := float64(inputTokens) / 1000 * rates.CreditsPer1kInput
	out := float64(outputTokens) / 1000 * rates.CreditsPer1kOutput
	return roundPricingCredits(in + out)
}

func roundPricingCredits(v float64) float64 {
	return float64(int64(v*10000+0.5)) / 10000
}
