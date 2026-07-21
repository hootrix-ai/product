package runtime

import (
	"encoding/json"
	"fmt"
	"strings"
)

const minVectorCatalogScore = 0.30

func normalizePluginSearchQuery(query string) string {
	query = strings.TrimSpace(query)
	if query == "" {
		return ""
	}
	repl := []string{
		"openclaw plugins install", "plugins install", "plugin catalog", "plugins catalog",
		"openclaw plugin", "clawhub plugin", "clawhub plugins", "plugin 目录", "plugins 目录",
		"有哪些", "相关的", "有什么", "recommend", "recommended", "related",
		"plugins", "plugin", "插件", "clawhub", "openclaw", "catalog", "目录", "install", "安装", "推荐",
	}
	lower := strings.ToLower(query)
	for _, phrase := range repl {
		lower = strings.ReplaceAll(lower, phrase, " ")
	}
	return strings.TrimSpace(collapseSpacesCatalog(lower))
}

func isWeakSkillQuery(query string) bool {
	switch strings.ToLower(strings.TrimSpace(query)) {
	case "", "skill", "skills":
		return true
	default:
		return false
	}
}

func isWeakPluginQuery(query string) bool {
	switch strings.ToLower(strings.TrimSpace(query)) {
	case "", "plugin", "plugins", "skill", "skills":
		return true
	default:
		return false
	}
}

func collapseSpacesCatalog(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func filterSkillHitsByScore(hits []skillHitPublic, minScore float64) []skillHitPublic {
	if minScore <= 0 || len(hits) == 0 {
		return hits
	}
	out := make([]skillHitPublic, 0, len(hits))
	for _, h := range hits {
		if h.Source == "knowledge_index" && h.Score > 0 && h.Score < minScore {
			continue
		}
		out = append(out, h)
	}
	return out
}

func filterPluginHitsByScore(hits []pluginHitPublic, minScore float64) []pluginHitPublic {
	if minScore <= 0 || len(hits) == 0 {
		return hits
	}
	out := make([]pluginHitPublic, 0, len(hits))
	for _, h := range hits {
		if h.Source == "knowledge_index" && h.Score > 0 && h.Score < minScore {
			continue
		}
		out = append(out, h)
	}
	return out
}

func formatSkillsContextBlock(hits []skillHitPublic) string {
	if len(hits) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("<retrieved_skills>\n")
	for i, h := range hits {
		fmt.Fprintf(&b, "[skill:%d] %s\n", i+1, strings.TrimSpace(h.Title))
		if pkg := strings.TrimSpace(h.Owner + "/" + h.Slug); pkg != "/" {
			fmt.Fprintf(&b, "Package: %s\n", strings.TrimPrefix(pkg, "/"))
		}
		if h.URL != "" {
			fmt.Fprintf(&b, "URL: %s\n", h.URL)
		}
		if h.Source != "" {
			fmt.Fprintf(&b, "Source: %s\n", h.Source)
		}
		if h.Score > 0 {
			fmt.Fprintf(&b, "Score: %.3f\n", h.Score)
		}
		if s := strings.TrimSpace(h.Summary); s != "" {
			fmt.Fprintf(&b, "Summary: %s\n", truncateRunes(s, 280))
		}
		if inst := strings.TrimSpace(h.Install); inst != "" {
			fmt.Fprintf(&b, "Install: %s\n", inst)
		}
		b.WriteString("\n")
	}
	b.WriteString("</retrieved_skills>")
	return b.String()
}

func formatPluginsContextBlock(hits []pluginHitPublic) string {
	if len(hits) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("<retrieved_plugins>\n")
	for i, h := range hits {
		title := strings.TrimSpace(h.Title)
		if title == "" {
			title = strings.TrimSpace(h.Name)
		}
		fmt.Fprintf(&b, "[plugin:%d] %s\n", i+1, title)
		if h.Name != "" {
			fmt.Fprintf(&b, "Package: %s\n", h.Name)
		}
		if h.URL != "" {
			fmt.Fprintf(&b, "URL: %s\n", h.URL)
		}
		if h.Source != "" {
			fmt.Fprintf(&b, "Source: %s\n", h.Source)
		}
		if h.Score > 0 {
			fmt.Fprintf(&b, "Score: %.3f\n", h.Score)
		}
		if s := strings.TrimSpace(h.Summary); s != "" {
			fmt.Fprintf(&b, "Summary: %s\n", truncateRunes(s, 280))
		}
		if inst := strings.TrimSpace(h.Install); inst != "" {
			fmt.Fprintf(&b, "Install: %s\n", inst)
		}
		b.WriteString("\n")
	}
	b.WriteString("</retrieved_plugins>")
	return b.String()
}

func catalogToolUsageHint(locale string) string {
	return knowledgeToolUsageHint(locale)
}

func catalogToolEmptyHint(locale, kind, query string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		if query != "" {
			return fmt.Sprintf("未找到与「%s」相关的 %s。请尝试更具体的关键词（如英文能力描述）。", query, kind)
		}
		return fmt.Sprintf("未找到相关 %s。请尝试更具体的关键词。", kind)
	}
	if query != "" {
		return fmt.Sprintf("No matching %s for “%s”. Try more specific keywords.", kind, query)
	}
	return fmt.Sprintf("No matching %s found. Try more specific keywords.", kind)
}

func buildCatalogToolResult(locale, kind, query, contextBlock string, count int) map[string]any {
	out := map[string]any{
		"query":         query,
		"count":         count,
		"context_block": contextBlock,
		"usage_hint":    catalogToolUsageHint(locale),
	}
	if contextBlock == "" {
		out["message"] = catalogToolEmptyHint(locale, kind, query)
	}
	return out
}

func structuredCatalogToolPrompt(toolName string, result map[string]any) string {
	contextBlock, _ := result["context_block"].(string)
	if strings.TrimSpace(contextBlock) == "" {
		b, _ := json.MarshalIndent(result, "", "  ")
		return fmt.Sprintf("Tool `%s` result (JSON):\n%s\n\nFormat the answer for the user.", toolName, string(b))
	}
	return fmt.Sprintf(
		"Tool `%s` returned catalog retrieval candidates in context_block below. Filter out items unrelated to the user's question; recommend only relevant matches with install commands and [ClawHub](url) links. Do not dump the raw catalog as a table.\n\n%s\n\n%s",
		toolName,
		contextBlock,
		catalogToolUsageHint("zh-CN"),
	)
}

func structuredToolResultPrompt(toolName string, result map[string]any) string {
	if block, _ := result["context_block"].(string); strings.TrimSpace(block) != "" {
		return structuredCatalogToolPrompt(toolName, result)
	}
	b, _ := json.MarshalIndent(result, "", "  ")
	return fmt.Sprintf("Tool `%s` result (JSON):\n%s\n\nFormat the answer for the user.", toolName, string(b))
}
