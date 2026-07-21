package webfetch

import (
	"strings"
	"testing"
)

func TestValidateFetchURL_blocksPrivate(t *testing.T) {
	_, err := validateFetchURL("http://127.0.0.1/secret")
	if err == nil {
		t.Fatal("expected loopback to be blocked")
	}
	_, err = validateFetchURL("http://localhost/admin")
	if err == nil {
		t.Fatal("expected localhost to be blocked")
	}
}

func TestFetch_extractsHTML(t *testing.T) {
	text, title := extractText(`<!doctype html><html><head><title>Models</title></head><body><h1>Models</h1><p>Configure providers in openclaw.json.</p></body></html>`, "text/html")
	if title != "Models" {
		t.Fatalf("title: %q", title)
	}
	if !strings.Contains(text, "Configure providers in openclaw.json.") {
		t.Fatalf("text: %q", text)
	}
}

func TestFormatForLLM(t *testing.T) {
	out := FormatForLLM(Result{
		FinalURL:   "https://example.com/docs",
		StatusCode: 200,
		Title:      "Docs",
		Text:       "hello",
	}, "models config")
	if !strings.Contains(out, "Focus: models config") || !strings.Contains(out, "hello") {
		t.Fatalf("unexpected: %q", out)
	}
}

func TestHtmlToText_stripsScripts(t *testing.T) {
	got := htmlToText(`<html><script>alert(1)</script><p>OK</p></html>`)
	if strings.Contains(got, "alert") || !strings.Contains(got, "OK") {
		t.Fatalf("got %q", got)
	}
}
