package pathev

import (
	"fmt"
	"strings"
	"unicode"
)

// RenderPath turns a path stack into a jq expression (e.g. .spans[0].name).
func RenderPath(stack []string) string {
	if len(stack) == 0 {
		return "."
	}
	return strings.Join(stack, "")
}

// FieldStep renders a dict-key segment.
func FieldStep(key string) string {
	if isBareIdentifier(key) {
		return "." + key
	}
	escaped := strings.ReplaceAll(key, `"`, `\"`)
	return `["` + escaped + `"]`
}

// IndexStep renders a list-index segment.
func IndexStep(index int) string {
	return fmt.Sprintf("[%d]", index)
}

func isBareIdentifier(text string) bool {
	if text == "" {
		return false
	}
	r := rune(text[0])
	if !unicode.IsLetter(r) && r != '_' {
		return false
	}
	for _, ch := range text[1:] {
		if !unicode.IsLetter(ch) && !unicode.IsDigit(ch) && ch != '_' {
			return false
		}
	}
	return true
}

// AnchoredValue is a path expression result with its location in the entity.
type AnchoredValue struct {
	Path  string
	Value any
}

// EvaluateAnchored runs a path expression and returns each result with its jq path.
// Search narrowing supports field access, index, and [] iteration only.
func EvaluateAnchored(expression string, root any) ([]AnchoredValue, error) {
	expr := NormalizeExpression(strings.TrimSpace(expression))
	steps, err := parse(expr)
	if err != nil {
		return nil, err
	}
	for _, st := range steps {
		if st.kind == stepSlice || st.kind == stepRecursive {
			return nil, PathError{Reason: "search path supports field access, index, and [] iteration only — use scan for slices and .. traversals"}
		}
	}
	out := make([]AnchoredValue, 0, 4)
	walkWithAnchor(steps, root, nil, func(stack []string, v any) {
		out = append(out, AnchoredValue{Path: RenderPath(stack), Value: v})
	})
	return out, nil
}

func walkWithAnchor(steps []step, value any, stack []string, emit func([]string, any)) {
	if len(steps) == 0 {
		emit(stack, value)
		return
	}
	st := steps[0]
	rest := steps[1:]
	switch st.kind {
	case stepRoot:
		walkWithAnchor(rest, value, stack, emit)
	case stepField:
		if m, ok := value.(map[string]any); ok {
			if child, ok := m[st.field]; ok {
				next := append(append([]string{}, stack...), FieldStep(st.field))
				walkWithAnchor(rest, child, next, emit)
			}
		}
	case stepIndex:
		if arr, ok := value.([]any); ok {
			idx := st.index
			if idx < 0 {
				idx = len(arr) + idx
			}
			if idx >= 0 && idx < len(arr) {
				next := append(append([]string{}, stack...), IndexStep(idx))
				walkWithAnchor(rest, arr[idx], next, emit)
			}
		}
	case stepIterate:
		if arr, ok := value.([]any); ok {
			for i, child := range arr {
				next := append(append([]string{}, stack...), IndexStep(i))
				walkWithAnchor(rest, child, next, emit)
			}
		}
	default:
		return
	}
}
