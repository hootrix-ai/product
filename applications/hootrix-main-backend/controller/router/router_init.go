package router

import (
	"github.com/gin-gonic/gin"

	"hootrix-main-backend/controller/middleware"
)

/*
   Author : lucbine
   DateTime : 2024/3/4
   Description :
*/

const (
	NoAuthGroup = "no_auth"
)

func Init(r *gin.Engine) {

	// 初始化通用中间件
	r.Use(middleware.MainSiteBrowserCORS())
	r.Use(middleware.RequestID())

	// 初始化通用路由
	RegisterHealthRoutes(r)

	RegisterSiteV1API(r)

	// 初始化技能路由
	RegisterSkillsV1API(r)
}
