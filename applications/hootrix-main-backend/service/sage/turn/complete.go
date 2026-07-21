package turn

// CompletePayload is the runtime TURN_COMPLETE SSE done event (controller may extend).
type CompletePayload struct {
	MessageID      string  `json:"message_id,omitempty"`
	ConversationID string  `json:"conversation_id,omitempty"`
	Persisted      bool    `json:"persisted"`
	CreditsCharged float64 `json:"credits_charged,omitempty"`
}
