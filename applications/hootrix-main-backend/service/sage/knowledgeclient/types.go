package knowledgeclient

// JSON DTOs mirroring hootrix-knowledge HTTP API responses.

type Source string

const (
	SourceOpenClawDocs   Source = "openclaw_docs"
	SourceClawHubSkills  Source = "clawhub_skills"
	SourceClawHubPlugins Source = "clawhub_plugins"
)

type Chunk struct {
	ID      string `json:"id"`
	Source  Source `json:"source"`
	URL     string `json:"url"`
	Title   string `json:"title"`
	Text    string `json:"text"`
	Owner   string `json:"owner,omitempty"`
	Slug    string `json:"slug,omitempty"`
	Section string `json:"section,omitempty"`
}

type Hit struct {
	Chunk Chunk   `json:"chunk"`
	Score float64 `json:"score"`
}

type Citation struct {
	ID      string `json:"id"`
	Source  Source `json:"source"`
	URL     string `json:"url"`
	Title   string `json:"title"`
	Snippet string `json:"snippet,omitempty"`
	Brand   string `json:"brand"`
	Owner   string `json:"owner,omitempty"`
	Slug    string `json:"slug,omitempty"`
}

type RetrieveResult struct {
	Hits         []Hit      `json:"hits"`
	ContextBlock string     `json:"context_block"`
	Citations    []Citation `json:"citations"`
}

type SearchSkillsResult struct {
	Results   []SkillSearchRow `json:"results"`
	Citations []Citation       `json:"citations"`
}

type SearchPluginsResult struct {
	Results   []PluginSearchRow `json:"results"`
	Citations []Citation        `json:"citations"`
}

type SkillSearchRow struct {
	Slug    string  `json:"slug"`
	Owner   string  `json:"owner"`
	Title   string  `json:"title"`
	URL     string  `json:"url"`
	Summary string  `json:"summary"`
	Install string  `json:"install,omitempty"`
	Score   float64 `json:"score"`
	Source  string  `json:"source"`
}

type PluginSearchRow struct {
	Name    string  `json:"name"`
	Owner   string  `json:"owner"`
	Slug    string  `json:"slug"`
	Title   string  `json:"title"`
	URL     string  `json:"url"`
	Summary string  `json:"summary"`
	Install string  `json:"install,omitempty"`
	Score   float64 `json:"score"`
	Source  string  `json:"source"`
}
