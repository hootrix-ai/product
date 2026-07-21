package sage

import "testing"

func TestParseMainSiteInternalTokenFromToml(t *testing.T) {
	tok := readCollectorMainSiteInternalToken("dev")
	if tok != "iloveyou2017russia" {
		t.Fatalf("dev token = %q, want iloveyou2017russia", tok)
	}
	tok = readCollectorMainSiteInternalToken("prod")
	if tok != "iloveyou2017russia" {
		t.Fatalf("prod token = %q, want iloveyou2017russia", tok)
	}
}

func TestIsLocalCollectorURL(t *testing.T) {
	for _, u := range []string{
		"http://127.0.0.1:9823",
		"http://localhost:9823",
	} {
		if !isLocalCollectorURL(u) {
			t.Fatalf("expected local: %s", u)
		}
	}
	if isLocalCollectorURL("https://trace.hootrix.ai") {
		t.Fatal("remote URL should not be local")
	}
}

func TestIsPlaceholderInternalToken(t *testing.T) {
	for _, tok := range []string{"", "change-me-in-stack-env", "change-me-internal-token"} {
		if !isPlaceholderInternalToken(tok) {
			t.Fatalf("expected placeholder: %q", tok)
		}
	}
	if isPlaceholderInternalToken("iloveyou2017russia") {
		t.Fatal("real token should not be placeholder")
	}
}
