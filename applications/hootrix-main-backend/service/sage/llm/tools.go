package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"hootrix-main-backend/service/sage/cfg"
)

const maxToolCallRounds = 8

// ToolCall is one LLM-requested function invocation.
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// ChatTurn is a single completion that may include tool calls.
type ChatTurn struct {
	Content          string
	ReasoningContent string
	ToolCalls        []ToolCall
}

// ChatMessage is an OpenAI-compatible chat message (supports tool roles).
type ChatMessage map[string]any

// StreamToolHandlers receives live deltas from a streaming tools completion.
type StreamToolHandlers struct {
	OnReasoning func(delta string) error
	OnContent   func(delta string) error
}

type streamToolCallAcc struct {
	calls []ToolCall
}

func (a *streamToolCallAcc) apply(index int, id, name, args string) {
	for len(a.calls) <= index {
		a.calls = append(a.calls, ToolCall{})
	}
	if id != "" {
		a.calls[index].ID = id
	}
	if name != "" {
		a.calls[index].Name = name
	}
	if args != "" {
		a.calls[index].Arguments += args
	}
}

func (a *streamToolCallAcc) result() []ToolCall {
	out := make([]ToolCall, 0, len(a.calls))
	for _, tc := range a.calls {
		if tc.Name == "" {
			continue
		}
		out = append(out, tc)
	}
	return EnsureToolCallIDs(out)
}

// ChatWithTools runs one chat/completions turn with optional tools (non-streaming).
func (c *Client) ChatWithTools(ctx context.Context, profileID string, messages []ChatMessage, tools []map[string]any, toolChoice ...string) (ChatTurn, UsageMeta, error) {
	return c.chatWithTools(ctx, profileID, messages, tools, StreamToolHandlers{}, false, toolChoice...)
}

// ChatWithToolsStream runs a streaming tools completion and invokes handlers for live deltas.
func (c *Client) ChatWithToolsStream(ctx context.Context, profileID string, messages []ChatMessage, tools []map[string]any, handlers StreamToolHandlers, toolChoice ...string) (ChatTurn, UsageMeta, error) {
	return c.chatWithTools(ctx, profileID, messages, tools, handlers, true, toolChoice...)
}

