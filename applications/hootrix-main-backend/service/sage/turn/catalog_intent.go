package turn

import "strings"

// CatalogIntent classifies Skill/Plugin marketplace vs authoring questions.
type CatalogIntent string

const (
	CatalogCreateSkill    CatalogIntent = "create_skill"
	CatalogDiscoverSkill  CatalogIntent = "discover_skill"
	CatalogDiscoverPlugin CatalogIntent = "discover_plugin"
	CatalogOther          CatalogIntent = "other"
)

// ClassifyCatalogIntentRules is the fast path (~microseconds) for high-confidence catalog intents.
// Returns (intent, true) on hit; (_, false) when LLM or broader routing should decide.
func ClassifyCatalogIntentRules(msg string) (CatalogIntent, bool) {
	lower := stringsToLowerTrim(msg)
	if lower == "" {
		return CatalogOther, false
	}
	hasSkill := strings.Contains(lower, "skill") || strings.Contains(lower, "技能")
	hasPlugin := strings.Contains(lower, "plugin") || strings.Contains(lower, "插件")

	if ci, ok := classifyCatalogCreateSkillRules(lower, hasSkill); ok {
		return ci, true
	}
	if ci, ok := classifyCatalogDiscoverSkillRules(lower, hasSkill); ok {
		return ci, true
	}
	if ci, ok := classifyCatalogDiscoverPluginRules(lower, hasPlugin); ok {
		return ci, true
	}
	return CatalogOther, false
}

func classifyCatalogCreateSkillRules(lower string, hasSkill bool) (CatalogIntent, bool) {
	standalone := []string{"skill.md"}
	for _, p := range standalone {
		if strings.Contains(lower, p) {
			return CatalogCreateSkill, true
		}
	}
	if !hasSkill {
		return CatalogOther, false
	}
	phrases := []string{
		"create skill", "custom skill", "write skill", "build skill", "author skill",
		"自己写", "自己创建", "自己开发",
		"如何创建", "怎么创建", "怎样创建",
		"自定义 skill", "自定义skill", "自定义技能",
		"创建 skill", "创建skill", "创建技能",
	}
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return CatalogCreateSkill, true
		}
	}
	return CatalogOther, false
}

func classifyCatalogDiscoverSkillRules(lower string, hasSkill bool) (CatalogIntent, bool) {
	phrases := []string{
		"openclaw skills install", "skills install",
		"skill catalog", "skills catalog", "skill 目录",
	}
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return CatalogDiscoverSkill, true
		}
	}
	if !hasSkill {
		return CatalogOther, false
	}
	if strings.Contains(lower, "clawhub") && !strings.Contains(lower, "plugin") && !strings.Contains(lower, "插件") {
		return CatalogDiscoverSkill, true
	}
	hasAsk := strings.Contains(lower, "哪些") || strings.Contains(lower, "推荐") ||
		strings.Contains(lower, "有没有") || strings.Contains(lower, "recommend")
	if hasAsk {
		return CatalogDiscoverSkill, true
	}
	install := strings.Contains(lower, "install skill") || strings.Contains(lower, "安装 skill") || strings.Contains(lower, "安装技能")
	if install && !strings.Contains(lower, "创建") && !strings.Contains(lower, "create") {
		return CatalogDiscoverSkill, true
	}
	return CatalogOther, false
}

func classifyCatalogDiscoverPluginRules(lower string, hasPlugin bool) (CatalogIntent, bool) {
	phrases := []string{
		"openclaw plugins install", "plugins install",
		"plugin catalog", "plugins catalog", "plugin 目录",
		"clawhub plugin", "clawhub plugins",
	}
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return CatalogDiscoverPlugin, true
		}
	}
	if !hasPlugin {
		return CatalogOther, false
	}
	hasAsk := strings.Contains(lower, "哪些") || strings.Contains(lower, "推荐") ||
		strings.Contains(lower, "有没有") || strings.Contains(lower, "recommend")
	return CatalogDiscoverPlugin, hasAsk
}

// MightNeedCatalogIntentLLM reports whether ambiguous skill/plugin wording should call the LLM classifier.
func MightNeedCatalogIntentLLM(msg string) bool {
	lower := stringsToLowerTrim(msg)
	if lower == "" {
		return false
	}
	keywords := []string{
		"skill", "skills", "技能", "plugin", "plugins", "插件", "clawhub", "claw hub",
	}
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// MapCatalogIntentToRuntime maps catalog intents to Sage runtime intent labels.
func MapCatalogIntentToRuntime(ci CatalogIntent) string {
	switch ci {
	case CatalogCreateSkill:
		return "create_skill"
	case CatalogDiscoverSkill:
		return "skill_discovery"
	case CatalogDiscoverPlugin:
		return "plugin_discovery"
	default:
		return "chat"
	}
}

// ParseCatalogIntentLLM normalizes LLM output to a catalog intent.
func ParseCatalogIntentLLM(raw string) (CatalogIntent, bool) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)
	switch raw {
	case string(CatalogCreateSkill):
		return CatalogCreateSkill, true
	case string(CatalogDiscoverSkill), "skill_discovery", "skills":
		return CatalogDiscoverSkill, true
	case string(CatalogDiscoverPlugin), "plugin_discovery", "plugins":
		return CatalogDiscoverPlugin, true
	case string(CatalogOther), "chat":
		return CatalogOther, true
	default:
		return CatalogOther, false
	}
}

// IsCreateSkillIntent reports runtime create_skill intent.
func IsCreateSkillIntent(intent string) bool {
	return strings.TrimSpace(strings.ToLower(intent)) == "create_skill"
}

// IsNonCatalogDeterministicIntent reports intents resolved without catalog LLM (slash commands, observability).
func IsNonCatalogDeterministicIntent(intent string) bool {
	switch strings.TrimSpace(strings.ToLower(intent)) {
	case "deep_analysis", "daily_cost", "top_traces", "behavior_delta", "read_span", "input_tokens":
		return true
	default:
		return false
	}
}

// CatalogIntentDetectPrompt returns the LLM system prompt for catalog intent classification.
func CatalogIntentDetectPrompt(locale string) string {
	if locale == "zh-CN" || locale == "zh" {
		return `判断用户意图，只返回以下之一（不要解释、不要 JSON）：
create_skill
discover_skill
discover_plugin
other

含义：
- create_skill：用户想自己编写/创建自定义 Skill（含 SKILL.md、开发文档）
- discover_skill：在 ClawHub/Skill 市场查找、推荐或安装已有 Skill
- discover_plugin：查找、推荐或安装 Plugin
- other：与以上无关`
	}
	return `Determine the user's intent. Reply with exactly one label (no explanation, no JSON):
create_skill
discover_skill
discover_plugin
other

Meanings:
- create_skill: author or create a custom Skill (SKILL.md, how-to-build)
- discover_skill: find, recommend, or install Skills from ClawHub/marketplace
- discover_plugin: find, recommend, or install Plugins
- other: none of the above`
}
