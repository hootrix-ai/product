package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type ClawHubClient struct {
	baseURL string
	token   string
	http    *http.Client
}

func NewClawHubClient(baseURL, token string) *ClawHubClient {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = "https://clawhub.ai"
	}
	return &ClawHubClient{
		baseURL: baseURL,
		token:   strings.TrimSpace(token),
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *ClawHubClient) SearchSkills(ctx context.Context, query string, limit int) ([]Candidate, error) {
	if limit <= 0 {
		limit = 5
	}
	q := url.Values{}
	q.Set("q", query)
	q.Set("limit", strconv.Itoa(limit))
	return c.search(ctx, "/api/v1/search?"+q.Encode(), KindSkill)
}

func (c *ClawHubClient) SearchPackages(ctx context.Context, query string, limit int) ([]Candidate, error) {
	if limit <= 0 {
		limit = 5
	}
	q := url.Values{}
	q.Set("q", query)
	q.Set("family", "code-plugin")
	q.Set("limit", strconv.Itoa(limit))
	return c.search(ctx, "/api/v1/packages/search?"+q.Encode(), KindPlugin)
}

func (c *ClawHubClient) get(ctx context.Context, path string) ([]byte, error) {
	body, status, err := c.getStatus(ctx, path)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("clawhub status %d: %s", status, truncate(string(body), 200))
	}
	return body, nil
}

func (c *ClawHubClient) getStatus(ctx context.Context, path string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, 0, err
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return body, res.StatusCode, nil
}

func (c *ClawHubClient) search(ctx context.Context, path string, kind Kind) ([]Candidate, error) {
	body, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	return parseSearchResponse(body, kind)
}

func parseSearchResponse(body []byte, kind Kind) ([]Candidate, error) {
	var envelope struct {
		Results []json.RawMessage `json:"results"`
		Items   []json.RawMessage `json:"items"`
		Data    []json.RawMessage `json:"data"`
		Skills  []json.RawMessage `json:"skills"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return parseSearchLines(body, kind)
	}
	raw := envelope.Results
	if len(raw) == 0 {
		raw = envelope.Items
	}
	if len(raw) == 0 {
		raw = envelope.Data
	}
	if len(raw) == 0 {
		raw = envelope.Skills
	}
	if len(raw) == 0 {
		return nil, nil
	}
	out := make([]Candidate, 0, len(raw))
	for _, item := range raw {
		cand, ok := decodeCandidate(item, kind)
		if ok {
			out = append(out, cand)
		}
	}
	return out, nil
}

func decodeCandidate(raw json.RawMessage, kind Kind) (Candidate, bool) {
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return Candidate{}, false
	}
	if nested, ok := m["package"].(map[string]any); ok {
		if score := numField(m, "score", "relevance", "relevanceScore"); score > 0 {
			nested["score"] = score
		}
		m = nested
	}
	c := Candidate{
		Slug:        strField(m, "slug"),
		Owner:       OwnerFromMap(m),
		Name:        strField(m, "name", "packageName"),
		DisplayName: strField(m, "displayName", "display_name", "title", "name"),
		Summary:     strField(m, "summary", "description"),
		Score:       numField(m, "score", "relevance", "relevanceScore"),
	}
	if kind == KindSkill && c.Slug == "" {
		c.Slug = strField(m, "id")
	}
	if kind == KindPlugin && c.Name == "" {
		c.Name = joinPackageName(c.Owner, c.Slug)
	}
	if kind == KindPlugin && c.Owner == "" {
		c.Owner = strField(m, "ownerHandle", "owner_handle")
	}
	if kind == KindSkill && (c.Slug == "" || c.DisplayName == "") {
		return Candidate{}, false
	}
	if kind == KindPlugin && c.Name == "" {
		return Candidate{}, false
	}
	if c.Owner == "" && kind == KindSkill {
		c.Owner = "openclaw"
	}
	return c, true
}

func parseSearchLines(body []byte, kind Kind) ([]Candidate, error) {
	text := string(body)
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	var out []Candidate
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		c := Candidate{}
		if i := strings.Index(line, "@"); i >= 0 {
			part := strings.Fields(line[i:])[0]
			part = strings.TrimPrefix(part, "@")
			if j := strings.Index(part, "/"); j >= 0 {
				c.Owner = part[:j]
				if kind == KindSkill {
					c.Slug = strings.Trim(part[j+1:], ".,;")
				} else {
					c.Name = "@" + part
				}
			}
		}
		fields := strings.Fields(line)
		if len(fields) > 0 && c.Slug == "" && c.Name == "" {
			token := strings.Trim(fields[0], "@/")
			if kind == KindSkill {
				c.Slug = token
			} else if strings.HasPrefix(token, "@") {
				c.Name = token
			}
		}
		if c.DisplayName == "" && len(fields) > 1 {
			c.DisplayName = fields[1]
		}
		if kind == KindSkill && c.Slug != "" {
			if c.Owner == "" {
				c.Owner = "openclaw"
			}
			out = append(out, c)
		}
		if kind == KindPlugin && c.Name != "" {
			out = append(out, c)
		}
	}
	return out, nil
}

func strField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func numField(m map[string]any, keys ...string) float64 {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			switch n := v.(type) {
			case float64:
				return n
			case int:
				return float64(n)
			case json.Number:
				f, _ := n.Float64()
				return f
			}
		}
	}
	return 0
}

func joinPackageName(owner, slug string) string {
	owner = strings.TrimPrefix(strings.TrimSpace(owner), "@")
	slug = strings.TrimSpace(slug)
	if owner == "" || slug == "" {
		return ""
	}
	return "@" + owner + "/" + slug
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
