package actions

import (
	"context"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"

	"hootrix-main-backend/model"
	"hootrix-main-backend/service/sage/rules"
)

type Executor struct {
	db *gorm.DB
}

func NewExecutor(db *gorm.DB) *Executor {
	return &Executor{db: db}
}

type Result struct {
	Status     string         `json:"status"`
	ResultKind string         `json:"result_kind"`
	Payload    map[string]any `json:"payload,omitempty"`
}

func (e *Executor) Run(_ context.Context, rec *model.SageRecommendation, actionID string, _, _ uint64, _ string) (*Result, error) {
	var actions []rules.Action
	_ = json.Unmarshal([]byte(rec.ActionsJSON), &actions)
	var act *rules.Action
	for i := range actions {
		if actions[i].ActionID == actionID {
			act = &actions[i]
			break
		}
	}
	if act == nil {
		return nil, fmt.Errorf("unknown action_id")
	}

	switch act.Kind {
	case "copy_step_patch", "copy_text", "download_file", "navigate", "prefill_form", "prefill_policy":
		payload := act.Payload
		if payload == nil {
			payload = map[string]any{}
		}
		if act.Kind == "copy_step_patch" {
			if c, ok := payload["content"].(string); ok && c != "" {
				payload["copy_content"] = c
			}
		}
		return &Result{Status: "ok", ResultKind: act.Kind, Payload: payload}, nil
	case "async_job":
		return &Result{Status: "ok", ResultKind: "async_job", Payload: act.Payload}, nil
	default:
		return &Result{Status: "ok", ResultKind: act.Kind, Payload: act.Payload}, nil
	}
}
