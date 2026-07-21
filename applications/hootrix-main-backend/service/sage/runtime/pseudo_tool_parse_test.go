package runtime

import "testing"

func TestParsePseudoToolCalls_DSMLMultiSearch(t *testing.T) {
	raw := "我来分析。\n< | | DSML | | tool_calls>\n" +
		`< | | DSML | | invoke name="multi_search">` + "\n" +
		`< | | DSML | | parameter name="queries" string="true">[{"query": "trace:3cf117ab tool return size", "scope": "trace"}, {"query": "trace:3cf117ab tool_call token", "scope": "trace"}]</ | | DSML | | parameter>` + "\n" +
		`</ | | DSML | | invoke>` + "\n" +
		`</ | | DSML | | tool_calls>`

	calls := parsePseudoToolCalls(0, raw)
	if len(calls) != 2 {
		t.Fatalf("expected 2 search calls, got %d: %+v", len(calls), calls)
	}
	if calls[0].Name != "search" || calls[1].Name != "search" {
		t.Fatalf("unexpected tool names: %+v", calls)
	}
}

func TestParsePseudoToolCalls_FunctionCallFetch(t *testing.T) {
	raw := `<FunctionCall> tool_name: fetch_url <param name="url">https://example.com</param> </FunctionCall>`
	calls := parsePseudoToolCalls(0, raw)
	if len(calls) != 1 || calls[0].Name != "fetch_url" {
		t.Fatalf("unexpected calls: %+v", calls)
	}
}
