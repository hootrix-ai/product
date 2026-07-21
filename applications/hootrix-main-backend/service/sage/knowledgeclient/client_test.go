package knowledgeclient_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"hootrix-main-backend/service/sage/cfg"
	"hootrix-main-backend/service/sage/knowledgeclient"
)

func TestClientRetrieve(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/internal/knowledge/retrieve" {
			t.Fatalf("path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":    200,
			"message": "",
			"result": map[string]any{
				"context_block": "<retrieved_knowledge>doc</retrieved_knowledge>",
				"citations": []map[string]string{
					{"id": "1", "url": "https://docs.openclaw.ai/a", "title": "A", "brand": "openclaw", "source": "openclaw_docs"},
				},
			},
			"request_id": "test-req",
		})
	}))
	defer srv.Close()

	c := knowledgeclient.New(cfg.Config{
		KnowledgeEnabled: true,
		KnowledgeBaseURL: srv.URL,
	})
	out, err := c.Retrieve(context.Background(), "", "how to install openclaw", 5)
	if err != nil {
		t.Fatal(err)
	}
	if out.ContextBlock == "" || len(out.Citations) != 1 {
		t.Fatalf("retrieve: %+v", out)
	}
}
