package runtime

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"hootrix-main-backend/service/sage/llm"
	"hootrix-main-backend/service/sage/sanitize"
)

var (
	pseudoToolCallBlockRE = regexp.MustCompile(`(?is)<FunctionCall>.*?</FunctionCall>`)
	pseudoToolNameRE      = regexp.MustCompile(`(?i)tool_name:\s*([a-z0-9_]+)`)
	pseudoParamURLRE      = regexp.MustCompile(`(?i)<param\s+name=["']url["']\s*>([^<]+)</param>`)
	pseudoParamFocusRE    = regexp.MustCompile(`(?i)<param\s+name=["'](?:focus|prompt)["']\s*>([^<]+)</param>`)
)

// SanitizeAssistantAnswer strips model-emitted pseudo tool call markup from user-visible text.
func SanitizeAssistantAnswer(text string) string {
	return sanitize.Answer(text)
}

func sanitizeAssistantAnswer(text string) string {
	return stripInvalidActionPlanBlocks(sanitize.Answer(text))
}

func sanitizeAssistantAnswerRaw(text string) string {
	return sanitize.AnswerRaw(text)
}

func sanitizeAssistantAnswerDelta(delta string) string {
	return sanitize.Delta(delta)
}

func containsPseudoToolCallText(text string) bool {
	return sanitize.ContainsPseudoToolMarkup(text)
}

func needsAnswerRepublish(raw, sanitized string) bool {
	return sanitize.NeedsRepublish(raw, sanitized)
}

func republishSanitizedAnswer(onEvent func(string, any) error, sanitized string) error {
	sanitized = strings.TrimSpace(sanitize.Answer(sanitized))
	if sanitized == "" || onEvent == nil {
		return nil
	}
	if err := onEvent("text_reset", map[string]any{}); err != nil {
		return err
	}
	return emitAnswerDeltas(onEvent, sanitized)
}

// syncStreamedFinalAnswer ensures the client sees the sanitized final answer after LLM streaming.
func syncStreamedFinalAnswer(onEvent func(string, any) error, state *streamRoundState, raw, final string) error {
	final = strings.TrimSpace(sanitize.Answer(final))
	rawSan := strings.TrimSpace(sanitize.Answer(raw))
	if state != nil {
		// llmStream emits via answerTracker and does not flip answerLiveOnClient on roundState
		// (e.g. ensureReportFinalAnswer after discardAnswerBuffer). Reconcile against raw stream text.
		if !state.answerLiveOnClient && rawSan != "" {
			if sanitize.NeedsRepublish(raw, final) {
				if err := republishSanitizedAnswer(onEvent, final); err != nil {
					return err
				}
			} else if err := publishAnswerToClient(onEvent, rawSan, final); err != nil {
				return err
			}
			state.answerLiveOnClient = final != ""
			state.answerBuffer.Reset()
			if final != "" {
				state.answerBuffer.WriteString(final)
			}
			return nil
		}
		return syncClientAnswer(onEvent, state, final)
	}
	if sanitize.NeedsRepublish(raw, final) {
		return republishSanitizedAnswer(onEvent, final)
	}
	if final != rawSan {
		return publishAnswerToClient(onEvent, rawSan, final)
	}
	if final != "" && rawSan == "" {
		return emitAnswerDeltas(onEvent, final)
	}
	return nil
}

type pseudoFetchRequest struct {
	URL   string
	Focus string
}

// parsePseudoFetchURL extracts fetch_url / fetch intent from model text tool syntax.
func parsePseudoFetchURL(text string) (pseudoFetchRequest, bool) {
	blocks := pseudoToolCallBlockRE.FindAllString(text, -1)
	if len(blocks) == 0 && !containsPseudoToolCallText(text) {
		return pseudoFetchRequest{}, false
	}
	if len(blocks) == 0 {
		blocks = []string{text}
	}
	for _, block := range blocks {
		nameMatch := pseudoToolNameRE.FindStringSubmatch(block)
		if len(nameMatch) < 2 {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(nameMatch[1]))
		if name != "fetch_url" && name != "fetch" {
			continue
		}
		urlMatch := pseudoParamURLRE.FindStringSubmatch(block)
		if len(urlMatch) < 2 {
			continue
		}
		req := pseudoFetchRequest{URL: strings.TrimSpace(urlMatch[1])}
		if focusMatch := pseudoParamFocusRE.FindStringSubmatch(block); len(focusMatch) >= 2 {
			req.Focus = strings.TrimSpace(focusMatch[1])
		}
		if req.URL != "" {
			return req, true
		}
	}
	return pseudoFetchRequest{}, false
}

func pseudoFetchToolCall(round int, req pseudoFetchRequest) llm.ToolCall {
	args := map[string]any{"url": req.URL}
	if req.Focus != "" {
		args["focus"] = req.Focus
	}
	b, _ := json.Marshal(args)
	return llm.ToolCall{
		ID:        fmt.Sprintf("pseudo-fetch-%d", round+1),
		Name:      "fetch_url",
		Arguments: string(b),
	}
}
