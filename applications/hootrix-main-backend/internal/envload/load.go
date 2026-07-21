package envload

import (
	"log"
	"os"
	"path/filepath"

	"github.com/subosito/gotenv"
)

// Load reads .env from the main-backend project root (does not overwrite existing env).
func Load() {
	for _, p := range candidatePaths() {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if err := gotenv.Load(p); err != nil {
			log.Printf("[envload] %s: %v", p, err)
			return
		}
		log.Printf("[envload] loaded %s", p)
		return
	}
}

func candidatePaths() []string {
	wd, err := os.Getwd()
	if err != nil {
		return []string{".env"}
	}
	return []string{
		filepath.Join(wd, ".env"),
		filepath.Join(wd, "applications", "hootrix-main-backend", ".env"),
	}
}
