package sage

import (
	"gorm.io/gorm"

	"hootrix-main-backend/service/sage/runtime"
)

// Module is the Sage agent boundary — embeddable in main-backend today,
// runnable as a standalone agent process later.
type Module struct {
	DB            *gorm.DB
	Config        Config
	scopeSessions *runtime.ScopeSessionCache
}

func NewModule(db *gorm.DB, cfg Config) *Module {
	if cfg.LLMBaseURL == "" && len(cfg.LLMProfiles) == 0 && cfg.CollectorBaseURL == "" {
		cfg = LoadConfig()
	}
	return &Module{DB: db, Config: cfg, scopeSessions: runtime.NewScopeSessionCache()}
}

func (m *Module) Runtime() *runtime.Agent {
	return runtime.NewAgent(m.DB, m.Config, m.scopeSessions)
}
