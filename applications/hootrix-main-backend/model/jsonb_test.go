package model

import "testing"

func TestNormalizeJSONB(t *testing.T) {
	if got := NormalizeJSONB(""); got != "null" {
		t.Fatalf("empty = %q, want null", got)
	}
	if got := NormalizeJSONB(`{"a":1}`); got != `{"a":1}` {
		t.Fatalf("object = %q", got)
	}
	if got := NormalizeJSONB("plain text"); got != `"plain text"` {
		t.Fatalf("text = %q, want quoted JSON string", got)
	}
}
