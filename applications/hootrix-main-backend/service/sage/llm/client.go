package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"hootrix-main-backend/service/sage/cfg"
	"hootrix-main-backend/service/sage/feature"
	"hootrix-main-backend/service/sage/rules"
)

type Client struct {
	cfg  cfg.Config
	http *http.Client
}

func NewClient(cfg cfg.Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: 120 * time.Second}}
}

// Cfg returns the client configuration.
func (c *Client) Cfg() cfg.Config {
	if c == nil {
		return cfg.Config{}
	}
	return c.cfg
}

// Complete runs a non-streaming chat completion using the profile chain.
func (c *Client) Complete(ctx context.Context, profileID string, messages []map[string]string, maxTokens int, temperature float64) (string, UsageMeta, error) {
	chain, err := c.cfg.ProfileChain(profileID)
	if err != nil || len(chain) == 0 {
		chain, err = c.cfg.ProfileChain(c.cfg.LLMDefaultID)
	}
	if err != nil || len(chain) == 0 {
		if !c.cfg.LLMEnabled() {
			return "", UsageMeta{}, fmt.Errorf("llm not configured")
		}
		chain = []cfg.LLMProfile{{ID: "default", BaseURL: c.cfg.LLMBaseURL, APIKey: c.cfg.LLMAPIKey, Model: c.cfg.LLMModel}}
	}
	reqBody := map[string]any{
		"messages":    messages,
		"temperature": temperature,
	}
	if maxTokens > 0 {
		reqBody["max_tokens"] = maxTokens
	}
	var lastErr error
	for _, profile := range chain {
		if !profile.Enabled() {
			continue
		}
		reqBody["model"] = profile.Model
		if _, ok := reqBody["max_tokens"]; !ok {
			reqBody["max_tokens"] = profile.EffectiveMaxTokens(c.cfg.LLMMaxTokens)
		}
		raw, usage, err := c.post(ctx, profile, reqBody)
		if err == nil {
			return raw, usage, nil
		}
		lastErr = err
	}
	return "", UsageMeta{}, lastErr
}

type AnalysisOutput struct {
	Issues          []map[string]any           `json:"issues"`
	Recommendations []EnrichedRecommendation `json:"recommendations"`
	SafetyFlags     []string                   `json:"safety_flags"`
}

type EnrichedRecommendation struct {
	Type          string                `json:"type"`
	Pillar        string                `json:"pillar"`
	Category      string                `json:"category"`
	Title         string                `json:"title"`
	Rationale     string                `json:"rationale"`
	Confidence    float64               `json:"confidence"`
	EvidenceRefs  []rules.EvidenceRef   `json:"evidence_refs"`
	MetricsBefore map[string]any        `json:"metrics_before"`
	EstAfter      map[string]any        `json:"estimated_metrics_after"`
	Actions       []rules.Action        `json:"actions"`
	// Playbook enrichment (merged into template report)
	ProblemHeadline    string     `json:"problem_headline,omitempty"`
	RootCause          string     `json:"root_cause,omitempty"`
	Symptoms           []string   `json:"symptoms,omitempty"`
	StrategySummary    string     `json:"strategy_summary,omitempty"`
	StrategyDirections []string   `json:"strategy_directions,omitempty"`
	StepNotes          []StepNote `json:"step_notes,omitempty"`
}

// StepNote LLM refinement for a playbook step (matches playbook.StepNote JSON).
type StepNote struct {
	Order       int    `json:"order"`
	Description string `json:"description,omitempty"`
	After       string `json:"after,omitempty"`
}

