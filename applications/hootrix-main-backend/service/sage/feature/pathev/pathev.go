package pathev

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const (
	DefaultMaxDepth   = 200
	DefaultMaxResults = 10_000
	ScanOutputByteCap = 16 * 1024
)

var truncationSuffix = "\n[TRUNCATED — refine the expression to narrow the result set]"

// PathError is a parse or unsupported-expression error.
type PathError struct{ Reason string }

func (e PathError) Error() string { return e.Reason }

// PathLimitError fires when depth or result count is exceeded.
type PathLimitError struct{ Reason string }

func (e PathLimitError) Error() string { return e.Reason }

// NormalizeExpression prepends "." when the model omits the leading dot.
func NormalizeExpression(expr string) string {
	stripped := strings.TrimLeft(expr, " \t\n")
	if stripped == "" {
		return expr
	}
	if r := rune(stripped[0]); (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_' {
		return "." + expr
	}
	return expr
}

// Evaluate runs a constrained jq-shaped expression against root JSON-like data.
func Evaluate(expression string, root any) ([]any, error) {
	expr := NormalizeExpression(strings.TrimSpace(expression))
	if expr == "" {
		return nil, PathError{Reason: "empty expression"}
	}
	steps, err := parse(expr)
	if err != nil {
		return nil, err
	}
	results := make([]any, 0, 4)
	for v := range runSteps(steps, []any{root}, DefaultMaxDepth) {
		results = append(results, v)
		if len(results) > DefaultMaxResults {
			return nil, PathLimitError{Reason: fmt.Sprintf("result count exceeded %d", DefaultMaxResults)}
		}
	}
	return results, nil
}

