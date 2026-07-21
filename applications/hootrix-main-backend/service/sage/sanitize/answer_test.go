package sanitize

import "testing"

func TestAnswer_stripsKnownFormats(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "FunctionCall block",
			raw:  `<FunctionCall> tool_name: fetch <param name="url">https://example.com</param> </FunctionCall>`,
			want: "",
		},
		{
			name: "FunctionCall with prefix suffix",
			raw:  "前缀\n<FunctionCall>tool_name: fetch</FunctionCall>\n后缀",
			want: "前缀\n\n后缀",
		},
		{
			name: "FunctionCall JSON tool",
			raw:  "我来分析。\n<FunctionCall> {'tool': 'list_traces', 'args': ' --workspace_id \"6\" '} </FunctionCall>",
			want: "我来分析。",
		},
		{
			name: "partial FunctionCall",
			raw:  "前缀<FunctionCall> {'tool': 'list",
			want: "前缀",
		},
		{
			name: "minimax tool_call XML",
			raw:  "让我获取详情。\n<tool_call>\n<tool name=\"get_trace_details\"> trace_id <string>019ec473</string> </tool>\n</tool_call>",
			want: "让我获取详情。",
		},
		{
			name: "invoke block",
			raw:  "分析中\n<invoke name=\"search_trace\">\n<parameter name=\"keyword\">subagent</parameter>\n</invoke>",
			want: "分析中",
		},
		{
			name: "bare JSON tool object",
			raw:  "我来查一下。\n{\"tool\": \"list_traces\", \"args\": {\"workspace_id\": \"6\"}}",
			want: "我来查一下。",
		},
		{
			name: "fenced tool json",
			raw:  "如下：\n```json\n{\"name\": \"get_trace_details\", \"arguments\": {\"trace_id\": \"abc\"}}\n```\n结论",
			want: "如下：\n\n结论",
		},
		{
			name: "tool_name line",
			raw:  "准备调用\ntool_name: fetch_url\n正文",
			want: "准备调用\n\n正文",
		},
		{
			name: "deepseek DSML tool_calls",
			raw: "好的，我来分析这 15 条高 Token Trace 的 model 和 tool 调用结构。先获取详细数据。\n" +
				`< | | DSML | | tool_calls>` + "\n" +
				`< | | DSML | | invoke name="multi_search">` + "\n" +
				`< | | DSML | | parameter name="queries" string="true">[{"query": "trace:3cf117ab", "scope": "trace"}]</ | | DSML | | parameter>` + "\n" +
				`</ | | DSML | | invoke>` + "\n" +
				`</ | | DSML | | tool_calls>`,
			want: "好的，我来分析这 15 条高 Token Trace 的 model 和 tool 调用结构。先获取详细数据。",
		},
		{
			name: "partial DSML open tag",
			raw:  "前缀< | | DSML | | tool_calls>\n< | | DSML | | invoke name=\"x\">",
			want: "前缀",
		},
		{
			name: "streaming partial open bracket",
			raw:  "我来分析。\n< |",
			want: "我来分析。",
		},
		{
			name: "clean markdown preserved",
			raw:  "## 结论\n\n- 建议调整模型配置\n\n```yaml\nmodels:\n  default: gpt-4\n```",
			want: "## 结论\n\n- 建议调整模型配置\n\n```yaml\nmodels:\n  default: gpt-4\n```",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Answer(tc.raw)
			if got != tc.want {
				t.Fatalf("Answer(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestNeedsRepublish(t *testing.T) {
	raw := "让我获取详情。\n<tool_call><tool name=\"x\"></tool></tool_call>"
	sanitized := Answer(raw)
	if !NeedsRepublish(raw, sanitized) {
		t.Fatal("expected republish when raw contains tool_call markup")
	}
	if NeedsRepublish(sanitized, sanitized) {
		t.Fatal("expected no republish for clean text")
	}
}

func TestContainsPseudoToolMarkup(t *testing.T) {
	if !ContainsPseudoToolMarkup(`{"tool": "list_traces"}`) {
		t.Fatal("expected JSON tool object to match")
	}
	if ContainsPseudoToolMarkup("正常 Markdown 分析结论") {
		t.Fatal("expected clean text not to match")
	}
}
