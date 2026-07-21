package einoext

import (
	"context"

	"hootrix-main-backend/service/sage/cfg"
	"hootrix-main-backend/service/sage/llm"
)

// ChatModelFactory maps to Eino ChatModel — v1 uses the OpenAI-compatible HTTP client.
// When cloudwego/eino is wired, replace NewChatModel with eino-ext openai factory.
type ChatModelFactory struct {
	cfg cfg.Config
}

func NewChatModelFactory(cfg cfg.Config) *ChatModelFactory {
	return &ChatModelFactory{cfg: cfg}
}

func (f *ChatModelFactory) NewChatModel() *llm.Client {
	return llm.NewClient(f.cfg)
}

func (f *ChatModelFactory) Enabled() bool {
	return f.cfg.LLMEnabled()
}

// Stream delegates to the HTTP client until Eino ADK streaming is integrated.
func (f *ChatModelFactory) Stream(ctx context.Context, profileID string, messages []map[string]string, onDelta func(string) error) error {
	_, _, err := f.NewChatModel().StreamChat(ctx, profileID, messages, llm.StreamHandlers{OnContent: onDelta})
	return err
}
