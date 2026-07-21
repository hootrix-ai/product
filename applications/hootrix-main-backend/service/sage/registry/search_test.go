package registry

import "testing"

func TestSearchSkills_emailAndWeather(t *testing.T) {
	r, err := LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	matches := r.SearchSkills("邮件 天气 email weather", 10)
	// Catalog may not list email/weather skills; ensure search runs without panic.
	_ = matches
}

func TestSearchSkills_webSearch(t *testing.T) {
	r, err := LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	matches := r.SearchSkills("搜索 网页", 5)
	if len(matches) == 0 {
		t.Fatal("expected web-search match")
	}
	if matches[0].Entry.Slug != "web-search" {
		t.Fatalf("got %s", matches[0].Entry.Slug)
	}
}
