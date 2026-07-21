package cfg

import "testing"

func TestResolveModelRates(t *testing.T) {
	f := CreditPricingFile{
		Default: TokenRates{ProviderUSDPer1MInput: 0.15, ProviderUSDPer1MOutput: 0.60},
		Models: map[string]TokenRates{
			"gpt-4o-mini": {ProviderUSDPer1MInput: 0.15, ProviderUSDPer1MOutput: 0.60},
			"gpt-4o":      {ProviderUSDPer1MInput: 2.5, ProviderUSDPer1MOutput: 10.0},
		},
		ModelPrefixes: []modelPrefixRate{
			{Prefix: "gpt-4o", TokenRates: TokenRates{ProviderUSDPer1MInput: 2.5, ProviderUSDPer1MOutput: 10.0}},
			{Prefix: "gpt-4", TokenRates: TokenRates{ProviderUSDPer1MInput: 10.0, ProviderUSDPer1MOutput: 30.0}},
		},
		ProfileOverrides: map[string]TokenRates{
			"enterprise-fast": {ProviderUSDPer1MInput: 0.01, ProviderUSDPer1MOutput: 0.02},
		},
	}

	if r := f.ResolveModelRates("enterprise-fast", "gpt-4o"); r.ProviderUSDPer1MInput != 0.01 {
		t.Fatalf("profile override: got in=%v", r.ProviderUSDPer1MInput)
	}
	if r := f.ResolveModelRates("", "gpt-4o-2024-08-06"); r.ProviderUSDPer1MInput != 2.5 {
		t.Fatalf("prefix gpt-4o: got in=%v", r.ProviderUSDPer1MInput)
	}
	if r := f.ResolveModelRates("", "gpt-4-turbo"); r.ProviderUSDPer1MInput != 10.0 {
		t.Fatalf("prefix gpt-4: got in=%v", r.ProviderUSDPer1MInput)
	}
	if r := f.ResolveModelRates("", "unknown-model"); r.ProviderUSDPer1MInput != 0.15 {
		t.Fatalf("default: got in=%v", r.ProviderUSDPer1MInput)
	}
}

func TestCalculateTokenCreditsProviderUSD(t *testing.T) {
	f := CreditPricingFile{
		PricingPolicy: PricingPolicy{
			MarkupMultiplier: 4,
			CreditCNYAnchor:  0.068,
			USDCNYRate:       7.25,
		},
	}
	// gpt-4o: $2.5/1M in, $10/1M out → 1500 in + 500 out
	// cost_usd = 1500/1e6*2.5 + 500/1e6*10 = 0.00375 + 0.005 = 0.00875
	// cost_cny = 0.00875 * 7.25 = 0.0634375
	// base = 0.0634375 / 0.068 = 0.93305...
	// bill = base * 4 = 3.7322...
	rates := TokenRates{ProviderUSDPer1MInput: 2.5, ProviderUSDPer1MOutput: 10.0}
	got := f.CalculateTokenCredits(rates, 1500, 500)
	want := 3.7316
	if got < want-0.0001 || got > want+0.0001 {
		t.Fatalf("got %v want ~%v", got, want)
	}
}

func TestCalculateTokenCreditsLegacyPer1k(t *testing.T) {
	f := CreditPricingFile{}
	rates := TokenRates{CreditsPer1kInput: 1.0, CreditsPer1kOutput: 4.0}
	got := f.CalculateTokenCredits(rates, 1500, 500)
	want := 1.0*1.5 + 4.0*0.5
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestCalculateTokenCreditsMinimaxDefaultTier(t *testing.T) {
	f := CreditPricingFile{
		PricingPolicy: normalizePricingPolicy(PricingPolicy{
			MarkupMultiplier: 4,
			CreditCNYAnchor:  0.068,
			USDCNYRate:       7.25,
		}),
		Default: TokenRates{ProviderUSDPer1MInput: 0.15, ProviderUSDPer1MOutput: 0.60},
		ModelPrefixes: []modelPrefixRate{
			{Prefix: "minimax", TokenRates: TokenRates{ProviderUSDPer1MInput: 0.15, ProviderUSDPer1MOutput: 0.60}},
		},
	}
	rates := f.ResolveModelRates("", "minimax-m2.5")
	got := f.CalculateTokenCredits(rates, 7690, 1217)
	// cost_usd = 7690/1e6*0.15 + 1217/1e6*0.60 = 0.0011535 + 0.0007302 = 0.0018837
	// cost_cny = 0.0018837 * 7.25 = 0.013656825
	// base = 0.013656825 / 0.068 = 0.200836...
	// bill = 0.803345...
	if got < 0.803 || got > 0.804 {
		t.Fatalf("minimax-m2.5 got %v", got)
	}
}