func (c *Client) Analyze(ctx context.Context, profileRef string, snap feature.Snapshot, card feature.TraceCard, pre []rules.PreRecommendation, draftPlaybooks map[string]any, locale string) (*AnalysisOutput, string, UsageMeta, error) {
	chain, err := c.cfg.ProfileChainForJob(profileRef)
	if err != nil || len(chain) == 0 || !chain[0].Enabled() {
		return degrade(pre), "", UsageMeta{}, nil
	}
	sys := systemPrompt(locale)
	if draftPlaybooks == nil {
		draftPlaybooks = map[string]any{}
		for _, p := range pre {
			draftPlaybooks[p.RuleID] = map[string]any{
				"rule_id": p.RuleID, "type": p.Type, "title": p.Title, "rationale": p.Rationale,
			}
		}
	}
	userPayload, _ := json.Marshal(map[string]any{
		"trace_card":          card,
		"feature_snapshot":    snap,
		"pre_recommendations": pre,
		"draft_playbooks":     draftPlaybooks,
		"locale":              locale,
	})
	reqBody := map[string]any{
		"messages": []map[string]string{
			{"role": "system", "content": sys},
			{"role": "user", "content": string(userPayload)},
		},
		"response_format": map[string]any{"type": "json_object"},
		"temperature":     0.2,
	}

	var lastErr error
	for _, profile := range chain {
		if !profile.Enabled() {
			continue
		}
		reqBody["model"] = profile.Model
		reqBody["max_tokens"] = profile.EffectiveMaxTokens(c.cfg.LLMMaxTokens)
		raw, usage, err := c.post(ctx, profile, reqBody)
		if err != nil {
			lastErr = err
			continue
		}
		var out AnalysisOutput
		if err := json.Unmarshal([]byte(extractJSON(raw)), &out); err != nil {
			return mergeDegrade(pre, raw), raw, usage, nil
		}
		out = reconcile(pre, out)
		return &out, raw, usage, nil
	}
	return degrade(pre), "", UsageMeta{}, lastErr
}

func (c *Client) StreamChat(ctx context.Context, profileID string, messages []map[string]string, handlers StreamHandlers) (string, UsageMeta, error) {
	chain, err := c.cfg.ProfileChain(profileID)
	if err != nil || len(chain) == 0 {
		reply := "LLM 未配置。请设置 SAGE_LLM_PROFILES 或 SAGE_LLM_BASE_URL 与 SAGE_LLM_API_KEY。"
		if handlers.OnContent != nil {
			_ = handlers.OnContent(reply)
		}
		return reply, UsageMeta{}, nil
	}

	reqBody := map[string]any{
		"messages":       messages,
		"stream":         true,
		"temperature":    0.3,
		"stream_options": map[string]any{"include_usage": true},
	}

	var lastErr error
	for _, profile := range chain {
		if !profile.Enabled() {
			continue
		}
		reqBody["model"] = profile.Model
		reqBody["max_tokens"] = profile.EffectiveMaxTokens(c.cfg.LLMMaxTokens)

		var full strings.Builder
		usage, err := c.postStream(ctx, profile, reqBody, func(delta, reasoning string) error {
			if reasoning != "" && handlers.OnReasoning != nil {
				if err := handlers.OnReasoning(reasoning); err != nil {
					return err
				}
			}
			if delta != "" && handlers.OnContent != nil {
				full.WriteString(delta)
				return handlers.OnContent(delta)
			}
			return nil
		})
		if err == nil {
			return full.String(), usage, nil
		}
		lastErr = err
		if full.Len() > 0 {
			return full.String(), usage, err
		}
	}
	if lastErr == nil {
		reply := "LLM 未配置。请设置 SAGE_LLM_PROFILES 或 SAGE_LLM_BASE_URL 与 SAGE_LLM_API_KEY。"
		if handlers.OnContent != nil {
			_ = handlers.OnContent(reply)
		}
		return reply, UsageMeta{}, nil
	}
	failMsg := fmt.Sprintf("LLM 调用失败：%v", lastErr)
	if handlers.OnContent != nil {
		_ = handlers.OnContent(failMsg)
	}
	return failMsg, UsageMeta{}, nil
}

