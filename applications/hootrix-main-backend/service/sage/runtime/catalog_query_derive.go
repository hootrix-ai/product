package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/tools"
)

const maxCatalogSearchQueryHistoryTurns = 6
const catalogSearchQueryHistoryMaxRunes = 800

var catalogQueryFromAnswerRE = regexp.MustCompile(`与「([^」]+)」相关|recommendations for “([^”]+)”|recommendations for "([^"]+)"`)

type catalogSearchQueryLLMResponse struct {
	Query  string `json:"query"`
	Reason string `json:"reason"`
}

func isCatalogSearchTool(toolName string) bool {
	switch toolName {
	case tools.NameSearchSkills, tools.NameSearchPlugins, tools.NameSearchKnowledge:
		return true
	default:
		return false
	}
}

func (a *Agent) llmDeriveCatalogSearchQuery(
	ctx context.Context,
	chatCtx ChatContext,
	history []map[string]string,
	userMsg, toolName string,
	onUsage func(llm.UsageMeta),
) (string, error) {
	if a == nil || a.llm == nil {
		return "", catalogSearchQueryDeriveError(chatCtx.Locale, toolName)
	}
	sys := catalogSearchQuerySystemPrompt(chatCtx.Locale, toolName)
	userPayload := catalogSearchQueryUserPayload(userMsg, toolName, history)
	msgs := []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": userPayload},
	}
	raw, usage, err := a.llm.Complete(ctx, chatCtx.ModelProfileID, msgs, 128, 0.1)
	if onUsage != nil && usage.Billable() {
		onUsage(usage)
	}
	if err == nil {
		if query, ok := parseCatalogSearchQueryLLMResponse(toolName, raw); ok {
			return query, nil
		}
	}
	if query, ok := fallbackCatalogSearchQueryFromHistory(history, toolName, userMsg); ok {
		return query, nil
	}
	return "", catalogSearchQueryDeriveError(chatCtx.Locale, toolName)
}

func catalogSearchQueryUserPayload(userMsg, toolName string, history []map[string]string) string {
	payload := map[string]any{
		"user_message": strings.TrimSpace(userMsg),
		"tool":         toolName,
	}
	if turns := recentCatalogSearchHistoryTurns(history); len(turns) > 0 {
		payload["conversation"] = turns
	}
	b, _ := json.Marshal(payload)
	return string(b)
}

func recentCatalogSearchHistoryTurns(history []map[string]string) []map[string]string {
	if len(history) == 0 {
		return nil
	}
	start := len(history) - maxCatalogSearchQueryHistoryTurns
	if start < 0 {
		start = 0
	}
	out := make([]map[string]string, 0, len(history)-start)
	for _, m := range history[start:] {
		role := strings.TrimSpace(m["role"])
		content := strings.TrimSpace(m["content"])
		if role == "" || content == "" {
			continue
		}
		out = append(out, map[string]string{
			"role":    role,
			"content": truncateRunes(content, catalogSearchQueryHistoryMaxRunes),
		})
	}
	return out
}

func parseCatalogSearchQueryLLMResponse(toolName, raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	var out catalogSearchQueryLLMResponse
	if err := json.Unmarshal([]byte(extractJSONObject(raw)), &out); err != nil {
		return "", false
	}
	query := normalizeCatalogSearchQuery(toolName, out.Query)
	if query == "" || isWeakCatalogSearchQuery(toolName, query) {
		return "", false
	}
	return query, true
}

func fallbackCatalogSearchQueryFromHistory(history []map[string]string, toolName, userMsg string) (string, bool) {
	if query, ok := catalogSearchQueryFromPriorAnswer(history, toolName); ok {
		return query, true
	}
	for i := len(history) - 1; i >= 0; i-- {
		m := history[i]
		if strings.TrimSpace(m["role"]) != "user" {
			continue
		}
		msg := strings.TrimSpace(m["content"])
		if msg == "" || msg == strings.TrimSpace(userMsg) || isVagueCatalogFollowUp(msg) {
			continue
		}
		query := normalizeCatalogSearchQuery(toolName, msg)
		if query != "" && !isWeakCatalogSearchQuery(toolName, query) {
			return query, true
		}
	}
	return "", false
}

func catalogSearchQueryFromPriorAnswer(history []map[string]string, toolName string) (string, bool) {
	for i := len(history) - 1; i >= 0; i-- {
		if strings.TrimSpace(history[i]["role"]) != "assistant" {
			continue
		}
		content := strings.TrimSpace(history[i]["content"])
		if content == "" {
			continue
		}
		if m := catalogQueryFromAnswerRE.FindStringSubmatch(content); len(m) > 0 {
			for _, topic := range m[1:] {
				topic = strings.TrimSpace(topic)
				if topic == "" {
					continue
				}
				query := normalizeCatalogSearchQuery(toolName, topic)
				if query != "" && !isWeakCatalogSearchQuery(toolName, query) {
					return query, true
				}
			}
		}
	}
	return "", false
}

