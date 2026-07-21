package sitecredit

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// LedgerConsumptionDetail exposes meter-specific usage for consumption rows.
type LedgerConsumptionDetail struct {
	MeterSlug      string  `json:"meter_slug,omitempty"`
	Quantity       float64 `json:"quantity,omitempty"`
	Model          string  `json:"model,omitempty"`
	ProfileID      string  `json:"profile_id,omitempty"`
	InputTokens    int     `json:"input_tokens,omitempty"`
	OutputTokens   int     `json:"output_tokens,omitempty"`
	JobID          string  `json:"job_id,omitempty"`
	ConversationID string  `json:"conversation_id,omitempty"`
	TraceID        string  `json:"trace_id,omitempty"`
	Workspace      string  `json:"workspace,omitempty"`
	AttachmentID   string  `json:"attachment_id,omitempty"`
	FileSize       int     `json:"file_size,omitempty"`
}

func consumptionDetailFromMetadata(metaJSON string) *LedgerConsumptionDetail {
	metaJSON = strings.TrimSpace(metaJSON)
	if metaJSON == "" {
		return nil
	}
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(metaJSON), &raw); err != nil {
		return nil
	}
	slug := strings.TrimSpace(metaString(raw, "meter_slug"))
	if slug == "" {
		return nil
	}
	d := &LedgerConsumptionDetail{
		MeterSlug:      slug,
		Quantity:       metaFloat(raw, "quantity"),
		Model:          metaString(raw, "model"),
		ProfileID:      metaString(raw, "profile_id"),
		InputTokens:    metaInt(raw, "input_tokens"),
		OutputTokens:   metaInt(raw, "output_tokens"),
		JobID:          metaString(raw, "job_id"),
		ConversationID: metaString(raw, "conversation_id"),
		TraceID:        metaString(raw, "trace_id"),
		Workspace:      metaString(raw, "workspace"),
		AttachmentID:   metaString(raw, "attachment_id"),
		FileSize:       metaInt(raw, "file_size"),
	}
	return d
}

func metaString(m map[string]interface{}, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

func metaFloat(m map[string]interface{}, key string) float64 {
	v, ok := m[key]
	if !ok || v == nil {
		return 0
	}
	switch t := v.(type) {
	case float64:
		return t
	case int:
		return float64(t)
	case int64:
		return float64(t)
	case json.Number:
		f, _ := t.Float64()
		return f
	default:
		return 0
	}
}

func metaInt(m map[string]interface{}, key string) int {
	f := metaFloat(m, key)
	if f <= 0 {
		return 0
	}
	return int(math.Round(f))
}
