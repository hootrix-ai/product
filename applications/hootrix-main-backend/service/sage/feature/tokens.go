package feature

import (
	"encoding/json"
)

func EstimateTokens(payload any) int {
	var text string
	switch v := payload.(type) {
	case string:
		text = v
	default:
		b, err := json.Marshal(v)
		if err != nil {
			text = ""
		} else {
			text = string(b)
		}
	}
	if len(text) == 0 {
		return 0
	}
	return len(text) / 4
}
