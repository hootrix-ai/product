package runtime

import "testing"

func TestSanitizeAssistantAnswer_stripsPseudoToolCall(t *testing.T) {
	raw := `<FunctionCall> tool_name: fetch <param name="url">https://example.com</param> </FunctionCall>`
	got := sanitizeAssistantAnswer(raw)
	if got != "" {
		t.Fatalf("expected empty after strip, got %q", got)
	}

	mixed := "前缀\n<FunctionCall>tool_name: fetch</FunctionCall>\n后缀"
	got = sanitizeAssistantAnswer(mixed)
	if got != "前缀\n\n后缀" {
		t.Fatalf("unexpected: %q", got)
	}

	listTraces := "我来分析。\n<FunctionCall> {'tool': 'list_traces', 'args': ' --workspace_id \"6\" '} </FunctionCall>"
	got = sanitizeAssistantAnswer(listTraces)
	if got != "我来分析。" {
		t.Fatalf("unexpected list_traces strip: %q", got)
	}

	partial := "前缀<FunctionCall> {'tool': 'list"
	got = sanitizeAssistantAnswer(partial)
	if got != "前缀" {
		t.Fatalf("unexpected partial strip: %q", got)
	}

	xmlTool := "让我获取详情。\n<tool_call>\n<tool name=\"get_trace_details\"> trace_id <string>019ec473</string> </tool>\n</tool_call>"
	got = sanitizeAssistantAnswer(xmlTool)
	if got != "让我获取详情。" {
		t.Fatalf("unexpected xml tool_call strip: %q", got)
	}

	dsml := "好的，我来分析。\n< | | DSML | | tool_calls>\n< | | DSML | | invoke name=\"multi_search\">\n</ | | DSML | | invoke>\n</ | | DSML | | tool_calls>"
	got = sanitizeAssistantAnswer(dsml)
	if got != "好的，我来分析。" {
		t.Fatalf("unexpected DSML strip: %q", got)
	}
}

func TestNeedsAnswerRepublish(t *testing.T) {
	raw := "让我获取详情。\n<tool_call><tool name=\"x\"></tool></tool_call>"
	sanitized := sanitizeAssistantAnswer(raw)
	if !needsAnswerRepublish(raw, sanitized) {
		t.Fatal("expected republish when raw contains tool_call markup")
	}
	if needsAnswerRepublish(sanitized, sanitized) {
		t.Fatal("expected no republish for clean text")
	}
}
