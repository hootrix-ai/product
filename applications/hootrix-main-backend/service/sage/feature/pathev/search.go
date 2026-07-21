package pathev

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	searchMaxMatches         = 50
	searchValueTruncationLen = 200
	searchMatchLimitSuffix   = "\n[+ more matches dropped — narrow the pattern or path to see them]"
)

// compileSearchPattern treats pattern as a literal keyword by default (QuoteMeta).
// Wrap in /.../ to pass a real regex, e.g. /error|timeout/.
func compileSearchPattern(pattern string) (*regexp.Regexp, error) {
	p := strings.TrimSpace(pattern)
	if p == "" {
		return nil, fmt.Errorf("empty pattern")
	}
	if strings.HasPrefix(p, "/") {
		if end := strings.LastIndex(p, "/"); end > 0 {
			inner := p[1:end]
			if inner != "" {
				return regexp.Compile("(?i)" + inner)
			}
		}
	}
	return regexp.Compile("(?i)" + regexp.QuoteMeta(p))
}

// Search runs case-insensitive keyword (or /regex/) search over string values in a cached entity.
func Search(root any, pattern string, pathExpr string) (body string, err error) {
	re, compileErr := compileSearchPattern(pattern)
	if compileErr != nil {
		return "", fmt.Errorf("invalid pattern: %w", compileErr)
	}

	var roots []AnchoredValue
	if strings.TrimSpace(pathExpr) == "" {
		roots = []AnchoredValue{{Path: ".", Value: root}}
	} else {
		anchored, evalErr := EvaluateAnchored(pathExpr, root)
		if evalErr != nil {
			return "", evalErr
		}
		roots = anchored
	}

	lines := make([]string, 0, 8)
	matchLimitHit := false
	for _, r := range roots {
		if r.Value == nil {
			continue
		}
		baseStack := pathStackFromRendered(r.Path)
		walkStringValues(r.Value, baseStack, func(path, val string) {
			if matchLimitHit {
				return
			}
			if !re.MatchString(val) {
				return
			}
			if len(lines) >= searchMaxMatches {
				matchLimitHit = true
				return
			}
			lines = append(lines, path+": "+truncateSearchValue(val))
		})
		if matchLimitHit {
			break
		}
	}

	body = "<no matches>"
	if len(lines) > 0 {
		body = trimSearchLinesToCap(lines)
		if matchLimitHit {
			body += searchMatchLimitSuffix
		}
	}
	return body, nil
}

func pathStackFromRendered(path string) []string {
	if path == "" || path == "." {
		return nil
	}
	if strings.HasPrefix(path, ".") || strings.HasPrefix(path, "[") {
		return []string{path}
	}
	return []string{"." + path}
}

func walkStringValues(value any, stack []string, emit func(path, val string)) {
	switch t := value.(type) {
	case string:
		emit(RenderPath(stack), t)
	case map[string]any:
		for key, child := range t {
			next := append(append([]string{}, stack...), FieldStep(key))
			walkStringValues(child, next, emit)
		}
	case []any:
		for i, child := range t {
			next := append(append([]string{}, stack...), IndexStep(i))
			walkStringValues(child, next, emit)
		}
	}
}

func truncateSearchValue(value string) string {
	if len(value) <= searchValueTruncationLen {
		return value
	}
	dropped := len(value) - searchValueTruncationLen
	return value[:searchValueTruncationLen] + fmt.Sprintf(" [+%d chars]", dropped)
}

func trimSearchLinesToCap(lines []string) string {
	var b strings.Builder
	for i, line := range lines {
		extra := len(line)
		if i > 0 {
			extra++
		}
		if b.Len()+extra > ScanOutputByteCap {
			b.WriteString(truncationSuffix)
			break
		}
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(line)
	}
	return b.String()
}

// FormatSearchOutput renders the search tool envelope.
func FormatSearchOutput(entityType, entityID, pattern, pathExpr, body string, err error) string {
	header := searchHeader(entityType, entityID, pattern, pathExpr, err != nil)
	if err != nil {
		return header + "\n" + err.Error()
	}
	if body == "" {
		body = "<no matches>"
	}
	return header + "\n" + body
}

func searchHeader(entityType, entityID, pattern, pathExpr string, isErr bool) string {
	parts := fmt.Sprintf("[search: %s:%s | pattern='%s'", entityType, entityID, pattern)
	if strings.TrimSpace(pathExpr) != "" {
		parts += fmt.Sprintf(" | path='%s'", pathExpr)
	}
	if isErr {
		parts += " | ERROR"
	}
	return parts + "]"
}
