package turn

import (
	"regexp"
	"strconv"
	"strings"
)

const (
	toolDailyCost     = "get_daily_cost"
	toolTopTraces     = "get_top_traces"
	toolBehaviorDelta = "get_behavior_delta"
	toolReadSpan       = "read_span"
	toolErrorSummary   = "get_error_summary"
	toolLatencyStats   = "get_latency_stats"
	toolSearchSkills   = "search_skills"
	toolSearchPlugins  = "search_plugins"
)

var daysInMessageRE = regexp.MustCompile(`(?i)(?:最近\s*)?(\d{1,3})\s*天|last\s+(\d{1,3})\s+days?`)

// ExecutionSpecForIntent returns a deterministic tool graph when the intent is tool-bound.
func ExecutionSpecForIntent(c Context, userMsg, intent string) (ExecutionSpec, bool) {
	intent = strings.TrimSpace(strings.ToLower(intent))
	switch intent {
	case "daily_cost", "cost":
		return ExecutionSpec{
			Tool: toolDailyCost,
			Args: map[string]any{"days": parseDaysFromMessage(userMsg, 7)},
		}, true
	case "top_traces", "top":
		return ExecutionSpec{
			Tool: toolTopTraces,
			Args: map[string]any{"limit": 10, "sort": "tokens"},
		}, true
	case "behavior_delta", "drift":
		days := parseDaysFromMessage(userMsg, 7)
		return ExecutionSpec{
			Tool: toolBehaviorDelta,
			Args: map[string]any{"days": days},
		}, true
	case "read_span", "span":
		if ref := extractSpanRef(userMsg); ref != "" && c.Scoped() {
			return ExecutionSpec{
				Tool: toolReadSpan,
				Args: map[string]any{"span_ref": ref},
			}, true
		}
		return ExecutionSpec{}, false
	case "skill_discovery", "skills":
		return ExecutionSpec{
			Tool: toolSearchSkills,
			Args: map[string]any{"limit": 10},
		}, true
	case "plugin_discovery", "plugins":
		return ExecutionSpec{
			Tool: toolSearchPlugins,
			Args: map[string]any{"limit": 10},
		}, true
	default:
		return ExecutionSpec{}, false
	}
}

func parseDaysFromMessage(msg string, defaultDays int) int {
	if m := daysInMessageRE.FindStringSubmatch(msg); len(m) > 0 {
		for i := 1; i < len(m); i++ {
			if m[i] == "" {
				continue
			}
			if n, err := strconv.Atoi(m[i]); err == nil && n > 0 && n <= 90 {
				return n
			}
		}
	}
	lower := strings.ToLower(strings.TrimSpace(msg))
	if strings.Contains(lower, "today") || strings.Contains(msg, "今天") {
		return 1
	}
	return defaultDays
}

func extractSpanRef(msg string) string {
	msg = strings.TrimSpace(msg)
	for _, prefix := range []string{"/span ", "/span\t"} {
		if strings.HasPrefix(strings.ToLower(msg), prefix) {
			return strings.TrimSpace(msg[len(prefix):])
		}
	}
	lower := strings.ToLower(msg)
	for _, key := range []string{"span_id:", "span id:", "span_id=", "span id="} {
		if idx := strings.Index(lower, key); idx >= 0 {
			rest := strings.TrimSpace(msg[idx+len(key):])
			if rest != "" {
				if cut := strings.Fields(rest); len(cut) > 0 {
					return strings.Trim(cut[0], "`,\"'")
				}
			}
		}
	}
	return ""
}
