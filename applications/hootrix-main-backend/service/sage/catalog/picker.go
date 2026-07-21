package catalog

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
)

type picker struct {
	cfg  cfg.Config
	http *http.Client
}

func newPicker(c cfg.Config) *picker {
	return &picker{cfg: c, http: &http.Client{Timeout: 5 * time.Second}}
}

func (p *picker) pick(ctx context.Context, profileID, traceText string, kind Kind, candidates []Candidate) (*Candidate, PickOutput, error) {
	if len(candidates) == 0 {
		return nil, PickOutput{}, fmt.Errorf("no candidates")
	}
	if len(candidates) == 1 {
		return &candidates[0], PickOutput{PickIndex: 0, Confidence: 0.72, Rationale: "single candidate"}, nil
	}
	if p == nil || !p.cfg.LLMEnabled() {
		best := bestScored(candidates)
		return &best, PickOutput{PickIndex: 0, Confidence: confidenceFromScore(best.Score), Rationale: "top clawhub score"}, nil
	}

	payload, _ := json.Marshal(map[string]any{
		"kind":       kind,
		"trace_text": traceText,
		"candidates": candidates,
	})
	sys := `You pick the best ClawHub catalog item for an agent trace task.
Respond with JSON only: {"pick_index":0,"confidence":0.0-1.0,"rationale":"..."}
pick_index is 0-based into candidates. Use confidence < 0.5 when none fit well.`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	raw, err := p.complete(ctx, profileID, []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": string(payload)},
	}, 256, 0)
	if err != nil {
		best := bestScored(candidates)
		return &best, PickOutput{PickIndex: 0, Confidence: confidenceFromScore(best.Score), Rationale: "llm timeout; top clawhub score"}, nil
	}

	var out PickOutput
	if json.Unmarshal([]byte(extractJSON(raw)), &out) != nil {
		best := bestScored(candidates)
		return &best, PickOutput{PickIndex: 0, Confidence: confidenceFromScore(best.Score), Rationale: "llm parse failed"}, nil
	}
	if out.PickIndex < 0 || out.PickIndex >= len(candidates) {
		best := bestScored(candidates)
		return &best, PickOutput{PickIndex: 0, Confidence: confidenceFromScore(best.Score), Rationale: "invalid pick_index"}, nil
	}
	if out.Confidence <= 0 {
		out.Confidence = confidenceFromScore(candidates[out.PickIndex].Score)
	}
	return &candidates[out.PickIndex], out, nil
}

func (p *picker) complete(ctx context.Context, profileID string, messages []map[string]string, maxTokens int, temperature float64) (string, error) {
	chain, err := p.cfg.ProfileChain(profileID)
	if err != nil || len(chain) == 0 {
		chain, err = p.cfg.ProfileChain(p.cfg.LLMDefaultID)
	}
	if err != nil || len(chain) == 0 {
		if !p.cfg.LLMEnabled() {
			return "", fmt.Errorf("llm not configured")
		}
		chain = []cfg.LLMProfile{{ID: "default", BaseURL: p.cfg.LLMBaseURL, APIKey: p.cfg.LLMAPIKey, Model: p.cfg.LLMModel}}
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
			reqBody["max_tokens"] = profile.EffectiveMaxTokens(p.cfg.LLMMaxTokens)
		}
		raw, err := p.post(ctx, profile, reqBody)
		if err == nil {
			return raw, nil
		}
		lastErr = err
	}
	return "", lastErr
}

func (p *picker) post(ctx context.Context, profile cfg.LLMProfile, body map[string]any) (string, error) {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, profile.BaseURL+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+profile.APIKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := p.http.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		return "", fmt.Errorf("llm status %d: %s", res.StatusCode, string(data))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("empty llm response")
	}
	return parsed.Choices[0].Message.Content, nil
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
