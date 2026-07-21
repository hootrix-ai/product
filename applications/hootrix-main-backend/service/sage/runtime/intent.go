package runtime

import (
	"strings"

	"hootrix-main-backend/service/sage/turn"
)

func classifyIntent(msg, explicitIntent string) string {
	return turn.ClassifyIntent(msg, explicitIntent)
}

func resolvedIntent(chatCtx ChatContext, userMsg string) string {
	return turn.ResolveIntent(chatCtx, userMsg)
}

func isDeepAnalysisIntent(intent string) bool {
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "analyze", "improve", "deep_analysis", "analysis":
		return true
	default:
		return false
	}
}

func isDeepAnalysisPhrase(lower string) bool { return turn.IsDeepAnalysisPhrase(lower) }

func isDailyCostPhrase(lower string) bool { return turn.IsDailyCostPhrase(lower) }

func isTopTracesPhrase(lower string) bool { return turn.IsTopTracesPhrase(lower) }

func isBehaviorDeltaPhrase(lower string) bool { return turn.IsBehaviorDeltaPhrase(lower) }

func isSkillDiscoveryPhrase(lower string) bool { return turn.IsSkillDiscoveryPhrase(lower) }

func isPluginDiscoveryPhrase(lower string) bool { return turn.IsPluginDiscoveryPhrase(lower) }
