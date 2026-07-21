package runtime

import (
	"context"
	"strings"
	"sync"

	"hootrix-main-backend/service/sage/catalog"
	sagecitations "hootrix-main-backend/service/sage/citations"
	"hootrix-main-backend/service/sage/knowledgeclient"
	"hootrix-main-backend/service/sage/stream"
)

func (a *Agent) enrichAnswerSkillCitations(
	ctx context.Context,
	chatCtx ChatContext,
	answer string,
	meta *StreamMeta,
) (string, bool) {
	if a == nil || answer == "" {
		return answer, false
	}
	candidates := sagecitations.ExtractSkillNameCandidates(answer)
	if len(candidates) == 0 {
		return answer, false
	}

	seen := make(map[string]struct{})
	var hits []skillHitPublic
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)

	limit := len(candidates)
	if limit > 8 {
		limit = 8
	}
	for i := 0; i < limit; i++ {
		name := candidates[i]
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			hit := a.resolveSkillByName(ctx, chatCtx, name, nil)
			if hit == nil {
				return
			}
			key := skillHitKey(*hit)
			if key == "" {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if _, ok := seen[key]; ok {
				return
			}
			if len(hits) >= 8 {
				return
			}
			seen[key] = struct{}{}
			hits = append(hits, *hit)
		}(name)
	}
	wg.Wait()

	if len(hits) == 0 {
		return answer, false
	}

	if meta != nil {
		meta.SkillHits = mergeSkillHits(meta.SkillHits, hits, 8)
		add := make([]citationPublic, 0, len(hits))
		for _, h := range hits {
			c := a.normalizeSkillCitation(ctx, knowledgeclient.Citation{
				URL:     h.URL,
				Title:   h.Title,
				Snippet: h.Summary,
				Brand:   "clawhub",
				Source:  knowledgeclient.SourceClawHubSkills,
				Owner:   h.Owner,
				Slug:    h.Slug,
			})
			add = append(add, citationPublicFrom(c))
		}
		meta.Citations = mergeCitationPublic(meta.Citations, add)
	}

	updated := sagecitations.InjectSkillLinks(answer, skillHitsToStream(hits), displaySkillTitle)
	return updated, updated != answer
}

func skillHitsToStream(hits []skillHitPublic) []stream.SkillHit {
	out := make([]stream.SkillHit, len(hits))
	for i, h := range hits {
		out[i] = stream.SkillHit(h)
	}
	return out
}

func (a *Agent) resolveSkillByName(ctx context.Context, chatCtx ChatContext, name string, state *loopState) *skillHitPublic {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}

	slugGuess := sagecitations.SlugifySkillName(name)
	if slugGuess != "" {
		if hit := a.resolveSkillBySlugQuery(ctx, slugGuess, name, state); hit != nil {
			return hit
		}
	}

	if a.knowClient.Enabled() {
		result, err := a.knowClient.SearchSkills(ctx, chatCtx.ModelProfileID, name, 8)
		if err == nil {
			bestScore := 0
			var best *skillHitPublic
			for _, row := range result.Results {
				score := sagecitations.SkillMatchScore(name, row.Slug, row.Title)
				if score < 80 {
					continue
				}
				hit := a.normalizeSkillHit(ctx, skillRowFromKnowledge(row))
				if score > bestScore {
					bestScore = score
					h := hit
					best = &h
				}
			}
			if best != nil {
				if state != nil && state.citations != nil {
					state.citations.AddCitation(a.normalizeSkillCitation(ctx, knowledgeclient.Citation{
						URL: best.URL, Title: best.Title, Snippet: best.Summary,
						Brand: "clawhub", Source: knowledgeclient.SourceClawHubSkills,
						Owner: best.Owner, Slug: best.Slug,
					}))
				}
				return best
			}
		}
	}

	return a.searchClawHubSkillByName(ctx, name)
}

func (a *Agent) searchClawHubSkillByName(ctx context.Context, name string) *skillHitPublic {
	claw := a.clawHubClient()
	if claw == nil {
		return nil
	}
	candidates, err := claw.SearchSkills(ctx, name, 8)
	if err != nil {
		return nil
	}
	bestScore := 0
	var best *skillHitPublic
	for _, cand := range candidates {
		score := sagecitations.SkillMatchScore(name, cand.Slug, cand.DisplayName)
		if score < 80 {
			continue
		}
		owner := catalog.EffectiveOwner(cand.Owner)
		title := cand.DisplayName
		if title == "" {
			title = name
		}
		hit := a.normalizeSkillHit(ctx, skillHitPublic{
			Slug:    cand.Slug,
			Owner:   owner,
			Title:   title,
			URL:     catalog.SkillPageURL(owner, cand.Slug),
			Summary: cand.Summary,
			Install: skillInstallCmd(owner, cand.Slug),
			Score:   cand.Score,
			Source:  "clawhub_api",
		})
		if score > bestScore {
			bestScore = score
			h := hit
			best = &h
		}
	}
	return best
}

func (a *Agent) resolveSkillBySlugQuery(ctx context.Context, slug, displayName string, state *loopState) *skillHitPublic {
	claw := a.clawHubClient()
	if claw == nil {
		return nil
	}
	owner, err := claw.ResolveSkillOwner(ctx, slug)
	if err != nil {
		candidates, serr := claw.SearchSkills(ctx, slug, 5)
		if serr != nil {
			return nil
		}
		for _, cand := range candidates {
			if strings.EqualFold(cand.Slug, slug) || strings.EqualFold(cand.DisplayName, displayName) {
				owner = catalog.EffectiveOwner(cand.Owner)
				title := cand.DisplayName
				if title == "" {
					title = displayName
				}
				hit := a.normalizeSkillHit(ctx, skillHitPublic{
					Slug: cand.Slug, Owner: owner, Title: title,
					URL:     catalog.SkillPageURL(owner, cand.Slug),
					Summary: cand.Summary, Install: skillInstallCmd(owner, cand.Slug),
					Source: "clawhub_api",
				})
				return &hit
			}
		}
		return nil
	}
	title := displayName
	if title == "" {
		title = slug
	}
	hit := a.normalizeSkillHit(ctx, skillHitPublic{
		Slug: slug, Owner: owner, Title: title,
		URL:     catalog.SkillPageURL(owner, slug),
		Install: skillInstallCmd(owner, slug),
		Source:  "clawhub_api",
	})
	return &hit
}

func slugifySkillName(name string) string { return sagecitations.SlugifySkillName(name) }

func skillMatchScore(query, slug, title string) int {
	return sagecitations.SkillMatchScore(query, slug, title)
}

func skillNameMatches(query, slug, title string) bool {
	return sagecitations.SkillNameMatches(query, slug, title)
}

func extractSkillNameCandidates(text string) []string {
	return sagecitations.ExtractSkillNameCandidates(text)
}

func injectSkillCitationLinks(answer string, hits []skillHitPublic) string {
	return sagecitations.InjectSkillLinks(answer, skillHitsToStream(hits), displaySkillTitle)
}
