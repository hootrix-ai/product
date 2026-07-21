// Package skills defines ClawHub/OpenClaw skill catalog taxonomy constants.
// Slugs align with clawhub-schema SKILL_CATEGORY_DEFINITIONS.
// See https://github.com/openclaw/clawhub/blob/main/specs/catalog-taxonomy.md
package skills

// Category is the primary browse taxonomy slug for a skill.
type Category string

const (
	// CategoryLimit is the max number of category slugs stored per skill.
	CategoryLimit = 3

	CategoryIntegrations  Category = "integrations"  // 集成、API、第三方服务
	CategoryAutomation    Category = "automation"    // 自动化、工作流
	CategoryResearch      Category = "research"      // 研究、文献、资料
	CategoryDevelopment   Category = "development"   // 开发、编程
	CategoryProductivity  Category = "productivity"  // 生产力、效率
	CategoryCommunication Category = "communication" // 沟通、协作
	CategoryCreative      Category = "creative"      // 创意、设计
	CategoryKnowledge     Category = "knowledge"     // 知识、学习
	CategoryAgents        Category = "agents"        // 代理、助手
	CategoryOperations    Category = "operations"    // 运营、管理
	CategorySecurity      Category = "security"      // 安全、防护
	CategoryFinance       Category = "finance"       // 财务、会计
	CategoryLifestyle     Category = "lifestyle"     // 生活、健康
	CategoryOther         Category = "other"         // 其他
)

var allCategories = []Category{
	CategoryIntegrations,
	CategoryAutomation,
	CategoryResearch,
	CategoryDevelopment,
	CategoryProductivity,
	CategoryCommunication,
	CategoryCreative,
	CategoryKnowledge,
	CategoryAgents,
	CategoryOperations,
	CategorySecurity,
	CategoryFinance,
	CategoryLifestyle,
	CategoryOther,
}

// 添加中文
var categoryNames = map[Category]string{
	CategoryIntegrations:  "集成、API、第三方服务",
	CategoryAutomation:    "自动化、工作流",
	CategoryResearch:      "研究、文献、资料",
	CategoryDevelopment:   "开发、编程",
	CategoryProductivity:  "生产力、效率",
	CategoryCommunication: "沟通、协作",
	CategoryCreative:      "创意、设计",
}

var validCategories = func() map[Category]struct{} {
	out := make(map[Category]struct{}, len(allCategories))
	for _, c := range allCategories {
		out[c] = struct{}{}
	}
	return out
}()

// legacyCategoryAliases maps retired browse slugs to their canonical replacements.
var legacyCategoryAliases = map[string]Category{
	"mcp-tools": CategoryIntegrations,
	"prompts":   CategoryAgents,
	"workflows": CategoryAutomation,
	"dev-tools": CategoryDevelopment,
	"data":      CategoryIntegrations,
}

// All returns every controlled skill category slug in browse order.
func All() []Category {
	out := make([]Category, len(allCategories))
	copy(out, allCategories)
	return out
}

// IsValid reports whether slug is a controlled skill category.
func IsValid(slug string) bool {
	_, ok := validCategories[Category(slug)]
	return ok
}

// Resolve maps slug to a controlled category. Retired browse aliases are accepted.
func Resolve(slug string) (Category, bool) {
	if slug == "" {
		return "", false
	}
	if IsValid(slug) {
		return Category(slug), true
	}
	c, ok := legacyCategoryAliases[slug]
	return c, ok
}