func isVagueCatalogFollowUp(msg string) bool {
	lower := strings.ToLower(strings.TrimSpace(msg))
	if lower == "" {
		return true
	}
	vaguePhrases := []string{
		"还有哪些", "同类型", "同类", "还有别的", "更多", "再来几个", "再推荐",
		"similar", "more skill", "other skill", "compare these skill",
		"对比刚才", "对比这些 skill", "compare the skills from the last search",
	}
	for _, p := range vaguePhrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

func catalogSearchQueryDeriveError(locale, toolName string) error {
	msg, _ := weakSearchQueryResult(locale, toolName)["message"].(string)
	if msg == "" {
		return fmt.Errorf("catalog search query unavailable")
	}
	return fmt.Errorf("%s", msg)
}

func catalogSearchQuerySystemPrompt(locale, toolName string) string {
	target := catalogSearchTargetLabel(locale, toolName)
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return fmt.Sprintf(`你是 Sage 的检索条件生成器。根据用户问题与 conversation 历史，提炼用于 %s 向量检索的搜索关键词。

规则：
- 先理解用户真正想找的能力/场景，再输出 query
- 若当前问题是追问（如「还有哪些同类型推荐」），必须从 conversation 中还原上一轮讨论的具体能力/场景
- query 为 2–6 个简短关键词，优先英文能力词（如 send email、smtp、weather forecast）
- 禁止仅输出 skill、plugin、插件、技能、clawhub、openclaw、catalog、目录、install、安装、推荐、相关 等泛化词
- 只输出 JSON：{"query":"...","reason":"一句话说明"}"`, target)
	}
	return fmt.Sprintf(`You are Sage's retrieval query generator. From the user's question and conversation history, produce search keywords for %s vector retrieval.

Rules:
- Understand the capability or scenario the user wants, then output query
- For follow-ups (e.g. "more similar recommendations"), recover the concrete capability from conversation
- query: 2–6 short keywords, prefer English capability terms (e.g. send email, smtp, weather forecast)
- Do NOT output only generic words: skill, plugin, clawhub, openclaw, catalog, install, recommend, related
- Reply with JSON only: {"query":"...","reason":"one sentence"}`, target)
}

func catalogSearchTargetLabel(locale, toolName string) string {
	zh := locale == "zh-CN" || locale == "zh"
	switch toolName {
	case tools.NameSearchPlugins:
		if zh {
			return "OpenClaw Plugin 目录"
		}
		return "OpenClaw plugin catalog"
	case tools.NameSearchKnowledge:
		if zh {
			return "OpenClaw 知识库"
		}
		return "OpenClaw knowledge base"
	default:
		if zh {
			return "OpenClaw Skill 目录"
		}
		return "OpenClaw skill catalog"
	}
}

func normalizeCatalogSearchQuery(toolName, query string) string {
	switch toolName {
	case tools.NameSearchPlugins:
		return normalizePluginSearchQuery(query)
	default:
		return catalog.NormalizeSkillSearchQuery(query)
	}
}

func isWeakCatalogSearchQuery(toolName, query string) bool {
	switch toolName {
	case tools.NameSearchPlugins:
		return isWeakPluginQuery(query)
	case tools.NameSearchKnowledge:
		return isWeakKnowledgeQuery(query)
	default:
		return isWeakSkillQuery(query)
	}
}

func isWeakKnowledgeQuery(query string) bool {
	if isWeakSkillQuery(query) {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(query)) {
	case "knowledge", "doc", "docs", "document", "documentation", "文档", "知识库":
		return true
	default:
		return false
	}
}

func catalogSearchQueryFromArgs(toolName string, args map[string]any) (string, bool) {
	raw := searchPatternArg(args)
	if raw == "" {
		raw = strArg(args, "query", "")
	}
	query := normalizeCatalogSearchQuery(toolName, raw)
	if query == "" || isWeakCatalogSearchQuery(toolName, query) {
		return query, false
	}
	return query, true
}

func weakSearchQueryResult(locale, toolName string) map[string]any {
	kind := catalogSearchTargetLabel(locale, toolName)
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return map[string]any{
			"error":   "weak_search_query",
			"message": fmt.Sprintf("检索条件过于泛化，无法搜索 %s。请先分析用户问题，提炼具体能力/场景关键词（如 send email、weather），再重新调用工具。", kind),
		}
	}
	return map[string]any{
		"error":   "weak_search_query",
		"message": fmt.Sprintf("Search query is too generic for %s. Analyze the user's question, derive specific capability keywords (e.g. send email, weather), then call the tool again.", kind),
	}
}

func mergeToolCallQuery(call llm.ToolCall, query string) (llm.ToolCall, error) {
	args := map[string]any{}
	if strings.TrimSpace(call.Arguments) != "" {
		if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
			return call, err
		}
	}
	args["query"] = query
	b, err := json.Marshal(args)
	if err != nil {
		return call, err
	}
	call.Arguments = string(b)
	return call, nil
}
