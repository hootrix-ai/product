package sitecredit

import "strings"

const defaultSoftThreshold = 10

// CreditTier is the balance band used for interception policy.
type CreditTier string

const (
	TierGreen  CreditTier = "green"
	TierYellow CreditTier = "yellow"
	TierRed    CreditTier = "red"
)

func softThreshold() float64 {
	return envFloat("CREDIT_SOFT_THRESHOLD", defaultSoftThreshold)
}

// ClassifyTier maps available balance to green / yellow / red.
func ClassifyTier(available float64) CreditTier {
	if available <= 0 {
		return TierRed
	}
	if available <= softThreshold() {
		return TierYellow
	}
	return TierGreen
}

func meterRequiresPreflight(slug string) bool {
	switch strings.TrimSpace(slug) {
	case "storage.spans_per_100", "storage.attachment_gb", "ai_agent.tokens", "storage.traces_per_1k":
		return true
	default:
		return false
	}
}

func meterBlockedOnDeficit(slug string) bool {
	switch strings.TrimSpace(slug) {
	case "storage.spans_per_100", "storage.attachment_gb", "storage.traces_per_1k", "ai_agent.tokens":
		return true
	default:
		return false
	}
}
