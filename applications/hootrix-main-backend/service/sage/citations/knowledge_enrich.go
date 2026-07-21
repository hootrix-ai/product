package citations

import (
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/knowledgeclient"
	"hootrix-main-backend/service/sage/stream"
)

// InjectKnowledgeLinks adds OpenClaw / ClawHub pill links when the answer lacks citation links.
func InjectKnowledgeLinks(answer string, citations []stream.Citation, locale string) string {
	if answer == "" || len(citations) == 0 {
		return answer
	}
	if hasKnowledgeCitationLink(answer) {
		return answer
	}
	primary := pickPrimaryKnowledgeCitation(citations)
	if primary.URL == "" {
		return answer
	}
	label := knowledgePillLabel(primary)
	pill := fmt.Sprintf("[%s](%s)", label, primary.URL)
	zh := locale == "zh-CN" || locale == "zh"
	prefix := "Source: "
	if zh {
		prefix = "参考："
	}
	return strings.TrimRight(answer, "\n") + "\n\n" + prefix + pill
}

// ShouldAutoInjectKnowledgeLinks reports whether post-processing may append doc citation pills.
func ShouldAutoInjectKnowledgeLinks(intent string, needProductExplainer, needAnalysisFormat bool) bool {
	if needAnalysisFormat {
		return false
	}
	if needProductExplainer {
		return true
	}
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "create_skill", "skill_discovery", "skills", "plugin_discovery", "plugins":
		return true
	default:
		return false
	}
}

func hasKnowledgeCitationLink(answer string) bool {
	lower := strings.ToLower(answer)
	return strings.Contains(lower, "docs.openclaw.ai") ||
		strings.Contains(lower, "clawhub.ai") ||
		strings.Contains(lower, "[openclaw](") ||
		strings.Contains(lower, "[clawhub](")
}

func pickPrimaryKnowledgeCitation(citations []stream.Citation) stream.Citation {
	for _, c := range citations {
		if c.Source == string(knowledgeclient.SourceOpenClawDocs) && strings.TrimSpace(c.URL) != "" {
			return c
		}
	}
	for _, c := range citations {
		if strings.TrimSpace(c.URL) != "" && c.Brand == "openclaw" {
			return c
		}
	}
	for _, c := range citations {
		if strings.TrimSpace(c.URL) != "" {
			return c
		}
	}
	return stream.Citation{}
}

func knowledgePillLabel(c stream.Citation) string {
	if c.Brand == "clawhub" {
		return "ClawHub"
	}
	return "OpenClaw"
}
