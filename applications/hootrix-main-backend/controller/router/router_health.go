package router

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"hootrix-main-backend/internal/resource"
)

// RegisterHealthRoutes 进程存活与依赖就绪探针（§0.3、§14）。
func RegisterHealthRoutes(r *gin.Engine) {
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	r.GET("/readyz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		checks := gin.H{}
		ready := true

		if resource.DB != nil {
			sqlDB, err := resource.DB.DB()
			if err != nil {
				ready = false
				checks["database"] = gin.H{"ok": false, "error": err.Error()}
			} else if err := sqlDB.PingContext(ctx); err != nil {
				ready = false
				checks["database"] = gin.H{"ok": false, "error": err.Error()}
			} else {
				checks["database"] = gin.H{"ok": true}
			}
		} else {
			ready = false
			checks["database"] = gin.H{"ok": false, "error": "database not initialized"}
		}

		if resource.Redis != nil {
			if err := resource.Redis.Ping(ctx).Err(); err != nil {
				ready = false
				checks["redis"] = gin.H{"ok": false, "error": err.Error()}
			} else {
				checks["redis"] = gin.H{"ok": true}
			}
		} else {
			ready = false
			checks["redis"] = gin.H{"ok": false, "error": "redis not initialized"}
		}

		status := http.StatusOK
		if !ready {
			status = http.StatusServiceUnavailable
		}

		bodyStatus := "not_ready"
		if ready {
			bodyStatus = "ready"
		}

		c.JSON(status, gin.H{
			"status": bodyStatus,
			"checks": checks,
		})
	})
}
