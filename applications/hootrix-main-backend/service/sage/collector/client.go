package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"hootrix-main-backend/service/sage/cfg"
)

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

func NewClient(cfg cfg.Config) *Client {
	if !cfg.CollectorEnabled() {
		return nil
	}
	return &Client{
		baseURL: cfg.CollectorBaseURL,
		token:   cfg.CollectorInternalTok,
		http:    newHTTPClient(cfg.CollectorBaseURL, cfg.CollectorInsecureTLS),
	}
}

func (c *Client) FeatureBundle(ctx context.Context, ownerUserID string, q url.Values) (*FeatureBundle, error) {
	var out FeatureBundle
	if err := c.getJSON(ctx, ownerUserID, "/v1/internal/sage/feature-bundle", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) TopTraces(ctx context.Context, ownerUserID string, q url.Values) (*TopTracesResponse, error) {
	var out TopTracesResponse
	if err := c.getJSON(ctx, ownerUserID, "/v1/internal/sage/top-traces", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) BehaviorDelta(ctx context.Context, ownerUserID string, q url.Values) (*BehaviorDeltaResponse, error) {
	var out BehaviorDeltaResponse
	if err := c.getJSON(ctx, ownerUserID, "/v1/internal/sage/behavior-delta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DailyCost(ctx context.Context, ownerUserID string, sinceMs, untilMs int64) (*DailyCostResponse, error) {
	q := url.Values{}
	if sinceMs > 0 {
		q.Set("since_ms", strconv.FormatInt(sinceMs, 10))
	}
	if untilMs > 0 {
		q.Set("until_ms", strconv.FormatInt(untilMs, 10))
	}
	var out DailyCostResponse
	if err := c.getJSON(ctx, ownerUserID, "/v1/internal/sage/daily-cost", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) FindTracesByMetadata(ctx context.Context, ownerUserID, key, value string, limit int) ([]TraceRow, error) {
	q := url.Values{}
	q.Set("metadata_key", key)
	q.Set("metadata_value", value)
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var out TopTracesResponse
	if err := c.getJSON(ctx, ownerUserID, "/v1/internal/sage/top-traces", q, &out); err != nil {
		return nil, err
	}
	return out.Rows, nil
}

func (c *Client) ResolveSpan(ctx context.Context, ownerUserID, spanID string) (*ResolveSpanResponse, error) {
	q := url.Values{}
	q.Set("span_id", strings.TrimSpace(spanID))
	var out ResolveSpanResponse
	if err := c.getJSON(ctx, ownerUserID, "/v1/internal/sage/resolve-span", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) getJSON(ctx context.Context, ownerUserID, path string, q url.Values, dest any) error {
	if c == nil {
		return fmt.Errorf("collector client not configured")
	}
	u := c.baseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	c.applyHeaders(req, ownerUserID)
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("collector %s status %d: %s", path, res.StatusCode, strings.TrimSpace(string(body)))
	}
	return unmarshalCollectorBody(body, dest)
}

// unmarshalCollectorBody decodes collector Go API responses ({ code, result }) or raw JSON.
func unmarshalCollectorBody(body []byte, dest any) error {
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
		return fmt.Errorf("collector error %d: %s", envelope.Code, msg)
	}
	return json.Unmarshal(envelope.Result, dest)
}

func (c *Client) applyHeaders(req *http.Request, ownerUserID string) {
	req.Header.Set("X-Hootrix-Internal-Token", c.token)
	req.Header.Set("X-Hootrix-Owner-User-Id", strings.TrimSpace(ownerUserID))
	req.Header.Set("Accept", "application/json")
}