func (c *Client) post(ctx context.Context, profile cfg.LLMProfile, body map[string]any) (string, UsageMeta, error) {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, profile.BaseURL+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return "", UsageMeta{}, err
	}
	req.Header.Set("Authorization", "Bearer "+profile.APIKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return "", UsageMeta{}, err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		return "", UsageMeta{}, fmt.Errorf("llm status %d (profile %q): %s", res.StatusCode, profile.ID, string(data))
	}
	var parsed struct {
		Model   string `json:"model"`
		Usage   openAIUsage
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", UsageMeta{}, err
	}
	if len(parsed.Choices) == 0 {
		return "", UsageMeta{}, fmt.Errorf("empty llm response (profile %q)", profile.ID)
	}
	model := parsed.Model
	if model == "" {
		model = profile.Model
	}
	prompt, completion, reasoning := usageFromOpenAI(parsed.Usage)
	return parsed.Choices[0].Message.Content, UsageMeta{
		Model: model, ProfileID: profile.ID,
		PromptTokens: prompt, CompletionTokens: completion, ReasoningTokens: reasoning,
	}, nil
}

func (c *Client) postStream(ctx context.Context, profile cfg.LLMProfile, body map[string]any, onDelta func(contentDelta, reasoningDelta string) error) (UsageMeta, error) {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, profile.BaseURL+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return UsageMeta{}, err
	}
	req.Header.Set("Authorization", "Bearer "+profile.APIKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return UsageMeta{}, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		data, _ := io.ReadAll(res.Body)
		return UsageMeta{}, fmt.Errorf("llm status %d (profile %q): %s", res.StatusCode, profile.ID, string(data))
	}
	usage := UsageMeta{Model: profile.Model, ProfileID: profile.ID}
	buf := make([]byte, 4096)
	rest := ""
	for {
		n, err := res.Body.Read(buf)
		if n > 0 {
			rest += string(buf[:n])
			for {
				idx := strings.Index(rest, "\n")
				if idx < 0 {
					break
				}
				line := strings.TrimSpace(rest[:idx])
				rest = rest[idx+1:]
				if !strings.HasPrefix(line, "data: ") {
					continue
				}
				payload := strings.TrimPrefix(line, "data: ")
				if payload == "[DONE]" {
					return usage, nil
				}
				var chunk struct {
					Model string `json:"model"`
					Usage openAIUsage
					Choices []struct {
						Delta struct {
							Content          string `json:"content"`
							ReasoningContent string `json:"reasoning_content"`
							Reasoning        string `json:"reasoning"`
						} `json:"delta"`
					} `json:"choices"`
				}
				if json.Unmarshal([]byte(payload), &chunk) == nil {
					if chunk.Model != "" {
						usage.Model = chunk.Model
					}
					if chunk.Usage.PromptTokens > 0 || chunk.Usage.CompletionTokens > 0 || chunk.Usage.TotalTokens > 0 {
						prompt, completion, reasoning := usageFromOpenAI(chunk.Usage)
						usage.PromptTokens = prompt
						usage.CompletionTokens = completion
						usage.ReasoningTokens = reasoning
					}
					if len(chunk.Choices) > 0 {
						d := chunk.Choices[0].Delta
						reasoning := d.ReasoningContent
						if reasoning == "" {
							reasoning = d.Reasoning
						}
						if d.Content != "" || reasoning != "" {
							if err := onDelta(d.Content, reasoning); err != nil {
								return usage, err
							}
						}
					}
				}
			}
		}
		if err != nil {
			if err == io.EOF {
				return usage, nil
			}
			return usage, err
		}
	}
}

