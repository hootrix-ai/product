package pathev

import (
	"strings"
	"testing"
)

func TestEvaluate_fieldAndIndex(t *testing.T) {
	root := map[string]any{
		"trace_card": map[string]any{
			"total_tokens": float64(9000),
		},
		"spans": []any{
			map[string]any{"name": "llm", "tokens": float64(500)},
			map[string]any{"name": "tool", "tokens": float64(100)},
		},
	}
	results, err := Evaluate(".spans[0].name", root)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0] != "llm" {
		t.Fatalf("got %v", results)
	}
}

func TestEvaluate_iterate(t *testing.T) {
	root := map[string]any{
		"spans": []any{
			map[string]any{"name": "a"},
			map[string]any{"name": "b"},
		},
	}
	results, err := Evaluate(".spans[].name", root)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("len=%d %v", len(results), results)
	}
}

func TestEvaluate_selectError(t *testing.T) {
	root := map[string]any{
		"spans": []any{
			map[string]any{"name": "tool_call", "error": "timeout"},
			map[string]any{"name": "ok"},
		},
	}
	results, err := Evaluate(`..|select(.name == "tool_call")`, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) < 1 {
		t.Fatalf("expected match, got %v", results)
	}
}

func TestFormatScanOutput_truncates(t *testing.T) {
	big := strings.Repeat("x", ScanOutputByteCap+1000)
	text := FormatScanOutput("trace", "t1", ".", []any{big}, nil)
	if !strings.Contains(text, "TRUNCATED") {
		t.Fatal("expected truncation suffix")
	}
}

func TestNormalizeExpression(t *testing.T) {
	if got := NormalizeExpression("spans"); got != ".spans" {
		t.Fatalf("got %q", got)
	}
}
