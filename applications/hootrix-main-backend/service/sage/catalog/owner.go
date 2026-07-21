package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

var installOwnerRE = regexp.MustCompile(`@([a-zA-Z0-9_-]+)/[a-zA-Z0-9_-]+`)

// OwnerFromMap extracts publisher handle from ClawHub API JSON (search, list, detail).
func OwnerFromMap(m map[string]any) string {
	if m == nil {
		return ""
	}
	for _, k := range []string{"ownerHandle", "publisherHandle", "creatorHandle", "publisher", "creator"} {
		if h := strField(m, k); h != "" {
			return normalizeOwnerHandle(h)
		}
	}
	if v, ok := m["owner"]; ok {
		switch o := v.(type) {
		case string:
			if h := normalizeOwnerHandle(o); h != "" {
				return h
			}
		case map[string]any:
			for _, k := range []string{"handle", "ownerHandle", "name", "id"} {
				if h := normalizeOwnerHandle(strField(o, k)); h != "" {
					return h
				}
			}
		}
	}
	for _, k := range []string{"install", "installCommand"} {
		if h := ownerFromInstall(strField(m, k)); h != "" {
			return h
		}
	}
	return ""
}

func normalizeOwnerHandle(h string) string {
	h = strings.TrimPrefix(strings.TrimSpace(h), "@")
	if h == "" || strings.EqualFold(h, "openclaw") {
		return h
	}
	return h
}

func ownerFromInstall(install string) string {
	install = strings.TrimSpace(install)
	if install == "" {
		return ""
	}
	if m := installOwnerRE.FindStringSubmatch(install); len(m) == 2 {
		return m[1]
	}
	return ""
}

// ResolveSkillOwner fetches /api/v1/skills/{slug} and returns the publisher handle.
func (c *ClawHubClient) ResolveSkillOwner(ctx context.Context, slug string) (string, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return "", fmt.Errorf("slug required")
	}
	body, status, err := c.getStatus(ctx, "/api/v1/skills/"+url.PathEscape(slug))
	if err != nil {
		return "", err
	}
	if status >= 400 && status != http.StatusConflict {
		return "", fmt.Errorf("clawhub status %d", status)
	}
	var root map[string]any
	if json.Unmarshal(body, &root) != nil {
		return "", fmt.Errorf("invalid skill detail json")
	}
	if o := OwnerFromMap(root); o != "" {
		return o, nil
	}
	var amb struct {
		Matches []struct {
			OwnerHandle string `json:"ownerHandle"`
		} `json:"matches"`
	}
	if json.Unmarshal(body, &amb) == nil && len(amb.Matches) > 0 {
		if h := normalizeOwnerHandle(amb.Matches[0].OwnerHandle); h != "" {
			return h, nil
		}
	}
	return c.resolveSkillOwnerBySearch(ctx, slug)
}

func (c *ClawHubClient) resolveSkillOwnerBySearch(ctx context.Context, slug string) (string, error) {
	candidates, err := c.SearchSkills(ctx, slug, 8)
	if err != nil {
		return "", err
	}
	for _, cand := range candidates {
		if !strings.EqualFold(cand.Slug, slug) {
			continue
		}
		if h := normalizeOwnerHandle(cand.Owner); h != "" && !strings.EqualFold(h, "openclaw") {
			return h, nil
		}
	}
	for _, cand := range candidates {
		if strings.EqualFold(cand.Slug, slug) {
			if h := normalizeOwnerHandle(cand.Owner); h != "" {
				return h, nil
			}
		}
	}
	return "", fmt.Errorf("owner not found for %s", slug)
}

// NormalizeSkillRef resolves publisher handle and canonical page URL for a skill.
func (c *ClawHubClient) NormalizeSkillRef(ctx context.Context, owner, slug, pageURL string) (string, string) {
	owner = strings.TrimSpace(owner)
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return EffectiveOwner(owner), pageURL
	}
	if owner == "" || strings.EqualFold(owner, "openclaw") {
		if resolved, err := c.ResolveSkillOwner(ctx, slug); err == nil && resolved != "" {
			owner = resolved
		}
	}
	owner = EffectiveOwner(owner)
	return owner, SkillPageURL(owner, slug)
}

// EffectiveOwner returns owner or "openclaw" when unknown (install command fallback only).
func EffectiveOwner(owner string) string {
	owner = normalizeOwnerHandle(owner)
	if owner == "" {
		return "openclaw"
	}
	return owner
}

// SkillPageURL builds canonical ClawHub skill page URL.
func SkillPageURL(owner, slug string) string {
	owner = EffectiveOwner(owner)
	slug = strings.TrimSpace(slug)
	return fmt.Sprintf("https://clawhub.ai/%s/skills/%s", owner, slug)
}

// PluginPageURL builds canonical ClawHub plugin page URL.
func PluginPageURL(owner, slug string) string {
	owner = EffectiveOwner(owner)
	slug = strings.TrimSpace(slug)
	slug = strings.TrimPrefix(slug, "@")
	if i := strings.Index(slug, "/"); i >= 0 {
		slug = slug[i+1:]
	}
	return fmt.Sprintf("https://clawhub.ai/%s/plugins/%s", owner, slug)
}

var skillPagePathRE = regexp.MustCompile(`(?i)^/([^/]+)/skills/([^/]+)/?$`)

// ParseSkillPageURL extracts owner and slug from a ClawHub skill page URL.
func ParseSkillPageURL(raw string) (owner, slug string, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", "", false
	}
	host := strings.ToLower(strings.TrimPrefix(u.Host, "www."))
	if !strings.HasSuffix(host, "clawhub.ai") {
		return "", "", false
	}
	m := skillPagePathRE.FindStringSubmatch(u.Path)
	if len(m) != 3 {
		return "", "", false
	}
	owner = normalizeOwnerHandle(m[1])
	slug = strings.TrimSpace(m[2])
	if slug == "" {
		return "", "", false
	}
	return owner, slug, true
}

// CanonicalSkillRef returns resolved owner and page URL for a skill reference.
func CanonicalSkillRef(owner, slug, pageURL string) (string, string) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return EffectiveOwner(owner), pageURL
	}
	if o, s, ok := ParseSkillPageURL(pageURL); ok && strings.EqualFold(s, slug) && o != "" && !strings.EqualFold(o, "openclaw") {
		owner = o
	}
	return EffectiveOwner(owner), SkillPageURL(owner, slug)
}