func systemPrompt(locale string) string {
	lang := "English"
	if locale == "zh-CN" {
		lang = "简体中文"
	}
	return fmt.Sprintf(`You are Sage, Hootrix's AI observability agent. Respond in %s JSON only.

Input: trace_card, feature_snapshot, pre_recommendations (rule engine), draft_playbooks.

Rules:
- Never invent L1 numbers; cite trace_card or feature_snapshot fields.
- Each issue MUST include a causal root_cause (1-2 sentences, not symptoms).
- Headline, symptoms, strategy_summary, and strategy_directions MUST use user/business language (cost, wait time, reliability, task progress).
- Do NOT put raw tool names (read, exec, bash), span names, loop_alerts, or task_complexity= in headline/symptoms/directions.
- Put L1 evidence (tool counts, span names) only in root_cause if needed for causality, never as the headline.
- strategy_directions MUST be prefixed by operator lever: "Config:", "Model:", "Prompt:", "Context:", "Memory:", "RAG:", "Tool:", "Session:", "Skill:", "Plugin:", "Security:", "Cost:", or "Ops:".
- strategy_summary MUST state the single best fix for the pinpointed root cause—not a list of generic alternatives.
- Order strategy_directions: first entry is the optimal fix; add alternates only when evidence supports multiple independent issues.
- Each strategy_direction MUST be a concrete operator action (which file to edit, which command to run, which config key to change)—NOT agent-behavior advice like "check system prompt" or "reduce thinking".
- Hootrix observability steps (compare workspace traces, prompt_tokens distributions, Sage/Hootrix metrics) belong in strategy_directions for ## Recommendations body only—never as pasteable OpenClaw/Hermes ActionPlan content.
- step_notes.after must be actionable prompt/config text for copy-paste, not placeholders; prefer draft_playbooks template patches when evidence matches a rule.
- Map symptoms to operator levers: context bloat→Context/Memory; duplicate calls→Tool/Session; model mismatch→Model/Config; task drift→Prompt; security flags→Security; high cost→Cost/Config; install/upgrade errors→Ops.

Output schema:
{"issues":[{"title":"","root_cause":"","severity":"","evidence_refs":[]}],"recommendations":[{"type":"","pillar":"","title":"","rationale":"","confidence":0,"problem_headline":"","root_cause":"","symptoms":[],"strategy_summary":"","strategy_directions":[],"step_notes":[{"order":1,"description":"","after":""}],"evidence_refs":[],"estimated_metrics_after":{}}],"safety_flags":[]}`, lang)
}

func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "{"); i >= 0 {
		if j := strings.LastIndex(s, "}"); j > i {
			return s[i : j+1]
		}
	}
	return s
}

func degrade(pre []rules.PreRecommendation) *AnalysisOutput {
	out := &AnalysisOutput{
		SafetyFlags:     []string{"llm_degraded"},
		Recommendations: []EnrichedRecommendation{},
	}
	for _, p := range pre {
		out.Recommendations = append(out.Recommendations, EnrichedRecommendation{
			Type: p.Type, Pillar: p.Pillar, Category: p.Category, Title: p.Title, Rationale: p.Rationale,
			Confidence: p.Confidence, EvidenceRefs: p.EvidenceRefs, MetricsBefore: p.MetricsBefore,
			EstAfter: p.EstAfter, Actions: p.Actions,
		})
	}
	return out
}

func mergeDegrade(pre []rules.PreRecommendation, raw string) *AnalysisOutput {
	out := degrade(pre)
	out.SafetyFlags = append(out.SafetyFlags, "llm_parse_failed")
	_ = raw
	return out
}

func reconcile(pre []rules.PreRecommendation, out AnalysisOutput) AnalysisOutput {
	if len(out.Recommendations) == 0 {
		return *degrade(pre)
	}
	for i := range out.Recommendations {
		r := &out.Recommendations[i]
		if len(r.Actions) == 0 {
			for _, p := range pre {
				if p.Type == r.Type {
					r.Actions = p.Actions
					break
				}
			}
		}
		if r.MetricsBefore == nil {
			for _, p := range pre {
				if p.Type == r.Type {
					r.MetricsBefore = p.MetricsBefore
					r.EstAfter = p.EstAfter
					break
				}
			}
		}
	}
	return out
}
