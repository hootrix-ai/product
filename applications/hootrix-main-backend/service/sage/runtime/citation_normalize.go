package runtime

import (
	"context"
	"strings"

	"hootrix-main-backend/service/sage/catalog"
	"hootrix-main-backend/service/sage/knowledgeclient"
)

func (a *Agent) clawHubClient() *catalog.ClawHubClient {
	if a == nil {
		return nil
	}
	return catalog.NewClawHubClient(a.cfg.ClawHubRegistry, a.cfg.ClawHubToken)
}

func (a *Agent) normalizeSkillCitation(ctx context.Context, c knowledgeclient.Citation) knowledgeclient.Citation {
	if a == nil || strings.TrimSpace(c.Slug) == "" {
		return c
	}
	if c.Source != knowledgeclient.SourceClawHubSkills && c.Brand != "clawhub" &&
		!strings.Contains(strings.ToLower(c.URL), "clawhub.ai") {
		return c
	}
	claw := a.clawHubClient()
	owner, url := c.Owner, c.URL
	if claw != nil {
		owner, url = claw.NormalizeSkillRef(ctx, owner, c.Slug, url)
	} else {
		owner = catalog.EffectiveOwner(owner)
		url = catalog.SkillPageURL(owner, c.Slug)
	}
	c.Owner = owner
	c.URL = url
	if c.Brand == "" {
		c.Brand = "clawhub"
	}
	return c
}

func (a *Agent) normalizeCitationPublic(ctx context.Context, c citationPublic) citationPublic {
	if strings.TrimSpace(c.Slug) == "" {
		return c
	}
	if c.Brand != "clawhub" && c.Source != string(knowledgeclient.SourceClawHubSkills) &&
		!strings.Contains(strings.ToLower(c.URL), "clawhub.ai") {
		return c
	}
	claw := a.clawHubClient()
	owner, url := c.Owner, c.URL
	if claw != nil {
		owner, url = claw.NormalizeSkillRef(ctx, owner, c.Slug, url)
	} else {
		owner = catalog.EffectiveOwner(owner)
		url = catalog.SkillPageURL(owner, c.Slug)
	}
	c.Owner = owner
	c.URL = url
	if c.Brand == "" {
		c.Brand = "clawhub"
	}
	return c
}

func (a *Agent) normalizeSkillHit(ctx context.Context, hit skillHitPublic) skillHitPublic {
	if strings.TrimSpace(hit.Slug) == "" {
		return hit
	}
	claw := a.clawHubClient()
	owner, url := hit.Owner, hit.URL
	if claw != nil {
		owner, url = claw.NormalizeSkillRef(ctx, owner, hit.Slug, url)
	} else {
		owner = catalog.EffectiveOwner(owner)
		url = catalog.SkillPageURL(owner, hit.Slug)
	}
	hit.Owner = owner
	hit.URL = url
	if hit.Install == "" {
		hit.Install = skillInstallCmd(owner, hit.Slug)
	}
	return hit
}

func (a *Agent) skillHitFromClawHubSearch(
	ctx context.Context,
	query string,
	skillHist map[string]int,
	state *loopState,
	seen map[string]struct{},
	issue traceIssue,
) *skillHitPublic {
	claw := a.clawHubClient()
	if claw == nil {
		return nil
	}
	candidates, err := claw.SearchSkills(ctx, query, 5)
	if err != nil || len(candidates) == 0 {
		return nil
	}
	for _, cand := range candidates {
		owner := catalog.EffectiveOwner(cand.Owner)
		hit := skillHitPublic{
			Slug:    cand.Slug,
			Owner:   owner,
			Title:   cand.DisplayName,
			URL:     catalog.SkillPageURL(owner, cand.Slug),
			Summary: cand.Summary,
			Install: skillInstallCmd(owner, cand.Slug),
			Score:   cand.Score,
			Source:  "clawhub_api",
		}
		hit = a.normalizeSkillHit(ctx, hit)
		key := skillHitKey(hit)
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		if skillHist != nil && skillHist[hit.Slug] > 0 {
			continue
		}
		seen[key] = struct{}{}
		hit.TraceProblem = issue.Summary
		hit.Reason = coalesceNonEmpty(hit.Summary, issue.Reason)
		hit.ExpectedEffect = issue.ExpectedEffect
		if state != nil && state.citations != nil {
			state.citations.AddCitation(a.normalizeSkillCitation(ctx, knowledgeclient.Citation{
				URL:     hit.URL,
				Title:   hit.Title,
				Snippet: hit.Summary,
				Brand:   "clawhub",
				Source:  knowledgeclient.SourceClawHubSkills,
				Owner:   hit.Owner,
				Slug:    hit.Slug,
			}))
		}
		return &hit
	}
	return nil
}
