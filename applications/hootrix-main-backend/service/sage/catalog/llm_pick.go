package catalog

// PickOutput is the LLM selection result for a candidate list.
type PickOutput struct {
	PickIndex   int     `json:"pick_index"`
	Confidence  float64 `json:"confidence"`
	Rationale   string  `json:"rationale"`
	DisplayName string  `json:"display_name,omitempty"`
}

func bestScored(items []Candidate) Candidate {
	best := items[0]
	for _, c := range items[1:] {
		if c.Score > best.Score {
			best = c
		}
	}
	return best
}

func confidenceFromScore(score float64) float64 {
	if score <= 0 {
		return 0.65
	}
	if score > 1 {
		score = 1
	}
	if score < 0.5 {
		return 0.55
	}
	return 0.55 + (score-0.5)*0.3
}

func candidateToSkillResult(c Candidate, source Source, confidence float64, rationale string) *ResolveResult {
	title := c.DisplayName
	if title == "" {
		title = c.Slug
	}
	if rationale == "" {
		rationale = "任务语义匹配 skill " + c.Slug + "，建议安装专用 skill。"
	}
	return &ResolveResult{
		Kind:       KindSkill,
		Source:     source,
		Slug:       c.Slug,
		Owner:      c.Owner,
		Title:      title,
		Rationale:  rationale,
		Install:    SkillInstallCmd(c.Owner, c.Slug),
		Confidence: confidence,
	}
}

func candidateToPluginResult(c Candidate, source Source, confidence float64, rationale string) *ResolveResult {
	title := c.DisplayName
	if title == "" {
		title = c.Name
	}
	if rationale == "" {
		rationale = "任务语义匹配 plugin " + c.Name + "，建议安装扩展。"
	}
	return &ResolveResult{
		Kind:       KindPlugin,
		Source:     source,
		Name:       c.Name,
		Title:      title,
		Rationale:  rationale,
		Install:    PluginInstallCmd(c.Name),
		Confidence: confidence,
	}
}
