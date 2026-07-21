package knowledgeclient

import (
	"strings"
	"testing"
)

func TestFormatContextBlock(t *testing.T) {
	block := FormatContextBlock([]Hit{
		{
			Score: 0.88,
			Chunk: Chunk{
				Title:   "Gateway Setup",
				URL:     "https://docs.openclaw.ai/gateway",
				Text:    "Configure the gateway daemon.",
				Section: "Install",
				Source:  SourceOpenClawDocs,
			},
		},
	})
	if block == "" {
		t.Fatal("expected non-empty context block")
	}
	for _, part := range []string{"<retrieved_knowledge>", "[cite:1]", "Gateway Setup", "Configure the gateway"} {
		if !strings.Contains(block, part) {
			t.Fatalf("block missing %q: %s", part, block)
		}
	}
}

func TestFormatContextBlock_empty(t *testing.T) {
	if FormatContextBlock(nil) != "" {
		t.Fatal("expected empty block for no hits")
	}
}
