package knowledgeclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"hootrix-main-backend/service/sage/cfg"
)

const apiPrefix = "/api/v1/internal/knowledge"

// Client calls hootrix-knowledge REST APIs for Sage retrieval tools.
type Client interface {
	Enabled() bool
	Search(ctx context.Context, profileID, query, sources string, topK int) ([]Hit, error)
	Retrieve(ctx context.Context, profileID, message string, topK int) (RetrieveResult, error)
	SearchSkills(ctx context.Context, profileID, query string, limit int) (SearchSkillsResult, error)
	SearchPlugins(ctx context.Context, profileID, query string, limit int) (SearchPluginsResult, error)
}

type disabledClient struct{}

func (disabledClient) Enabled() bool { return false }

func (disabledClient) Search(context.Context, string, string, string, int) ([]Hit, error) {
	return nil, nil
}

func (disabledClient) Retrieve(context.Context, string, string, int) (RetrieveResult, error) {
	return RetrieveResult{}, nil
}

func (disabledClient) SearchSkills(context.Context, string, string, int) (SearchSkillsResult, error) {
	return SearchSkillsResult{}, fmt.Errorf("knowledge service not configured")
}

func (disabledClient) SearchPlugins(context.Context, string, string, int) (SearchPluginsResult, error) {
	return SearchPluginsResult{}, fmt.Errorf("knowledge service not configured")
}

// New returns a Client when SAGE_KNOWLEDGE_BASE_URL is configured.
func New(c cfg.Config) Client {
	if !c.KnowledgeServiceEnabled() {
		return disabledClient{}
	}
	return &httpClient{
		baseURL: strings.TrimRight(c.KnowledgeBaseURL, "/"),
		token:   c.KnowledgeInternalToken,
		http:    &http.Client{Timeout: 45 * time.Second},
	}
}

type httpClient struct {
	baseURL string
	token   string
	http    *http.Client
}

func (c *httpClient) Enabled() bool {
	return c != nil && c.baseURL != ""
}

func (c *httpClient) Search(ctx context.Context, profileID, query, sources string, topK int) ([]Hit, error) {
	body := map[string]any{
		"query":      query,
		"limit":      topK,
		"profile_id": profileID,
		"format":     "hits",
	}
	if strings.TrimSpace(sources) != "" && !strings.EqualFold(strings.TrimSpace(sources), "all") {
		body["sources"] = sources
	}
	var parsed struct {
		Hits []Hit `json:"hits"`
	}
	if err := c.postJSON(ctx, apiPrefix+"/search", body, &parsed); err != nil {
		return nil, err
	}
	return parsed.Hits, nil
}

func (c *httpClient) Retrieve(ctx context.Context, profileID, message string, topK int) (RetrieveResult, error) {
	var parsed RetrieveResult
	err := c.postJSON(ctx, apiPrefix+"/retrieve", map[string]any{
		"message":    message,
		"limit":      topK,
		"profile_id": profileID,
	}, &parsed)
	if err != nil {
		return RetrieveResult{}, err
	}
	return parsed, nil
}

func (c *httpClient) SearchSkills(ctx context.Context, profileID, query string, limit int) (SearchSkillsResult, error) {
	var parsed SearchSkillsResult
	err := c.postJSON(ctx, apiPrefix+"/search", map[string]any{
		"query":      query,
		"limit":      limit,
		"profile_id": profileID,
		"sources":    "skills",
		"format":     "discovery",
	}, &parsed)
	if err != nil {
		return SearchSkillsResult{}, err
	}
	return parsed, nil
}

func (c *httpClient) SearchPlugins(ctx context.Context, profileID, query string, limit int) (SearchPluginsResult, error) {
	var parsed SearchPluginsResult
	err := c.postJSON(ctx, apiPrefix+"/search", map[string]any{
		"query":      query,
		"limit":      limit,
		"profile_id": profileID,
		"sources":    "plugins",
		"format":     "discovery",
	}, &parsed)
	if err != nil {
		return SearchPluginsResult{}, err
	}
	return parsed, nil
}

func (c *httpClient) postJSON(ctx context.Context, path string, body map[string]any, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, strings.NewReader(string(b)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	c.setAuth(req)
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode == http.StatusServiceUnavailable {
		return fmt.Errorf("knowledge index not available")
	}
	if res.StatusCode >= 400 {
		return apiError(path, res.StatusCode, data)
	}
	if out == nil {
		return nil
	}
	return unmarshalKnowledgeBody(data, out)
}

// unmarshalKnowledgeBody decodes `{ code, result, request_id }` or raw JSON payloads.
func unmarshalKnowledgeBody(body []byte, dest any) error {
	var envelope struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Result  json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return err
	}
	if len(envelope.Result) == 0 {
		return json.Unmarshal(body, dest)
	}
	if envelope.Code >= 400 {
		msg := strings.TrimSpace(envelope.Message)
		if msg == "" {
			msg = string(envelope.Result)
		}
		return fmt.Errorf("knowledge error %d: %s", envelope.Code, msg)
	}
	return json.Unmarshal(envelope.Result, dest)
}

func (c *httpClient) setAuth(req *http.Request) {
	if c.token != "" {
		req.Header.Set("X-Hootrix-Internal-Token", c.token)
	}
}

func apiError(path string, status int, data []byte) error {
	var envelope struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &envelope); err == nil && envelope.Error.Message != "" {
		return fmt.Errorf("knowledge %s status %d: %s", path, status, envelope.Error.Message)
	}
	return fmt.Errorf("knowledge %s status %d: %s", path, status, truncateAPIErr(string(data)))
}

func truncateAPIErr(s string) string {
	if len(s) <= 200 {
		return s
	}
	return s[:200] + "…"
}