func (c *Client) chatWithTools(ctx context.Context, profileID string, messages []ChatMessage, tools []map[string]any, handlers StreamToolHandlers, stream bool, toolChoice ...string) (ChatTurn, UsageMeta, error) {
	chain, err := c.cfg.ProfileChain(profileID)
	if err != nil || len(chain) == 0 {
		return ChatTurn{}, UsageMeta{}, fmt.Errorf("llm not configured")
	}

	messages = NormalizeChatMessages(messages)

	var lastErr error
	for _, profile := range chain {
		if !profile.Enabled() {
			continue
		}
		turn, usage, err := c.chatWithToolsProfile(ctx, profile, messages, tools, handlers, stream, toolChoice...)
		if err == nil {
			return turn, usage, nil
		}
		lastErr = err
		if !IsRecoverableMessageFormatError(err) {
			continue
		}
		compact := NormalizeChatMessages(CompactToolTranscript(messages))
		if len(compact) >= len(messages) {
			continue
		}
		turn, usage, retryErr := c.chatWithToolsProfile(ctx, profile, compact, tools, handlers, stream, toolChoice...)
		if retryErr == nil {
			return turn, usage, nil
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("llm not configured")
	}
	return ChatTurn{}, UsageMeta{}, lastErr
}

func (c *Client) chatWithToolsProfile(ctx context.Context, profile cfg.LLMProfile, messages []ChatMessage, tools []map[string]any, handlers StreamToolHandlers, stream bool, toolChoice ...string) (ChatTurn, UsageMeta, error) {
	reqBody := map[string]any{
		"messages":    messages,
		"stream":      stream,
		"temperature": 0.2,
	}
	if stream {
		reqBody["stream_options"] = map[string]any{"include_usage": true}
	}
	if len(tools) > 0 {
		reqBody["tools"] = tools
		choice := "auto"
		if len(toolChoice) > 0 && strings.TrimSpace(toolChoice[0]) != "" {
			choice = toolChoice[0]
		}
		reqBody["tool_choice"] = choice
	}
	reqBody["model"] = profile.Model
	reqBody["max_tokens"] = profile.EffectiveMaxTokens(c.cfg.LLMMaxTokens)
	if len(tools) > 0 {
		if choice, ok := reqBody["tool_choice"].(string); ok {
			reqBody["tool_choice"] = EffectiveToolChoice(profile.Model, choice)
		}
	}
	if stream {
		return c.postChatTurnStream(ctx, profile, reqBody, handlers)
	}
	return c.postChatTurn(ctx, profile, reqBody)
}

func (c *Client) postChatTurnStream(ctx context.Context, profile cfg.LLMProfile, body map[string]any, handlers StreamToolHandlers) (ChatTurn, UsageMeta, error) {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, profile.BaseURL+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return ChatTurn{}, UsageMeta{}, err
	}
	req.Header.Set("Authorization", "Bearer "+profile.APIKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return ChatTurn{}, UsageMeta{}, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		data, _ := io.ReadAll(res.Body)
		return ChatTurn{}, UsageMeta{}, fmt.Errorf("llm status %d (profile %q): %s", res.StatusCode, profile.ID, string(data))
	}

	var (
		turn     ChatTurn
		toolAcc  streamToolCallAcc
		usage    UsageMeta
	)
	usage.Model = profile.Model
	usage.ProfileID = profile.ID

	buf := make([]byte, 4096)
	rest := ""
	for {
		n, readErr := res.Body.Read(buf)
		if n > 0 {
			rest += string(buf[:n])
			for {
				idx := strings.Index(rest, "\n")
				if idx < 0 {
					break
				}
				line := strings.TrimSpace(rest[:idx])
				rest = rest[idx+1:]
				if !strings.HasPrefix(line, "data: ") {
					continue
				}
				payload := strings.TrimPrefix(line, "data: ")
				if payload == "[DONE]" {
					turn.ToolCalls = toolAcc.result()
					return turn, usage, nil
				}
				var chunk struct {
					Model   string `json:"model"`
					Usage   openAIUsage
					Choices []struct {
						Delta struct {
							Content          string `json:"content"`
							ReasoningContent string `json:"reasoning_content"`
							Reasoning        string `json:"reasoning"`
							ToolCalls        []struct {
								Index    *int   `json:"index"`
								ID       string `json:"id"`
								Function struct {
									Name      string `json:"name"`
									Arguments string `json:"arguments"`
								} `json:"function"`
							} `json:"tool_calls"`
						} `json:"delta"`
					} `json:"choices"`
				}
				if json.Unmarshal([]byte(payload), &chunk) != nil {
					continue
				}
				if chunk.Model != "" {
					usage.Model = chunk.Model
				}
				if chunk.Usage.PromptTokens > 0 || chunk.Usage.CompletionTokens > 0 || chunk.Usage.TotalTokens > 0 {
					prompt, completion, reasoning := usageFromOpenAI(chunk.Usage)
					usage.PromptTokens = prompt
					usage.CompletionTokens = completion
					usage.ReasoningTokens = reasoning
				}
				if len(chunk.Choices) == 0 {
					continue
				}
				d := chunk.Choices[0].Delta
				reasoning := d.ReasoningContent
				if reasoning == "" {
					reasoning = d.Reasoning
				}
				if reasoning != "" {
					turn.ReasoningContent += reasoning
					if handlers.OnReasoning != nil {
						if err := handlers.OnReasoning(reasoning); err != nil {
							return turn, usage, err
						}
					}
				}
				if d.Content != "" {
					turn.Content += d.Content
					if handlers.OnContent != nil {
						if err := handlers.OnContent(d.Content); err != nil {
							return turn, usage, err
						}
					}
				}
				for _, tc := range d.ToolCalls {
					idx := 0
					if tc.Index != nil {
						idx = *tc.Index
					}
					toolAcc.apply(idx, tc.ID, tc.Function.Name, tc.Function.Arguments)
				}
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				turn.ToolCalls = toolAcc.result()
				return turn, usage, nil
			}
			return ChatTurn{}, UsageMeta{}, readErr
		}
	}
}

func (c *Client) postChatTurn(ctx context.Context, profile cfg.LLMProfile, body map[string]any) (ChatTurn, UsageMeta, error) {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, profile.BaseURL+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return ChatTurn{}, UsageMeta{}, err
	}
	req.Header.Set("Authorization", "Bearer "+profile.APIKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return ChatTurn{}, UsageMeta{}, err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		return ChatTurn{}, UsageMeta{}, fmt.Errorf("llm status %d (profile %q): %s", res.StatusCode, profile.ID, string(data))
	}

	var parsed struct {
		Model   string `json:"model"`
		Usage   openAIUsage
		Choices []struct {
			Message struct {
				Content          *string `json:"content"`
				ReasoningContent *string `json:"reasoning_content"`
				ToolCalls        []struct {
					ID       string `json:"id"`
					Type     string `json:"type"`
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return ChatTurn{}, UsageMeta{}, err
	}
	if len(parsed.Choices) == 0 {
		return ChatTurn{}, UsageMeta{}, fmt.Errorf("empty llm response (profile %q)", profile.ID)
	}
	msg := parsed.Choices[0].Message
	turn := ChatTurn{}
	if msg.Content != nil {
		turn.Content = *msg.Content
	}
	if msg.ReasoningContent != nil {
		turn.ReasoningContent = *msg.ReasoningContent
	}
	for _, tc := range msg.ToolCalls {
		if tc.Function.Name == "" {
			continue
		}
		turn.ToolCalls = append(turn.ToolCalls, ToolCall{
			ID:        tc.ID,
			Name:      tc.Function.Name,
			Arguments: tc.Function.Arguments,
		})
	}
	turn.ToolCalls = EnsureToolCallIDs(turn.ToolCalls)
	model := parsed.Model
	if model == "" {
		model = profile.Model
	}
	prompt, completion, reasoning := usageFromOpenAI(parsed.Usage)
	return turn, UsageMeta{
		Model: model, ProfileID: profile.ID,
		PromptTokens: prompt, CompletionTokens: completion, ReasoningTokens: reasoning,
	}, nil
}

func MaxToolCallRounds() int { return maxToolCallRounds }
