package runtime

import (
	"strings"
)

func contextualFallbackAnswer(chatCtx ChatContext, userMsg string, meta *StreamMeta) string {
	zh := chatCtx.Locale == "zh-CN" || chatCtx.Locale == "zh"
	if messageContainsHTTPURL(userMsg) {
		if meta != nil {
			if step := meta.FindStep("fetch_url"); step != nil {
				switch step.Status {
				case "failed":
					if zh {
						return "网页抓取失败，可能是链接无法访问、需要登录，或服务器出站网络受限。请确认 URL 可公开访问后重试，或直接描述你想了解的内容。"
					}
					return "I couldn't fetch that web page — the URL may be unreachable, require sign-in, or outbound network may be blocked. Retry with a public URL or describe what you need."
				case "done":
					if zh {
						return "我已经抓取了网页内容，但没能整理成清晰的回答。你可以换个问法，或说明想了解的具体配置项（例如 models、providers）。"
					}
					return "I fetched the page but couldn't turn it into a clear answer. Try rephrasing or name the specific topic you care about (e.g. models, providers)."
				}
			}
		}
		if zh {
			return "我暂时无法从该链接获取或整理内容。请直接描述你想了解的问题，我会尽量根据已知信息回答。"
		}
		return "I couldn't retrieve or summarize that link right now. Describe what you want to know and I'll answer from available knowledge."
	}
	return genericFallbackAnswer(chatCtx.Locale)
}

func genericFallbackAnswer(locale string) string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return "我已完成处理，但未能生成清晰的文字回复。请换一种问法，或补充更多上下文。"
	}
	return "I finished processing but couldn't produce a clear reply. Try rephrasing or add more context."
}

// suppressAnswerStreamEvents wraps SSE emitters so LLM drafts stay server-side until finalize.
func suppressAnswerStreamEvents(onEvent func(string, any) error) func(string, any) error {
	if onEvent == nil {
		return nil
	}
	return func(event string, data any) error {
		switch event {
		case "text_delta", "delta", "text_reset", "text_set":
			return nil
		}
		return onEvent(event, data)
	}
}

func syncClientAnswer(onEvent func(string, any) error, state *streamRoundState, text string) error {
	final := strings.TrimSpace(text)
	if state == nil {
		if final == "" {
			return nil
		}
		return emitAnswerDeltas(onEvent, final)
	}
	rawBuffer := state.answerBuffer.String()
	liveClean := strings.TrimSpace(sanitizeAssistantAnswer(rawBuffer))

	if state.answerLiveOnClient {
		if needsAnswerRepublish(rawBuffer, final) {
			if err := republishSanitizedAnswer(onEvent, final); err != nil {
				return err
			}
			state.answerLiveOnClient = final != ""
			if final != "" {
				state.answerBuffer.Reset()
				state.answerBuffer.WriteString(final)
			}
			return nil
		}
		if final == liveClean {
			return nil
		}
		if err := publishAnswerToClient(onEvent, liveClean, final); err != nil {
			return err
		}
		state.answerLiveOnClient = final != ""
		if final != "" {
			state.answerBuffer.Reset()
			state.answerBuffer.WriteString(final)
		}
		return nil
	}
	if final != "" {
		if err := emitAnswerDeltas(onEvent, final); err != nil {
			return err
		}
		state.answerLiveOnClient = true
		state.answerBuffer.Reset()
		state.answerBuffer.WriteString(final)
	}
	return nil
}

// publishAnswerToClient updates visible answer incrementally instead of atomic text_set.
func publishAnswerToClient(onEvent func(string, any) error, previousVisible, final string) error {
	final = strings.TrimSpace(final)
	prev := strings.TrimSpace(previousVisible)
	if final == prev {
		return nil
	}
	if final == "" {
		return onEvent("text_reset", map[string]any{})
	}
	if prev != "" && strings.HasPrefix(final, prev) {
		suffix := final[len(prev):]
		if suffix == "" {
			return nil
		}
		return emitAnswerDeltas(onEvent, suffix)
	}
	if err := onEvent("text_reset", map[string]any{}); err != nil {
		return err
	}
	return emitAnswerDeltas(onEvent, final)
}
