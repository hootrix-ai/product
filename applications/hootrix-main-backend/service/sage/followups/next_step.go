package followups

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"hootrix-main-backend/service/sage/stream"
	"hootrix-main-backend/service/sage/turn"
)

var casualUserMsgRE = regexp.MustCompile(`(?i)^(?:hi|hello|hey|thanks|thank you|thx|ok|okay|好的|谢谢|你好|嗨|在吗|嗯|哦)[!.?？!。]*$`)

// ShouldSkipNextStep reports whether next-step chips should not run for this turn.
func ShouldSkipNextStep(userMsg, answerText string) bool {
	userMsg = strings.TrimSpace(userMsg)
	answerText = strings.TrimSpace(answerText)
	if userMsg == "" || answerText == "" {
		return true
	}
	if utf8.RuneCountInString(userMsg) <= 8 && casualUserMsgRE.MatchString(userMsg) {
		return true
	}
	return false
}

// BuildNextStepPrompt builds the LLM prompt for session-specific next-step chips.
func BuildNextStepPrompt(locale, scopeHint, userMsg, answerText string) string {
	zh := locale == "zh-CN" || locale == "zh"
	trimmedAnswer := answerText
	if utf8.RuneCountInString(trimmedAnswer) > 6000 {
		trimmedAnswer = TruncateRunes(trimmedAnswer, 6000) + "…"
	}
	if zh {
		return fmt.Sprintf(`你是 Sage 会话助手。根据「用户提问」和「助手回复」，生成 2–4 条用户可能想继续追问的 chip；若与提问无关或没有合适追问，返回空数组 []。

会话 scope（如有）：
%s

用户提问：
%s

助手回复：
%s

要求：
- 每条 chip 必须紧扣用户提问的主题，是对该问题的自然延伸或深化
- 禁止泛化追问（如「还有什么问题」「需要更多帮助吗」）
- 若用户只是寒暄/致谢，或回复已完全闭环、没有合理追问，返回 []
- 输出 JSON 数组：[{"label":"≤40字短标签","message":"完整问句"}]
- label 与 message 均必填；message 必须是完整问句并以 ？ 结尾
- 最多 %d 条；只输出 JSON，无其他文字`, scopeHint, userMsg, trimmedAnswer, MaxFollowUps)
	}
	return fmt.Sprintf(`You are Sage. From the user question and assistant reply, suggest 2–4 follow-up chips the user might ask next; return [] when none are relevant.

Session scope (if any):
%s

User question:
%s

Assistant reply:
%s

Rules:
- Each chip must stay on the same topic as the user question — a natural extension or deeper ask
- No generic prompts ("anything else?", "need more help?")
- Return [] for greetings/thanks or when the reply already fully closes the thread
- Output JSON array: [{"label":"short label ≤40 chars","message":"full question"}]
- Both label and message required; message must be a complete question ending with ?
- At most %d items; JSON only, no other text`, scopeHint, userMsg, trimmedAnswer, MaxFollowUps)
}

// ParseNextStepItems converts LLM JSON into follow-up chips.
func ParseNextStepItems(raw string, locale string) []stream.FollowUp {
	items, err := ParseRefinedJSON(raw)
	if err != nil || len(items) == 0 {
		return nil
	}
	var out []stream.FollowUp
	for i, item := range items {
		if len(out) >= MaxFollowUps {
			break
		}
		msg := strings.TrimSpace(item.Message)
		if msg == "" {
			msg = strings.TrimSpace(item.Label)
		}
		if !IsValidQuestion(msg) {
			continue
		}
		label, message := LabelAndMessage(msg)
		if item.Label != "" && utf8.RuneCountInString(item.Label) <= maxFollowUpLabelRunes {
			label = strings.TrimSpace(item.Label)
		}
		out = append(out, stream.FollowUp{
			ID:      fmt.Sprintf("next-step-%d", i),
			Label:   label,
			Kind:    "send",
			Message: message,
			Intent:  turn.ClassifyIntent(message, ""),
			Source:  "next_step",
		})
	}
	if len(out) == 0 {
		return nil
	}
	return Dedupe(out)
}