func FormatScanOutput(entityType, entityID, expression string, results []any, err error) string {
	header := fmt.Sprintf("[scan: %s:%s | expression='%s'", entityType, entityID, expression)
	if err != nil {
		return header + " | ERROR]\n" + err.Error()
	}
	var b strings.Builder
	b.WriteString(header)
	b.WriteString("]\n")
	for _, r := range results {
		line := formatValue(r)
		if b.Len()+len(line)+1 > ScanOutputByteCap {
			b.WriteString(truncationSuffix)
			break
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func formatValue(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return "null"
	case json.Number:
		return t.String()
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	}
}

// --- minimal parser / evaluator ---

type stepKind int

const (
	stepRoot stepKind = iota
	stepField
	stepIndex
	stepSlice
	stepIterate
	stepRecursive
)

type step struct {
	kind  stepKind
	field string
	index int
	start *int
	stop  *int
	// recursive filter: "", "strings", or select expression string
	recFilter string
}

var tokenRe = regexp.MustCompile(`(?P<DOUBLEDOT>\.\.)|(?P<DOT>\.)|(?P<LBRACKET>\[)|(?P<RBRACKET>\])|(?P<COLON>:)|(?P<PIPE>\|)|(?P<LPAREN>\()|(?P<RPAREN>\))|(?P<QUESTION>\?)|(?P<EQ>==)|(?P<NEQ>!=)|(?P<INTEGER>-?\d+)|(?P<STRING>"(?:[^"\\]|\\.)*")|(?P<IDENT>[A-Za-z_][A-Za-z0-9_]*)`)

type token struct {
	kind  string
	value string
}

func tokenize(expr string) ([]token, error) {
	var out []token
	pos := 0
	names := tokenRe.SubexpNames()
	for pos < len(expr) {
		loc := tokenRe.FindStringSubmatchIndex(expr[pos:])
		if loc == nil {
			return nil, PathError{Reason: fmt.Sprintf("unexpected character at %d: %q", pos, expr[pos])}
		}
		absStart := pos + loc[0]
		absEnd := pos + loc[1]
		match := expr[absStart:absEnd]
		pos = absEnd

		kind := ""
		for i, name := range names {
			if i == 0 || name == "" {
				continue
			}
			if loc[2*i] >= 0 {
				kind = name
				break
			}
		}
		if kind == "WS" || match == "" {
			continue
		}
		if kind == "IDENT" {
			switch match {
			case "and", "or", "not", "select", "strings", "true", "false", "null":
				kind = "KW_" + strings.ToUpper(match)
			}
		}
		out = append(out, token{kind: kind, value: match})
	}
	out = append(out, token{kind: "EOF"})
	return out, nil
}

func parse(expr string) ([]step, error) {
	toks, err := tokenize(expr)
	if err != nil {
		return nil, err
	}
	p := parser{toks: toks}
	if p.peek().kind == "DOUBLEDOT" {
		return p.parseRecursive()
	}
	return p.parsePath()
}

type parser struct {
	toks []token
	pos  int
}

func (p *parser) peek() token {
	if p.pos >= len(p.toks) {
		return token{kind: "EOF"}
	}
	return p.toks[p.pos]
}

func (p *parser) accept(kind string) bool {
	if p.peek().kind == kind {
		p.pos++
		return true
	}
	return false
}

func (p *parser) expect(kind string) (token, error) {
	if t := p.peek(); t.kind == kind {
		p.pos++
		return t, nil
	}
	return token{}, PathError{Reason: fmt.Sprintf("expected %s, got %s", kind, p.peek().kind)}
}

func (p *parser) parseRecursive() ([]step, error) {
	if _, err := p.expect("DOUBLEDOT"); err != nil {
		return nil, err
	}
	filter := ""
	if p.accept("PIPE") {
		if p.accept("KW_STRINGS") {
			filter = "strings"
		} else if p.accept("KW_SELECT") {
			if _, err := p.expect("LPAREN"); err != nil {
				return nil, err
			}
			start := p.pos
			depth := 0
			for p.peek().kind != "EOF" {
				if p.peek().kind == "LPAREN" {
					depth++
				}
				if p.peek().kind == "RPAREN" {
					if depth == 0 {
						break
					}
					depth--
				}
				p.pos++
			}
			if _, err := p.expect("RPAREN"); err != nil {
				return nil, err
			}
			predToks := p.toks[start : p.pos-1]
			filter = "select:" + tokensToExpr(predToks)
		} else {
			return nil, PathError{Reason: "expected strings or select(...) after ..|"}
		}
	}
	return []step{{kind: stepRecursive, recFilter: filter}}, nil
}

func tokensToExpr(toks []token) string {
	var b strings.Builder
	for _, t := range toks {
		b.WriteString(t.value)
	}
	return b.String()
}

func (p *parser) parsePath() ([]step, error) {
	if _, err := p.expect("DOT"); err != nil {
		return nil, err
	}
	steps := []step{{kind: stepRoot}}
	if p.peek().kind == "IDENT" {
		t := p.toks[p.pos]
		p.pos++
		steps = append(steps, step{kind: stepField, field: t.value})
	}
	for {
		if p.accept("DOT") {
			t, err := p.expect("IDENT")
			if err != nil {
				return nil, err
			}
			steps = append(steps, step{kind: stepField, field: t.value})
			continue
		}
		if p.accept("LBRACKET") {
			st, err := p.parseBracket()
			if err != nil {
				return nil, err
			}
			steps = append(steps, st)
			continue
		}
		break
	}
	if p.peek().kind != "EOF" {
		return nil, PathError{Reason: "unexpected trailing input"}
	}
	return steps, nil
}

func (p *parser) parseBracket() (step, error) {
	if p.accept("RBRACKET") {
		return step{kind: stepIterate}, nil
	}
	first, err := p.expect("INTEGER")
	if err != nil {
		return step{}, err
	}
	n, _ := strconv.Atoi(first.value)
	if p.accept("COLON") {
		var stop *int
		if p.peek().kind == "INTEGER" {
			t := p.toks[p.pos]
			p.pos++
			v, _ := strconv.Atoi(t.value)
			stop = &v
		}
		if _, err := p.expect("RBRACKET"); err != nil {
			return step{}, err
		}
		start := n
		return step{kind: stepSlice, start: &start, stop: stop}, nil
	}
	if _, err := p.expect("RBRACKET"); err != nil {
		return step{}, err
	}
	return step{kind: stepIndex, index: n}, nil
}

func runSteps(steps []step, values []any, maxDepth int) <-chan any {
	ch := make(chan any)
	go func() {
		defer close(ch)
		if len(steps) == 0 {
			for _, v := range values {
				ch <- v
			}
			return
		}
		cur := values
		for i := 0; i < len(steps)-1; i++ {
			var next []any
			for _, v := range cur {
				for x := range applyStep(steps[i], v, maxDepth) {
					next = append(next, x)
				}
			}
			cur = next
		}
		for _, v := range cur {
			for x := range applyStep(steps[len(steps)-1], v, maxDepth) {
				ch <- x
			}
		}
	}()
	return ch
}

func applyStep(st step, value any, maxDepth int) <-chan any {
	ch := make(chan any)
	go func() {
		defer close(ch)
		switch st.kind {
		case stepRoot:
			ch <- value
		case stepField:
			if m, ok := value.(map[string]any); ok {
				if v, ok := m[st.field]; ok {
					ch <- v
				}
			}
		case stepIndex:
			if arr, ok := value.([]any); ok {
				idx := st.index
				if idx < 0 {
					idx = len(arr) + idx
				}
				if idx >= 0 && idx < len(arr) {
					ch <- arr[idx]
				}
			}
		case stepSlice:
			if arr, ok := value.([]any); ok {
				start, stop := 0, len(arr)
				if st.start != nil {
					start = *st.start
				}
				if st.stop != nil {
					stop = *st.stop
				}
				if start < 0 {
					start = 0
				}
				if stop > len(arr) {
					stop = len(arr)
				}
				for _, x := range arr[start:stop] {
					ch <- x
				}
			}
		case stepIterate:
			if arr, ok := value.([]any); ok {
				for _, x := range arr {
					ch <- x
				}
			}
		case stepRecursive:
			for x := range descend(value, st.recFilter, 0, maxDepth) {
				ch <- x
			}
		}
	}()
	return ch
}

func descend(value any, filter string, depth, maxDepth int) <-chan any {
	ch := make(chan any)
	go func() {
		defer close(ch)
		if depth > maxDepth {
			return
		}
		if filterMatches(value, filter) {
			ch <- value
		}
		switch t := value.(type) {
		case map[string]any:
			for _, child := range t {
				for x := range descend(child, filter, depth+1, maxDepth) {
					ch <- x
				}
			}
		case []any:
			for _, child := range t {
				for x := range descend(child, filter, depth+1, maxDepth) {
					ch <- x
				}
			}
		}
	}()
	return ch
}

func filterMatches(value any, filter string) bool {
	switch filter {
	case "":
		return true
	case "strings":
		_, ok := value.(string)
		return ok
	default:
		if strings.HasPrefix(filter, "select:") {
			pred := strings.TrimPrefix(filter, "select:")
			return evalSelectPredicate(pred, value)
		}
		return true
	}
}

func evalSelectPredicate(pred string, value any) bool {
	pred = strings.TrimSpace(pred)
	if strings.HasSuffix(pred, "?") {
		path := strings.TrimSuffix(pred, "?")
		parent, field, ok := splitLastField(path)
		if !ok {
			return false
		}
		pv, _ := firstEval(pathEval(parent), value)
		m, ok := pv.(map[string]any)
		return ok && field != "" && mapHasKey(m, field)
	}
	if idx := strings.Index(pred, "=="); idx > 0 {
		path := strings.TrimSpace(pred[:idx])
		lit := strings.TrimSpace(pred[idx+2:])
		litVal := parseLiteral(lit)
		got, _ := firstEval(pathEval(path), value)
		return got == litVal
	}
	if idx := strings.Index(pred, "!="); idx > 0 {
		path := strings.TrimSpace(pred[:idx])
		lit := strings.TrimSpace(pred[idx+2:])
		litVal := parseLiteral(lit)
		got, _ := firstEval(pathEval(path), value)
		return got != litVal
	}
	got, ok := firstEval(pathEval(pred), value)
	return ok && isTruthy(got)
}

func splitLastField(path string) (parent, field string, ok bool) {
	path = strings.TrimSpace(path)
	if !strings.HasPrefix(path, ".") {
		return "", "", false
	}
	parts := strings.Split(path, ".")
	if len(parts) < 2 {
		return "", "", false
	}
	field = parts[len(parts)-1]
	parent = strings.Join(parts[:len(parts)-1], ".")
	if parent == "" {
		parent = "."
	}
	return parent, field, true
}

func pathEval(path string) []step {
	steps, err := parse(NormalizeExpression(path))
	if err != nil {
		return nil
	}
	return steps
}

func firstEval(steps []step, value any) (any, bool) {
	if steps == nil {
		return nil, false
	}
	for v := range runSteps(steps, []any{value}, DefaultMaxDepth) {
		return v, true
	}
	return nil, false
}

func parseLiteral(s string) any {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, `"`) && strings.HasSuffix(s, `"`) {
		unq, err := strconv.Unquote(s)
		if err == nil {
			return unq
		}
	}
	if s == "true" {
		return true
	}
	if s == "false" {
		return false
	}
	if s == "null" {
		return nil
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return s
}

func mapHasKey(m map[string]any, key string) bool {
	_, ok := m[key]
	return ok
}

func isTruthy(v any) bool {
	if v == nil {
		return false
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t != ""
	case int:
		return t != 0
	case int64:
		return t != 0
	case float64:
		return t != 0
	case []any:
		return len(t) > 0
	case map[string]any:
		return len(t) > 0
	default:
		return true
	}
}

// ToGeneric converts JSON-marshalable structs/maps into map[string]any / []any for evaluation.
func ToGeneric(v any) (any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return out, nil
}
