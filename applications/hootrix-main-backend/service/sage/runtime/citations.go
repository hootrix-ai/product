package runtime

import (
	"hootrix-main-backend/service/sage/citations"
	"hootrix-main-backend/service/sage/knowledgeclient"
)

type citationTracker = citations.Tracker

func newCitationTracker() *citationTracker {
	return citations.NewTracker()
}

func citationPublicFrom(c knowledgeclient.Citation) citationPublic {
	return citations.PublicFrom(c)
}

func citationsPublic(list []knowledgeclient.Citation) []citationPublic {
	return citations.PublicList(list)
}

func mergeCitations(existing, add []knowledgeclient.Citation) []knowledgeclient.Citation {
	return citations.Merge(existing, add)
}

func snippetText(text string, maxRunes int) string {
	return citations.Snippet(text, maxRunes)
}

func citationBrand(url string) string {
	return citations.Brand(url)
}
