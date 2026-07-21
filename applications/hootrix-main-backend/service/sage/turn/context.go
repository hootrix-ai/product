package turn

// Context is the per-turn input assembled in the CONTEXT phase (START → ROUTER → CONTEXT).
type Context struct {
	OwnerUserID    string
	WorkspaceID    uint64
	UserID         uint64
	TraceID        string
	ThreadKey      string
	Locale         string
	ModelProfileID string
	LocalContext   map[string]any
	Intent         string
	FollowUp       bool
	ConversationID string
	MessageID      uint64
}

func (c Context) Scoped() bool {
	if c.TraceID != "" || c.ThreadKey != "" {
		return true
	}
	if c.LocalContext == nil {
		return false
	}
	v, _ := c.LocalContext["agent_id"].(string)
	return v != ""
}
