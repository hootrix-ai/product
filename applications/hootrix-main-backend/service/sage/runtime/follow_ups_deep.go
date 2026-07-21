package runtime

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"hootrix-main-backend/service/sage/followups"
	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/rules"
)

func buildDeepAnalysisFollowUps(chatCtx ChatContext, validatedJSON string) []followUpPublic {
	actions := analysisRecommendationActions(validatedJSON)
	if len(actions) == 0 {
		return nil
	}
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
	var out []followUpPublic
	for i, act := range actions {
		if len(out) >= followups.MaxFollowUps {
			break
		}
		label := act.LabelEN
		if zh && strings.TrimSpace(act.LabelZH) != "" {
			label = act.LabelZH
		}
		if strings.TrimSpace(label) == "" {
			continue
		}
		switch act.Kind {
		case "navigate":
			href := navigateHrefFromPayload(act.Payload)
			if href == "" {
				continue
			}
			out = append(out, followUpPublic{
				ID:     fmt.Sprintf("deep-nav-%d", i),
				Label:  label,
				Kind:   "navigate",
				Href:   href,
				Source: "deep_analysis",
			})
		case "copy_text", "copy_step_patch":
			content := copyContentFromPayload(act.Payload)
			if content == "" {
				continue
			}
			out = append(out, followUpPublic{
				ID:          fmt.Sprintf("deep-copy-%d", i),
				Label:       label,
				Kind:        "copy",
				CopyContent: content,
				Source:      "deep_analysis",
			})
		}
	}
	return out
}

func analysisRecommendationActions(validatedJSON string) []rules.Action {
	validatedJSON = strings.TrimSpace(validatedJSON)
	if validatedJSON == "" {
		return nil
	}
	var out llm.AnalysisOutput
	if err := json.Unmarshal([]byte(validatedJSON), &out); err != nil {
		return nil
	}
	var actions []rules.Action
	for _, rec := range out.Recommendations {
		actions = append(actions, rec.Actions...)
	}
	return actions
}

func navigateHrefFromPayload(payload map[string]any) string {
	if payload == nil {
		return ""
	}
	route, _ := payload["route"].(string)
	if strings.TrimSpace(route) == "" {
		route = "/traces"
	}
	q := url.Values{}
	for _, key := range []string{"trace_id", "thread_key", "agent_id", "span_id"} {
		if v, ok := payload[key].(string); ok && strings.TrimSpace(v) != "" {
			q.Set(key, strings.TrimSpace(v))
		}
	}
	if len(q) > 0 {
		return route + "?" + q.Encode()
	}
	return route
}

func copyContentFromPayload(payload map[string]any) string {
	if payload == nil {
		return ""
	}
	for _, key := range []string{"copy_content", "content", "after"} {
		if v, ok := payload[key].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
