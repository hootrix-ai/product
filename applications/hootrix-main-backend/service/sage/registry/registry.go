package registry

import (
	"embed"
	"fmt"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

//go:embed catalog/*.yaml
var catalogFS embed.FS

const (
	OpenClawConfigPath = "~/.openclaw/openclaw.json"
	openClawPromptPath = "~/.openclaw/agents/<agentId>/prompt.md"
)

var (
	defaultRegistry *Registry
	loadOnce        sync.Once
)

// Registry holds curated playbook recipes and skill index (structured, not RAG).
type Registry struct {
	Version           string
	Skills            []SkillEntry
	Plugins           []PluginEntry
	Playbooks         []PlaybookRecipe
	BusinessPlaybooks []BusinessPlaybookRecipe
}

type PluginEntry struct {
	Name        string   `yaml:"name"`
	Install     string   `yaml:"install"`
	Triggers    []string `yaml:"triggers"`
	TitleZH     string   `yaml:"title_zh"`
	TitleEN     string   `yaml:"title_en"`
	RationaleZH string   `yaml:"rationale_zh"`
	RationaleEN string   `yaml:"rationale_en"`
}

type PluginMatch struct {
	Entry PluginEntry
	Score int
}

type BusinessPlaybookRecipe struct {
	ID           string       `yaml:"id"`
	TaskPatterns []string     `yaml:"task_patterns"`
	RuleIDs      []string     `yaml:"rule_ids"`
	Platform     string       `yaml:"platform"`
	SkillSlug    string       `yaml:"skill_slug"`
	HeadlineZH   string       `yaml:"headline_zh"`
	HeadlineEN   string       `yaml:"headline_en"`
	Steps        []RecipeStep `yaml:"steps"`
}

type SkillEntry struct {
	Slug        string   `yaml:"slug"`
	Install     string   `yaml:"install"`
	Tags        []string `yaml:"tags"`
	Triggers    []string `yaml:"triggers"`
	TitleZH     string   `yaml:"title_zh"`
	TitleEN     string   `yaml:"title_en"`
	RationaleZH string   `yaml:"rationale_zh"`
	RationaleEN string   `yaml:"rationale_en"`
}

type PlaybookRecipe struct {
	ID       string       `yaml:"id"`
	RuleIDs  []string     `yaml:"rule_ids"`
	Platform string       `yaml:"platform"`
	Steps    []RecipeStep `yaml:"steps"`
}

type RecipeStep struct {
	Kind            string `yaml:"kind"`
	TitleZH         string `yaml:"title_zh"`
	TitleEN         string `yaml:"title_en"`
	LabelZH         string `yaml:"label_zh"`
	LabelEN         string `yaml:"label_en"`
	RiskTier        string `yaml:"risk_tier"`
	PayloadZH       string `yaml:"payload_zh"`
	PayloadEN       string `yaml:"payload_en"`
	PayloadTemplate string `yaml:"payload_template"`
}

// RenderedStep is a registry recipe step ready for playbook conversion.
type RenderedStep struct {
	Order       int
	Title       string
	Label       string
	RiskTier    string
	Kind        string
	Target      string
	TargetFile  string
	Payload     string
	Explanation string
}

// SkillMatch is a catalog skill recommendation for a trace.
type SkillMatch struct {
	Entry SkillEntry
	Score int
}

// TemplateVars holds {{var}} substitutions for registry payloads.
type TemplateVars struct {
	SkillName            string
	SkillCount           int
	SkillTitle           string
	SkillInstall         string
	PluginTitle          string
	PluginInstall        string
	BloatSpanName        string
	BloatSpanKind        string
	BloatSpanTokens      int64
	BloatSpanSharePct    float64
	TopRepeatedTool      string
	AgentID              string
}

// Default returns the embedded playbook + skill catalog.
func Default() *Registry {
	loadOnce.Do(func() {
		r, err := LoadEmbedded()
		if err != nil {
			defaultRegistry = &Registry{Version: "1"}
		} else {
			defaultRegistry = r
		}
	})
	return defaultRegistry
}

// LoadEmbedded parses embedded YAML catalogs.
func LoadEmbedded() (*Registry, error) {
	skillsRaw, err := catalogFS.ReadFile("catalog/skills.yaml")
	if err != nil {
		return nil, err
	}
	pbRaw, err := catalogFS.ReadFile("catalog/playbooks.yaml")
	if err != nil {
		return nil, err
	}
	bizRaw, err := catalogFS.ReadFile("catalog/business_playbooks.yaml")
	if err != nil {
		return nil, err
	}
	pluginsRaw, err := catalogFS.ReadFile("catalog/plugins.yaml")
	if err != nil {
		return nil, err
	}
	var skillsDoc struct {
		Version string       `yaml:"version"`
		Skills  []SkillEntry `yaml:"skills"`
	}
	if err := yaml.Unmarshal(skillsRaw, &skillsDoc); err != nil {
		return nil, fmt.Errorf("skills.yaml: %w", err)
	}
	var pbDoc struct {
		Version   string           `yaml:"version"`
		Playbooks []PlaybookRecipe `yaml:"playbooks"`
	}
	if err := yaml.Unmarshal(pbRaw, &pbDoc); err != nil {
		return nil, fmt.Errorf("playbooks.yaml: %w", err)
	}
	var bizDoc struct {
		Version           string                   `yaml:"version"`
		BusinessPlaybooks []BusinessPlaybookRecipe `yaml:"business_playbooks"`
	}
	if err := yaml.Unmarshal(bizRaw, &bizDoc); err != nil {
		return nil, fmt.Errorf("business_playbooks.yaml: %w", err)
	}
	var pluginsDoc struct {
		Version string        `yaml:"version"`
		Plugins []PluginEntry `yaml:"plugins"`
	}
	if err := yaml.Unmarshal(pluginsRaw, &pluginsDoc); err != nil {
		return nil, fmt.Errorf("plugins.yaml: %w", err)
	}
	return &Registry{
		Version:           pbDoc.Version,
		Skills:            skillsDoc.Skills,
		Plugins:           pluginsDoc.Plugins,
		Playbooks:         pbDoc.Playbooks,
		BusinessPlaybooks: bizDoc.BusinessPlaybooks,
	}, nil
}

// MatchSkills scores catalog skills against trace text and installed skill hist.
func (r *Registry) MatchSkills(traceText string, skillHist map[string]int) []SkillMatch {
	if r == nil {
		return nil
	}
	text := strings.ToLower(traceText)
	var out []SkillMatch
	for _, sk := range r.Skills {
		if skillHist != nil && skillHist[sk.Slug] > 0 {
			continue
		}
		score := 0
		for _, tr := range sk.Triggers {
			if tr == "" {
				continue
			}
			if strings.Contains(text, strings.ToLower(tr)) {
				score++
			}
		}
		if score > 0 {
			out = append(out, SkillMatch{Entry: sk, Score: score})
		}
	}
	return out
}

// BestSkillMatch returns the highest-scoring skill not already in hist.
func (r *Registry) BestSkillMatch(traceText string, skillHist map[string]int) *SkillEntry {
	matches := r.MatchSkills(traceText, skillHist)
	if len(matches) == 0 {
		return nil
	}
	best := matches[0]
	for _, m := range matches[1:] {
		if m.Score > best.Score {
			best = m
		}
	}
	entry := best.Entry
	return &entry
}

// BusinessMatch is a scored business-playbook hit for a trace task pattern.
type BusinessMatch struct {
	Recipe BusinessPlaybookRecipe
	Score  int
}

// MatchBusinessPlaybooks scores business playbooks against trace text and rule.
func (r *Registry) MatchBusinessPlaybooks(traceText, ruleID, platform string) []BusinessMatch {
	if r == nil || strings.TrimSpace(traceText) == "" {
		return nil
	}
	text := strings.ToLower(traceText)
	var out []BusinessMatch
	for _, bp := range r.BusinessPlaybooks {
		if !businessRecipeMatches(bp, ruleID, platform) {
			continue
		}
		score := 0
		for _, pat := range bp.TaskPatterns {
			pat = strings.TrimSpace(pat)
			if pat == "" {
				continue
			}
			if strings.Contains(text, strings.ToLower(pat)) {
				score++
			}
		}
		if score > 0 {
			out = append(out, BusinessMatch{Recipe: bp, Score: score})
		}
	}
	return out
}

// BestBusinessPlaybook returns the highest-scoring business playbook for trace + rule.
func (r *Registry) BestBusinessPlaybook(traceText, ruleID, platform string) *BusinessPlaybookRecipe {
	matches := r.MatchBusinessPlaybooks(traceText, ruleID, platform)
	if len(matches) == 0 {
		return nil
	}
	best := matches[0]
	for _, m := range matches[1:] {
		if m.Score > best.Score {
			best = m
		}
	}
	rec := best.Recipe
	return &rec
}

// BusinessStepsFor renders steps from a business playbook recipe.
func (r *Registry) BusinessStepsFor(rec *BusinessPlaybookRecipe, locale string, vars TemplateVars) []RenderedStep {
	if rec == nil {
		return nil
	}
	if rec.SkillSlug != "" && vars.SkillInstall == "" {
		if sk := r.SkillBySlug(rec.SkillSlug); sk != nil {
			vars.SkillInstall = sk.Install
			if vars.SkillTitle == "" {
				if locale == "zh-CN" || locale == "zh" {
					vars.SkillTitle = sk.TitleZH
				} else {
					vars.SkillTitle = sk.TitleEN
				}
			}
		} else {
			vars.SkillInstall = fmt.Sprintf("openclaw skills install clawhub:@openclaw/%s", rec.SkillSlug)
			if vars.SkillTitle == "" {
				vars.SkillTitle = fmt.Sprintf("Install %s skill", rec.SkillSlug)
			}
		}
	}
	zh := locale == "zh-CN" || locale == "zh"
	var steps []RenderedStep
	order := 1
	for _, rs := range rec.Steps {
		st := renderRecipeStep(rs, order, zh, vars)
		if st.Payload == "" && st.Kind != "navigate" {
			order++
			continue
		}
		steps = append(steps, st)
		order++
	}
	return steps
}

func businessRecipeMatches(rec BusinessPlaybookRecipe, ruleID, platform string) bool {
	found := false
	for _, id := range rec.RuleIDs {
		if id == ruleID {
			found = true
			break
		}
	}
	if !found {
		return false
	}
	if rec.Platform == "" {
		return true
	}
	return strings.EqualFold(rec.Platform, platform)
}

func (r *Registry) BusinessHeadline(rec *BusinessPlaybookRecipe, locale string) string {
	if rec == nil {
		return ""
	}
	if locale == "zh-CN" || locale == "zh" {
		if rec.HeadlineZH != "" {
			return rec.HeadlineZH
		}
	}
	return rec.HeadlineEN
}

// BusinessPlaybookByID finds a business playbook by id.
func (r *Registry) BusinessPlaybookByID(id string) *BusinessPlaybookRecipe {
	if r == nil || id == "" {
		return nil
	}
	for i := range r.BusinessPlaybooks {
		if r.BusinessPlaybooks[i].ID == id {
			return &r.BusinessPlaybooks[i]
		}
	}
	return nil
}

// StepsFor builds rendered steps from registry recipes for a rule.
func (r *Registry) StepsFor(ruleID, platform, locale string, vars TemplateVars) []RenderedStep {
	if r == nil {
		return nil
	}
	zh := locale == "zh-CN" || locale == "zh"
	var steps []RenderedStep
	order := 1
	for _, recipe := range r.Playbooks {
		if !recipeMatches(recipe, ruleID, platform) {
			continue
		}
		for _, rs := range recipe.Steps {
			st := renderRecipeStep(rs, order, zh, vars)
			if st.Payload == "" && st.Kind != "navigate" {
				order++
				continue
			}
			steps = append(steps, st)
			order++
		}
	}
	return steps
}

func recipeMatches(rec PlaybookRecipe, ruleID, platform string) bool {
	found := false
	for _, id := range rec.RuleIDs {
		if id == ruleID {
			found = true
			break
		}
	}
	if !found {
		return false
	}
	if rec.Platform == "" {
		return true
	}
	return strings.EqualFold(rec.Platform, platform)
}

func renderRecipeStep(rs RecipeStep, order int, zh bool, vars TemplateVars) RenderedStep {
	title, label, payload := rs.TitleEN, rs.LabelEN, rs.PayloadEN
	if zh {
		if rs.TitleZH != "" {
			title = rs.TitleZH
		}
		if rs.LabelZH != "" {
			label = rs.LabelZH
		}
		if rs.PayloadZH != "" {
			payload = rs.PayloadZH
		}
	}
	if rs.PayloadTemplate != "" {
		payload = rs.PayloadTemplate
	}
	vm := varsMap(vars)
	payload = applyVars(payload, vm)
	title = applyVars(title, vm)

	kind := rs.Kind
	if kind == "" {
		kind = "edit_prompt"
	}
	targetFile := ""
	target := "Agent system prompt"
	switch kind {
	case "edit_config":
		target = "OpenClaw config"
		targetFile = OpenClawConfigPath
	case "install_skill":
		target = "ClawHub skill"
	case "install_plugin":
		target = "ClawHub plugin"
	case "edit_prompt":
		targetFile = agentPromptPath(vars.AgentID)
	}

	risk := rs.RiskTier
	if risk == "" {
		risk = "low"
	}

	return RenderedStep{
		Order: order, Title: title, Label: label, RiskTier: risk,
		Kind: kind, Target: target, TargetFile: targetFile,
		Payload: payload, Explanation: title,
	}
}

func varsMap(v TemplateVars) map[string]string {
	return map[string]string{
		"skill_name":    v.SkillName,
		"skill_count":   fmt.Sprintf("%d", v.SkillCount),
		"skill_title":   v.SkillTitle,
		"skill_install":  v.SkillInstall,
		"plugin_title":   v.PluginTitle,
		"plugin_install": v.PluginInstall,
		"bloat_name":     v.BloatSpanName,
		"bloat_kind":    v.BloatSpanKind,
		"bloat_tokens":  fmt.Sprintf("%d", v.BloatSpanTokens),
		"bloat_pct":     fmt.Sprintf("%.0f", v.BloatSpanSharePct),
		"tool_name":     v.TopRepeatedTool,
	}
}

func applyVars(s string, vars map[string]string) string {
	out := s
	for k, v := range vars {
		out = strings.ReplaceAll(out, "{{"+k+"}}", v)
	}
	return out
}

func agentPromptPath(agentID string) string {
	id := strings.TrimSpace(agentID)
	if id == "" {
		id = "main"
	}
	return strings.Replace(openClawPromptPath, "<agentId>", id, 1)
}

// MatchPlugins scores fallback plugin catalog against trace text.
func (r *Registry) MatchPlugins(traceText string, installed map[string]bool) []PluginMatch {
	if r == nil {
		return nil
	}
	text := strings.ToLower(traceText)
	var out []PluginMatch
	for _, pl := range r.Plugins {
		nameKey := strings.ToLower(strings.TrimSpace(pl.Name))
		if installed != nil && installed[nameKey] {
			continue
		}
		score := 0
		for _, tr := range pl.Triggers {
			if tr == "" {
				continue
			}
			if strings.Contains(text, strings.ToLower(tr)) {
				score++
			}
		}
		if score > 0 {
			out = append(out, PluginMatch{Entry: pl, Score: score})
		}
	}
	return out
}

// BestPluginMatch returns the highest-scoring plugin not already installed.
func (r *Registry) BestPluginMatch(traceText string, installed map[string]bool) *PluginEntry {
	matches := r.MatchPlugins(traceText, installed)
	if len(matches) == 0 {
		return nil
	}
	best := matches[0]
	for _, m := range matches[1:] {
		if m.Score > best.Score {
			best = m
		}
	}
	entry := best.Entry
	return &entry
}

// SkillBySlug finds a catalog entry by slug.
func (r *Registry) SkillBySlug(slug string) *SkillEntry {
	if r == nil {
		return nil
	}
	for i := range r.Skills {
		if r.Skills[i].Slug == slug {
			return &r.Skills[i]
		}
	}
	return nil
}
