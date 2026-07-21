package runtime

import (
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/knowledgeclient"
)

// pluginHitPublic is aliased to stream.PluginHit in stream_bridge.go.

func pluginInstallCmd(name string) string {
	return catalog.PluginInstallCmd(strings.TrimSpace(name))
}

func pluginInstallSteps(locale, install string) []string {
	install = strings.TrimSpace(install)
	if install == "" {
		return nil
	}
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return []string{
			"在已安装 OpenClaw CLI 的终端中执行以下命令",
			install,
			"安装完成后重启 Gateway 或重新加载 plugins（按 OpenClaw 文档）",
		}
	}
	return []string{
		"Run in a terminal where the OpenClaw CLI is available",
		install,
		"Restart the Gateway or reload plugins per OpenClaw docs after install",
	}
}

func pluginRowFromKnowledge(row knowledgeclient.PluginSearchRow) pluginHitPublic {
	name := strings.TrimSpace(row.Name)
	owner := strings.TrimSpace(row.Owner)
	if name == "" && row.Slug != "" {
		owner = strings.TrimPrefix(owner, "@")
		name = "@" + owner + "/" + row.Slug
	}
	install := strings.TrimSpace(row.Install)
	if install == "" && name != "" {
		install = pluginInstallCmd(name)
	}
	url := strings.TrimSpace(row.URL)
	if url == "" && row.Slug != "" {
		url = catalog.PluginPageURL(owner, row.Slug)
	}
	return pluginHitPublic{
		Name:    name,
		Owner:   owner,
		Slug:    row.Slug,
		Title:   row.Title,
		URL:     url,
		Summary: row.Summary,
		Install: install,
		Score:   row.Score,
		Source:  row.Source,
	}
}

func pluginRowMapLocalized(hit pluginHitPublic, locale string) map[string]any {
	row := map[string]any{
		"name":    hit.Name,
		"owner":   hit.Owner,
		"slug":    hit.Slug,
		"title":   hit.Title,
		"url":     hit.URL,
		"summary": hit.Summary,
		"install": hit.Install,
		"score":   hit.Score,
		"source":  hit.Source,
	}
	steps := pluginInstallSteps(locale, hit.Install)
	if len(steps) > 0 {
		row["install_steps"] = steps
	}
	return row
}

func mergePluginHits(existing, add []pluginHitPublic, limit int) []pluginHitPublic {
	if limit <= 0 {
		limit = 10
	}
	seen := make(map[string]struct{}, len(existing))
	out := make([]pluginHitPublic, 0, limit)
	for _, h := range existing {
		key := pluginHitKey(h)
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
		key := pluginHitKey(h)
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

func pluginHitKey(h pluginHitPublic) string {
	if name := strings.TrimSpace(h.Name); name != "" {
		return name
	}
	slug := strings.TrimSpace(h.Slug)
	if slug == "" {
		return ""
	}
	return strings.TrimSpace(h.Owner) + "/" + slug
}

func buildPluginFollowUps(chatCtx ChatContext, hits []pluginHitPublic) []followUpPublic {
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
			ID:          "plugin-copy-0",
			Label:       label,
			Kind:        "copy",
			CopyContent: top.Install,
			Source:      "search_plugins",
		})
	}
	if title := strings.TrimSpace(top.Title); title != "" {
		var label, message string
		display := pluginDisplayName(top)
		if zh {
			label = fmt.Sprintf("查看 %s 详情？", truncateRunes(title, 20))
			message = fmt.Sprintf("请读取 %s 的文档，说明它的能力和适用场景。", display)
		} else {
			label = fmt.Sprintf("Read %s details?", truncateRunes(title, 20))
			message = fmt.Sprintf("Read the documentation for %s and explain its capabilities and when to use it.", display)
		}
		out = append(out, followUpPublic{
			ID:      "plugin-read-0",
			Label:   label,
			Kind:    "send",
			Message: message,
			Intent:  "plugin_discovery",
			Source:  "search_plugins",
		})
	}
	if len(hits) > 1 {
		var label, message string
		if zh {
			label = "对比这些 Plugin 的差异？"
			message = "请对比刚才搜索到的 Plugin，说明各自适用场景并给出安装建议。"
		} else {
			label = "Compare these plugins?"
			message = "Compare the plugins from the last search and recommend which to install for my use case."
		}
		out = append(out, followUpPublic{
			ID:      "plugin-compare",
			Label:   label,
			Kind:    "send",
			Message: message,
			Intent:  "plugin_discovery",
			Source:  "search_plugins",
		})
	}
	return out
}

func pluginDisplayName(h pluginHitPublic) string {
	if t := strings.TrimSpace(h.Title); t != "" {
		return t
	}
	if h.Name != "" {
		return h.Name
	}
	if h.Slug != "" {
		return h.Owner + "/" + h.Slug
	}
	return "plugin"
}

func pluginHitFromClawHubSearch(cand catalog.Candidate) pluginHitPublic {
	owner := strings.TrimSpace(cand.Owner)
	name := strings.TrimSpace(cand.Name)
	if name == "" {
		name = "@" + owner + "/" + strings.TrimSpace(cand.Slug)
	}
	slug := strings.TrimSpace(cand.Slug)
	if slug == "" {
		slug = strings.TrimPrefix(strings.TrimPrefix(name, "@"), owner+"/")
	}
	return pluginHitPublic{
		Name:    name,
		Owner:   owner,
		Slug:    slug,
		Title:   cand.DisplayName,
		URL:     catalog.PluginPageURL(owner, slug),
		Summary: cand.Summary,
		Install: pluginInstallCmd(name),
		Score:   cand.Score,
		Source:  "clawhub_api",
	}
}
