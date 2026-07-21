package runtime

import (
	"strings"

	"hootrix-main-backend/service/sage/sanitize"
)

// answerStreamTracker accumulates raw LLM text and emits sanitized diffs to the client.
type answerStreamTracker struct {
	raw         strings.Builder
	lastEmitted string
}

func (t *answerStreamTracker) appendRaw(delta string) {
	if delta == "" {
		return
	}
	t.raw.WriteString(delta)
}

func (t *answerStreamTracker) rawText() string {
	return t.raw.String()
}

func (t *answerStreamTracker) sanitized() string {
	return sanitize.AnswerRaw(t.rawText())
}

// emitDiff pushes only the newly visible sanitized suffix; resets when stripping shrinks content.
func (t *answerStreamTracker) emitDiff(onEvent func(string, any) error) error {
	if onEvent == nil {
		return nil
	}
	clean := t.sanitized()
	if clean == t.lastEmitted {
		return nil
	}
	var suffix string
	if t.lastEmitted != "" && strings.HasPrefix(clean, t.lastEmitted) {
		suffix = clean[len(t.lastEmitted):]
	} else {
		if t.lastEmitted != "" {
			if err := onEvent("text_reset", map[string]any{}); err != nil {
				return err
			}
		}
		suffix = clean
	}
	t.lastEmitted = clean
	if suffix == "" {
		return nil
	}
	return onEvent("text_delta", map[string]any{"delta": suffix})
}

func (t *answerStreamTracker) reset() {
	t.raw.Reset()
	t.lastEmitted = ""
}
