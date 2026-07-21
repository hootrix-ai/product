package runtime

import "strings"

func scopedAgentID(chatCtx ChatContext) string {
	if chatCtx.LocalContext == nil {
		return ""
	}
	v, _ := chatCtx.LocalContext["agent_id"].(string)
	return strings.TrimSpace(v)
}

func isScopedChat(chatCtx ChatContext) bool {
	return chatCtx.TraceID != "" || chatCtx.ThreadKey != "" || scopedAgentID(chatCtx) != ""
}
