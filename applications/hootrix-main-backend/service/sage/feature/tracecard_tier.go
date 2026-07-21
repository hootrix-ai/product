package feature

// CompressionTier controls how much detail is kept in TraceCard for LLM context.
type CompressionTier string

const (
	TierFull     CompressionTier = "full"
	TierSummary  CompressionTier = "summary"
	TierSkeleton CompressionTier = "skeleton"
)

const (
	traceCardSummarySpanThreshold  = 60
	traceCardSkeletonSpanThreshold   = 120
)

// PickTraceCardTier chooses a compression tier based on span count and card size.
func PickTraceCardTier(spanCount int, card TraceCard) CompressionTier {
	if spanCount >= traceCardSkeletonSpanThreshold {
		return TierSkeleton
	}
	if spanCount >= traceCardSummarySpanThreshold {
		return TierSummary
	}
	if len(card.TopCostSpans) > traceCardTopSpans*2 {
		return TierSummary
	}
	return TierFull
}

// ApplyTraceCardTier trims card detail according to tier.
func ApplyTraceCardTier(card TraceCard, tier CompressionTier) TraceCard {
	card.CompressionTier = string(tier)
	switch tier {
	case TierSkeleton:
		card.TopCostSpans = trimCostSpans(card.TopCostSpans, 3)
		card.TopInputTokenSpans = trimCostSpans(card.TopInputTokenSpans, 3)
		card.RedundantTools = trimRedundant(card.RedundantTools, 2)
		card.FailedSteps = trimFailed(card.FailedSteps, 2)
	case TierSummary:
		card.TopCostSpans = trimCostSpans(card.TopCostSpans, traceCardTopSpans)
		card.TopInputTokenSpans = trimCostSpans(card.TopInputTokenSpans, traceCardTopSpans)
		card.RedundantTools = trimRedundant(card.RedundantTools, 3)
		card.FailedSteps = trimFailed(card.FailedSteps, 3)
	default:
		card.CompressionTier = string(TierFull)
	}
	return card
}

func trimCostSpans(in []CostSpan, n int) []CostSpan {
	if len(in) <= n {
		return in
	}
	return append([]CostSpan(nil), in[:n]...)
}

func trimRedundant(in []RedundantTool, n int) []RedundantTool {
	if len(in) <= n {
		return in
	}
	return append([]RedundantTool(nil), in[:n]...)
}

func trimFailed(in []FailedStep, n int) []FailedStep {
	if len(in) <= n {
		return in
	}
	return append([]FailedStep(nil), in[:n]...)
}
