package playbook

import (
	"hootrix-main-backend/service/sage/registry"
)

// applyBusinessEvidence attaches matched business-playbook context to evidence.
func applyBusinessEvidence(ev *EvidencePack, ruleID, locale string) {
	if ev == nil {
		return
	}
	reg := registry.Default()
	bp := reg.BestBusinessPlaybook(ev.TraceUserText, ruleID, ev.Platform)
	if bp == nil {
		return
	}
	ev.BusinessPattern = bp.ID
	if bp.SkillSlug == "" {
		return
	}
	ev.RecommendedSkillSlug = bp.SkillSlug
	if sk := reg.SkillBySlug(bp.SkillSlug); sk != nil {
		ev.RecommendedSkillInstall = sk.Install
		zh := locale == "zh-CN" || locale == "zh"
		if zh && sk.TitleZH != "" {
			ev.RecommendedSkillTitle = sk.TitleZH
		} else {
			ev.RecommendedSkillTitle = sk.TitleEN
		}
	} else if bp.SkillSlug != "" {
		ev.RecommendedSkillInstall = "openclaw skills install clawhub:@openclaw/" + bp.SkillSlug
		if ev.RecommendedSkillTitle == "" {
			ev.RecommendedSkillTitle = "Install " + bp.SkillSlug + " skill"
		}
	}
}

func businessHeadlineForEvidence(ev EvidencePack, locale string) string {
	if ev.BusinessPattern == "" {
		return ""
	}
	bp := registry.Default().BusinessPlaybookByID(ev.BusinessPattern)
	return registry.Default().BusinessHeadline(bp, locale)
}
