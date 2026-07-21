package tools

import "testing"

func TestParseArgs_empty(t *testing.T) {
	if got := ParseArgs(""); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestIntArg(t *testing.T) {
	args := map[string]any{"limit": float64(5)}
	if got := IntArg(args, "limit", 10); got != 5 {
		t.Fatalf("got %d", got)
	}
	if got := IntArg(args, "missing", 10); got != 10 {
		t.Fatalf("got %d", got)
	}
}

func TestSearchPatternArg(t *testing.T) {
	args := map[string]any{"keyword": "trace latency"}
	if got := SearchPatternArg(args); got != "trace latency" {
		t.Fatalf("got %q", got)
	}
}
