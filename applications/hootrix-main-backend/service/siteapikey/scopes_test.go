package siteapikey

import "testing"

func TestParseScopesEmptyDefaultsToIngest(t *testing.T) {
	scopes := ParseScopes("")
	if len(scopes) != 1 || scopes[0] != ScopeTraceIngest {
		t.Fatalf("got %v", scopes)
	}
}

func TestHasScope(t *testing.T) {
	scopes := []string{ScopeTraceIngest}
	if !HasScope(scopes, ScopeTraceIngest) {
		t.Fatal("expected trace:ingest")
	}
	if HasScope(scopes, ScopeTraceRead) {
		t.Fatal("did not expect trace:read")
	}
}

func TestFormatParseRoundTrip(t *testing.T) {
	raw := FormatScopes([]string{ScopeTraceIngest, ScopeTraceRead})
	got := ParseScopes(raw)
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
}
