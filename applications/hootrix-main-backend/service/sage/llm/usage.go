package llm

// UsageMeta captures provider token usage for billing.
type UsageMeta struct {
	Model            string
	ProfileID        string
	PromptTokens     int
	CompletionTokens int
	ReasoningTokens  int
}

func (u UsageMeta) TotalTokens() int {
	return u.PromptTokens + u.CompletionTokens
}

func (u UsageMeta) Billable() bool {
	return u.PromptTokens > 0 || u.CompletionTokens > 0 || u.ReasoningTokens > 0
}

// StreamHandlers receives streamed chat completion deltas.
type StreamHandlers struct {
	OnContent   func(delta string) error
	OnReasoning func(delta string) error
}

type openAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
	CompletionTokensDetails struct {
		ReasoningTokens int `json:"reasoning_tokens"`
	} `json:"completion_tokens_details"`
}

func usageFromOpenAI(u openAIUsage) (prompt, completion, reasoning int) {
	prompt = u.PromptTokens
	completion = u.CompletionTokens
	reasoning = u.CompletionTokensDetails.ReasoningTokens
	if prompt == 0 && completion == 0 && u.TotalTokens > 0 {
		prompt = u.TotalTokens
	}
	return prompt, completion, reasoning
}
