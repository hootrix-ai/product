package skills

import (
	"net/http"

	"github.com/gin-gonic/gin"

	skillconstants "hootrix-main-backend/constants/skills"
	"hootrix-main-backend/controller"
)

type SkillsAPIV1Controller struct{}

func NewSkillsAPIV1Controller() *SkillsAPIV1Controller {
	return &SkillsAPIV1Controller{}
}

// skills 分类
func (SkillsAPIV1Controller) GetCategories(c *gin.Context) {
	controller.AbortWithResultAndStatus(c, http.StatusOK, gin.H{"categories": skillconstants.All()})
}
