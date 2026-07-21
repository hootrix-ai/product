package siteretention

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/mainsite"
)

const internalTokenHeader = "X-Hootrix-Internal-Token"

type collectorEffectivePayload struct {
	EffectiveTraceRetentionDays int `json:"effective_trace_retention_days"`
}

// EffectiveRetentionDaysForOwner returns effective retention days from trace-collector.
func EffectiveRetentionDaysForOwner(ctx context.Context, ownerPublicID string) (int, error) {
	ownerPublicID = strings.TrimSpace(ownerPublicID)
	if ownerPublicID == "" {
		return PolicyFromConfig().DefaultDays, nil
	}
	base := collectorInternalBaseURL()
	if base == "" {
		return PolicyFromConfig().DefaultDays, fmt.Errorf("collector base URL not configured")
	}
	u, err := url.Parse(strings.TrimRight(base, "/") + "/v1/internal/retention/effective")
	if err != nil {
		return 0, err
	}
	q := u.Query()
	q.Set("owner_user_id", ownerPublicID)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, err
	}
	if tok := collectorInternalToken(); tok != "" {
		req.Header.Set(internalTokenHeader, tok)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("collector retention API: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var envelope struct {
		Result collectorEffectivePayload `json:"result"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return 0, err
	}
	if envelope.Result.EffectiveTraceRetentionDays > 0 {
		return envelope.Result.EffectiveTraceRetentionDays, nil
	}
	return PolicyFromConfig().DefaultDays, nil
}

func collectorInternalBaseURL() string {
	if v := strings.TrimSpace(os.Getenv("COLLECTOR_INTERNAL_BASE_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	if v := strings.TrimSpace(os.Getenv("SAGE_COLLECTOR_BASE_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	if v := strings.TrimSpace(config.GetString("app.MainSite.TraceCollectorPublicURL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return strings.TrimRight(mainsite.TraceCollectorPublicURL(), "/")
}

func collectorInternalToken() string {
	if v := strings.TrimSpace(os.Getenv("COLLECTOR_INTERNAL_TOKEN")); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("SAGE_COLLECTOR_INTERNAL_TOKEN")); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("MAIN_API_INTERNAL_TOKEN")); v != "" {
		return v
	}
	return strings.TrimSpace(config.GetString("app.MainSite.InternalToken"))
}
