package runtime

import "testing"

func TestParsePseudoFetchURL(t *testing.T) {
	raw := `<FunctionCall> tool_name: fetch_url <param name="url">https://docs.openclaw.ai/concepts/models</param> <param name="prompt">models config</param> </FunctionCall>`
	req, ok := parsePseudoFetchURL(raw)
	if !ok {
		t.Fatal("expected parse ok")
	}
	if req.URL != "https://docs.openclaw.ai/concepts/models" {
		t.Fatalf("url: %q", req.URL)
	}
	if req.Focus != "models config" {
		t.Fatalf("focus: %q", req.Focus)
	}
}
