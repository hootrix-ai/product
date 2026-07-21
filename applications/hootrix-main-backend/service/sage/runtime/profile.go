package runtime

import "hootrix-main-backend/service/sage/cfg"

func (a *Agent) resolveProfile(chatCtx ChatContext) cfg.LLMProfile {
	p, err := a.cfg.ResolveProfile(chatCtx.ModelProfileID)
	if err != nil {
		return cfg.LLMProfile{Model: a.cfg.LLMModel}
	}
	return p
}
