package playbook

import (
	"hootrix-main-backend/service/sage/catalog"
)

func applyCatalogHints(pack *EvidencePack, hints catalog.Hints) {
	if pack == nil {
		return
	}
	if hints.Skill != nil && hints.Skill.OK(0.5) {
		pack.RecommendedSkillSlug = hints.Skill.Slug
		pack.RecommendedSkillTitle = hints.Skill.Title
		pack.RecommendedSkillInstall = hints.Skill.Install
		pack.RecommendedSkillSource = string(hints.Skill.Source)
	}
	if hints.Plugin != nil && hints.Plugin.OK(0.5) {
		pack.RecommendedPluginName = hints.Plugin.Name
		pack.RecommendedPluginTitle = hints.Plugin.Title
		pack.RecommendedPluginInstall = hints.Plugin.Install
		pack.RecommendedPluginSource = string(hints.Plugin.Source)
	}
}
