package pathev

import (
	"strings"
	"testing"
)

func TestSearch_findsKeyword(t *testing.T) {
	root := map[string]any{
		"spans": []any{
			map[string]any{"name": "llm", "error": ""},
			map[string]any{"name": "tool", "error": "connection timeout"},
		},
	}
	body, err := Search(root, "timeout", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "timeout") {
		t.Fatalf("body: %s", body)
	}
	if !strings.Contains(body, ".spans") {
		t.Fatalf("expected path prefix: %s", body)
	}
}

func TestSearch_withPath(t *testing.T) {
	root := map[string]any{
		"spans": []any{
			map[string]any{"name": "llm", "input_summary": "hello world"},
			map[string]any{"name": "tool", "input_summary": "fetch data"},
		},
	}
	body, err := Search(root, "hello", ".spans[0]")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "hello") {
		t.Fatalf("body: %s", body)
	}
}

func TestSearch_literalSpecialChars(t *testing.T) {
	root := map[string]any{
		"spans": []any{
			map[string]any{"error": "failed (connection timeout)"},
		},
	}
	body, err := Search(root, "failed (connection timeout)", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "failed (connection timeout)") {
		t.Fatalf("body: %s", body)
	}
}

func TestSearch_explicitRegex(t *testing.T) {
	root := map[string]any{
		"spans": []any{
			map[string]any{"name": "llm"},
			map[string]any{"name": "tool"},
		},
	}
	body, err := Search(root, "/^llm|tool$/", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "llm") || !strings.Contains(body, "tool") {
		t.Fatalf("body: %s", body)
	}
}

func TestSearch_noMatches(t *testing.T) {
	root := map[string]any{"spans": []any{}}
	body, err := Search(root, "missing", "")
	if err != nil {
		t.Fatal(err)
	}
	if body != "<no matches>" {
		t.Fatalf("got %q", body)
	}
}

func TestEvaluateAnchored_rejectsRecursivePath(t *testing.T) {
	_, err := EvaluateAnchored("..", map[string]any{"a": 1})
	if err == nil {
		t.Fatal("expected error for .. in search path")
	}
}

func TestRenderPath(t *testing.T) {
	got := RenderPath([]string{".spans", "[0]", ".name"})
	if got != ".spans[0].name" {
		t.Fatalf("got %q", got)
	}
}
