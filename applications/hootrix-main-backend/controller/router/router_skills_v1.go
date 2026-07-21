package router

import (
	"hootrix-main-backend/controller/skills"
	"hootrix-main-backend/internal/httpv1"

	"github.com/gin-gonic/gin"
)

// RegisterSiteV1API 主站 `/api/v1` 控制平面路由（§9.2）。
func RegisterSkillsV1API(r *gin.Engine) {
	v1 := r.Group("/api/v1/skills")
	v1.Use(httpv1.AcceptLanguage())

	c := skills.NewSkillsAPIV1Controller()

	v1.GET("/categories", c.GetCategories)
}
