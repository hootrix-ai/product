package citations

import (
	"strings"

	"hootrix-main-backend/service/sage/knowledgeclient"
	"hootrix-main-backend/service/sage/stream"
)

// Tracker accumulates citations during a turn (CITATIONS phase).
type Tracker struct {
	items []knowledgeclient.Citation
}

func NewTracker() *Tracker {
	return &Tracker{}
}

func (t *Tracker) AddHits(hits []knowledgeclient.Hit) {
	if t == nil || len(hits) == 0 {
		return
	}
	var add []knowledgeclient.Citation
	for _, h := range hits {
		c := h.Chunk
		if strings.TrimSpace(c.URL) == "" {
			continue
		}
		add = append(add, FromHit(h, 200))
	}
	t.items = Merge(t.items, add)
}

func (t *Tracker) AddCitation(c knowledgeclient.Citation) {
	if t == nil || c.URL == "" {
		return
	}
	t.items = Merge(t.items, []knowledgeclient.Citation{c})
}

func (t *Tracker) AddCitations(list []knowledgeclient.Citation) {
	if t == nil || len(list) == 0 {
		return
	}
	t.items = Merge(t.items, list)
}

func (t *Tracker) List() []stream.Citation {
	if t == nil {
		return nil
	}
	return PublicList(t.items)
}
