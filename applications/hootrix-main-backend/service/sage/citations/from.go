package citations

import (
	"strings"

	"hootrix-main-backend/service/sage/knowledgeclient"
	"hootrix-main-backend/service/sage/stream"
)

// PublicFrom converts a knowledge client citation to stream form.
func PublicFrom(c knowledgeclient.Citation) stream.Citation {
	return stream.Citation{
		ID:      c.ID,
		URL:     c.URL,
		Title:   c.Title,
		Snippet: c.Snippet,
		Source:  string(c.Source),
		Brand:   c.Brand,
		Owner:   c.Owner,
		Slug:    c.Slug,
	}
}

// PublicList converts knowledge client citations to stream form.
func PublicList(list []knowledgeclient.Citation) []stream.Citation {
	out := make([]stream.Citation, 0, len(list))
	for _, c := range list {
		out = append(out, PublicFrom(c))
	}
	return out
}

// Brand infers citation brand from URL.
func Brand(url string) string {
	lower := strings.ToLower(url)
	if strings.Contains(lower, "clawhub.ai") {
		return "clawhub"
	}
	return "openclaw"
}

// FromHit builds a citation from a knowledge search hit.
func FromHit(h knowledgeclient.Hit, maxSnippet int) knowledgeclient.Citation {
	c := h.Chunk
	return knowledgeclient.Citation{
		Source:  c.Source,
		URL:     c.URL,
		Title:   c.Title,
		Snippet: Snippet(c.Text, maxSnippet),
		Brand:   Brand(c.URL),
		Owner:   c.Owner,
		Slug:    c.Slug,
	}
}
