package runtime

import (
	"context"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/knowledgeclient"
	"hootrix-main-backend/service/sage/registry"
)

// skillHitPublic is aliased to stream.SkillHit in stream_bridge.go.

func normalizeSkillOwner(owner string) string {
	owner = strings.TrimSpace(owner)
	if owner == "" {
		return "openclaw"
	}
	return owner
}

func skillInstallCmd(owner, slug string) string {
	return catalog.SkillInstallCmd(normalizeSkillOwner(owner), strings.TrimSpace(slug))
}

func skillInstallSteps(locale, install string) []string {
	install = strings.TrimSpace(install)
	if install == "" {
		return nil
	}
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return []string{
			"在已安装 OpenClaw CLI 的终端中执行以下命令",
			install,
			"安装完成后重启 Gateway 或重新加载 skills（按 OpenClaw 文档）",
		}
	}
	return []string{
		"Run in a terminal where the OpenClaw CLI is available",
		install,
		"Restart the Gateway or reload skills per OpenClaw docs after install",
	}
}

func skillRowFromKnowledge(row knowledgeclient.SkillSearchRow) skillHitPublic {
	owner, pageURL := catalog.CanonicalSkillRef(row.Owner, row.Slug, row.URL)
	install := strings.TrimSpace(row.Install)
	if install == "" && row.Slug != "" {
		install = skillInstallCmd(owner, row.Slug)
	}
	return skillHitPublic{
		Title:   row.Title,
		Owner:   owner,
		Slug:    row.Slug,
		URL:     pageURL,
		Summary: row.Summary,
		Install: install,
		Score:   row.Score,
		Source:  row.Source,
	}
}

func (a *Agent) skillHitFromRegistryEntry(ctx context.Context, sk registry.SkillEntry, title, rationale string) skillHitPublic {
	install := strings.TrimSpace(sk.Install)
	if install == "" {
		install = skillInstallCmd("", sk.Slug)
	}
	return a.normalizeSkillHit(ctx, skillHitPublic{
		Title:   title,
		Slug:    sk.Slug,
		Summary: rationale,
		Install: install,
		Source:  "yaml_catalog",
	})
}

func skillRowMap(hit skillHitPublic) map[string]any {
	row := map[string]any{
		"slug":          hit.Slug,
		"owner":         hit.Owner,
		"title":         hit.Title,
		"url":           hit.URL,
		"summary":       hit.Summary,
		"install":       hit.Install,
		"install_steps": skillInstallSteps("", hit.Install),
		"score":         hit.Score,
		"source":        hit.Source,
	}
	if hit.TraceProblem != "" {
		row["trace_problem"] = hit.TraceProblem
	}
	if hit.Reason != "" {
		row["reason"] = hit.Reason
	}
	if hit.ExpectedEffect != "" {
		row["expected_effect"] = hit.ExpectedEffect
	}
	return row
}

func skillRowMapLocalized(hit skillHitPublic, locale string) map[string]any {
	m := skillRowMap(hit)
	m["install_steps"] = skillInstallSteps(locale, hit.Install)
	return m
}

func mergeSkillHits(existing, add []skillHitPublic, limit int) []skillHitPublic {
	if limit <= 0 {
		limit = 10
	}
	seen := make(map[string]struct{}, len(existing))
	out := make([]skillHitPublic, 0, limit)
	for _, h := range existing {
		key := skillHitKey(h)
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, h)
	}
	for _, h := range add {
		if len(out) >= limit {
			break
		}
		key := skillHitKey(h)
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, h)
	}
	return out
}

func skillHitKey(h skillHitPublic) string {
	slug := strings.TrimSpace(h.Slug)
	if slug == "" {
		return ""
	}
	return normalizeSkillOwner(h.Owner) + "/" + slug
}

func buildSkillFollowUps(chatCtx ChatContext, hits []skillHitPublic) []followUpPublic {
	if len(hits) == 0 {
		return nil
	}
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
	var out []followUpPublic
	top := hits[0]
	if top.Install != "" {
		label := "复制安装命令"
		if !zh {
			label = "Copy install command"
		}
		out = append(out, followUpPublic{
			ID:          "skill-copy-0",
			Label:       label,
			Kind:        "copy",
			CopyContent: top.Install,
			Source:      "search_skills",
		})
	}
	if title := strings.TrimSpace(top.Title); title != "" {
		var label, message string
		if zh {
			label = fmt.Sprintf("查看 %s 详情？", truncateRunes(title, 20))
			message = fmt.Sprintf("请读取 %s 的 SKILL.md，说明它的能力和适用场景。", skillDisplayName(top))
		} else {
			label = fmt.Sprintf("Read %s details?", truncateRunes(title, 20))
			message = fmt.Sprintf("Read the SKILL.md for %s and explain its capabilities and when to use it.", skillDisplayName(top))
		}
		out = append(out, followUpPublic{
			ID:      "skill-read-0",
			Label:   label,
			Kind:    "send",
			Message: message,
			Intent:  "skill_discovery",
			Source:  "search_skills",
		})
	}
	if len(hits) > 1 {
		var label, message string
		if zh {
			label = "对比这些 Skill 的差异？"
			message = "请对比刚才搜索到的 Skill，说明各自适用场景并给出安装建议。"
		} else {
			label = "Compare these skills?"
			message = "Compare the skills from the last search and recommend which to install for my use case."
		}
		out = append(out, followUpPublic{
			ID:      "skill-compare",
			Label:   label,
			Kind:    "send",
			Message: message,
			Intent:  "skill_discovery",
			Source:  "search_skills",
		})
	}
	return out
}

func skillDisplayName(h skillHitPublic) string {
	if t := strings.TrimSpace(h.Title); t != "" {
		return t
	}
	if h.Slug != "" {
		return normalizeSkillOwner(h.Owner) + "/" + h.Slug
	}
	return "skill"
}
