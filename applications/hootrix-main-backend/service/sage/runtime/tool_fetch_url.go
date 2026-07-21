package runtime

import (
	"context"
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/webfetch"
)

func messageContainsHTTPURL(msg string) bool {
	lower := strings.ToLower(msg)
	return strings.Contains(lower, "http://") || strings.Contains(lower, "https://")
}

func (a *Agent) toolExecFetchURL(ctx context.Context, chatCtx ChatContext, meta *StreamMeta, onEvent func(string, any) error, args map[string]any) toolOutcome {
	rawURL := strArg(args, "url", "")
	if rawURL == "" {
		return toolOutcome{Err: fmt.Errorf("url required")}
	}
	focus := strArg(args, "focus", "")
	if focus == "" {
		focus = strArg(args, "prompt", "")
	}

	stepID := "fetch_url"
	_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "running", "tool")

	res, err := webfetch.Fetch(ctx, rawURL)
	if err != nil {
		_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "failed", "tool")
		return toolOutcome{Err: err}
	}
	text := webfetch.FormatForLLM(res, focus)
	out := map[string]any{
		"url":          res.URL,
		"final_url":    res.FinalURL,
		"status_code":  res.StatusCode,
		"content_type": res.ContentType,
		"title":        res.Title,
		"truncated":    res.Truncated,
		"text":         text,
	}
	_ = emitStep(onEvent, meta, stepID, stepLabel(chatCtx.Locale, stepID), "done", "tool")
	_ = emitToolResult(onEvent, meta, stepID, "fetch_url", "path_query", map[string]any{"text": text})
	return toolOutcome{Result: out, Render: "path_query", StepID: stepID}
}
