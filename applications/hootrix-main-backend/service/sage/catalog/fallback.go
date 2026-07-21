package catalog

import (
	"strings"

	"hootrix-main-backend/service/sage/registry"
)

func skillFromFallback(traceText string, skillHist map[string]int) *ResolveResult {
	sk := registry.Default().BestSkillMatch(traceText, skillHist)
	if sk == nil {
		return nil
	}
	title := sk.TitleZH
	if title == "" {
		title = sk.TitleEN
	}
	rationale := sk.RationaleZH
	if rationale == "" {
		rationale = sk.RationaleEN
	}
	install := sk.Install
	if install == "" {
		install = SkillInstallCmd("openclaw", sk.Slug)
	}
	return &ResolveResult{
		Kind:       KindSkill,
		Source:     SourceFallback,
		Slug:       sk.Slug,
		Owner:      "openclaw",
		Title:      title,
		Rationale:  rationale,
		Install:    install,
		Confidence: 0.68,
	}
}

func pluginFromFallback(traceText string, installed map[string]bool) *ResolveResult {
	pl := registry.Default().BestPluginMatch(traceText, installed)
	if pl == nil {
		return nil
	}
	title := pl.TitleZH
	if title == "" {
		title = pl.TitleEN
	}
	rationale := pl.RationaleZH
	if rationale == "" {
		rationale = pl.RationaleEN
	}
	install := pl.Install
	if install == "" {
		install = PluginInstallCmd(pl.Name)
	}
	return &ResolveResult{
		Kind:       KindPlugin,
		Source:     SourceFallback,
		Name:       pl.Name,
		Title:      title,
		Rationale:  rationale,
		Install:    install,
		Confidence: 0.70,
	}
}

func SkillInstallCmd(owner, slug string) string {
	owner = strings.TrimPrefix(strings.TrimSpace(owner), "@")
	slug = strings.TrimSpace(slug)
	if owner == "" {
		owner = "openclaw"
	}
	return "openclaw skills install clawhub:@" + owner + "/" + slug
}

func PluginInstallCmd(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	if !strings.HasPrefix(name, "@") {
		name = "@" + name
	}
	return "openclaw plugins install clawhub:" + name
}

func filterSkillCandidates(items []Candidate, skillHist map[string]int) []Candidate {
	if len(items) == 0 {
		return nil
	}
	out := make([]Candidate, 0, len(items))
	for _, c := range items {
		slug := strings.ToLower(strings.TrimSpace(c.Slug))
		if slug == "" {
			continue
		}
		if skillHist != nil {
			if skillHist[slug] > 0 || skillHist[c.Slug] > 0 {
				continue
			}
		}
		out = append(out, c)
	}
	return out
}

func filterPluginCandidates(items []Candidate, installed map[string]bool) []Candidate {
	if len(items) == 0 {
		return nil
	}
	out := make([]Candidate, 0, len(items))
	for _, c := range items {
		name := strings.ToLower(strings.TrimSpace(c.Name))
		if name == "" {
			continue
		}
		if installed != nil && installed[name] {
			continue
		}
		out = append(out, c)
	}
	return out
}
