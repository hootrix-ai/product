package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tylerb/graceful"

	"hootrix-main-backend/bootstrap"
	"hootrix-main-backend/controller/router"
	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/envload"
	"hootrix-main-backend/internal/logger"
	"hootrix-main-backend/internal/validator"
	"hootrix-main-backend/service/sitemail"
	"hootrix-main-backend/service/siteloginotp"
)

var (
	// API 服务运行环境
	RunEnv  = flag.String("env", "local", "config env under conf/ (local|cloud)")
	RunPort = flag.Int("port", 0, "HTTP listen port; overrides app.toml HTTPServer.Listen (0 = use config or HOOTRIX_MAIN_API_LOCAL_PORT)")
)

func main() {
	// 解析命令行参数
	flag.Parse()
	envload.Load()

	log.Println("current use env : ", *RunEnv)

	// 初始化配置和服务
	err := bootstrap.ServiceInit(*RunEnv)
	if err != nil {
		log.Fatalf("bootstrap service init failed: %v", err)
	}

	// 初始化验证器
	validator.RegisterValidatorAndTrans()

	config.ApplyListenPortOverride(*RunPort, "HOOTRIX_MAIN_API_LOCAL_PORT")

	log.Println("所有服务初始化完成")

	apiPublic := config.GetString("app.MainSite.PublicAPIBaseURL")
	if apiPublic != "" {
		log.Printf("MainSite PublicAPIBaseURL: %s", apiPublic)
	}
	log.Printf("Login email: smtp_configured=%v dev_otp_fallback=%v (conf env=%s)",
		sitemail.Configured(), siteloginotp.ExposeLoginOtpDev(), config.GetEnv())

	// 启动HTTP服务器
	startHTTPServer()
}

func startHTTPServer() {
	// 创建Gin引擎
	apiHandler := gin.Default()
	router.Init(apiHandler)

	// 创建HTTP服务器
	server := &graceful.Server{
		Timeout: 10 * time.Second,
		Server: &http.Server{
			Addr:    config.GetString("app.HTTPServer.Listen"),
			Handler: apiHandler,
		},
	}

	log.Printf("Starting HTTP server on %s", config.GetString("app.HTTPServer.Listen"))

	// 启动服务器（支持平滑重启）
	if err := server.ListenAndServe(); err != nil {
		log.Printf("HTTP server failed: %v", err)
	}

	// 服务器关闭时的清理工作
	log.Println("Shutting down server...")

	// 日志刷到磁盘
	if logger.Logger != nil {
		if err := logger.Logger.Sync(); err != nil {
			log.Printf("logger sync failed: %v", err)
		}
	}

	log.Println("Server shutdown complete")
}
