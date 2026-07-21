package runtime

import "testing"

func TestExtractSpanRef_slashAndKeywords(t *testing.T) {
	cases := []struct {
		msg, intent, want string
	}{
		{"/span sp-abc-123", "", "sp-abc-123"},
		{"read span my-tool-call", "", "my-tool-call"},
		{"展开 span sp-xyz", "", "sp-xyz"},
		{"hello", "read_span", "hello"},
		{"span_id=sp-detail-1 please explain", "", "sp-detail-1"},
	}
	for _, tc := range cases {
		if got := extractSpanRef(tc.msg, tc.intent); got != tc.want {
			t.Fatalf("extractSpanRef(%q, %q) = %q, want %q", tc.msg, tc.intent, got, tc.want)
		}
	}
}
