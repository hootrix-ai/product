package bootstrap

import (
	"fmt"
	"log"
	"strings"
	"sync"

	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/internal/logger"
	"hootrix-main-backend/internal/resource"
	"hootrix-main-backend/model"
	"hootrix-main-backend/service/sage"
	"hootrix-main-backend/service/sage/job"
)

var (
	initOnce sync.Once
	initDone bool
)

func isPostgresDriver(driver string) bool {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "postgres", "postgresql", "pgsql":
		return true
	default:
		return false
	}
}

func requirePostgresDriver(driver string) {
	if isPostgresDriver(driver) {
		return
	}
	panic(fmt.Sprintf(
		"main-site backend requires PostgreSQL (app.Database.Driver=postgres); got %q — legacy MySQL user/tool tables were removed",
		driver,
	))
}

/*
   Author : lucbine
   DateTime : 2024/3/30
   Description :
*/

// 解析配置文件
func ServiceInit(runEnv string) error {
	// 解析配置文件
	config.Parse(runEnv)

	// 设置配置变化回调
	config.SetConfigChangeCallback(OnConfigChange)

	// 启动配置监控
	if err := config.StartWatch(); err != nil {
		log.Printf("启动配置监控失败: %v", err)
		// 不返回错误，允许程序继续运行
	}

	// 初始化服务
	MustInit()

	return nil
}

func MustInit() {
	initOnce.Do(func() {
		log.Println("开始初始化服务...")

		// 业务初始化日志
		log.Println("初始化logger...")
		if err := logger.Init(); err != nil {
			log.Printf("logger init failed: %v", err)
			panic(err)
		}
		log.Println("logger初始化成功")

		// 初始化DB — 主站仅支持 PostgreSQL
		log.Println("初始化数据库...")
		dbDriver := config.GetString("app.Database.Driver")
		log.Printf("数据库驱动: %s", dbDriver)
		requirePostgresDriver(dbDriver)
		log.Println("初始化PostgreSQL...")
		resource.InitPostgreSQL()
		log.Println("PostgreSQL初始化成功")

		// 初始化Redis
		log.Println("初始化Redis...")
		resource.InitRedis()
		log.Println("Redis初始化成功")

		if isPostgresDriver(dbDriver) {
			log.Println("Migrating main-site schema (users, workspaces, api_keys)...")
			if err := model.MigrateMainSiteModelsWithSeed(resource.DB); err != nil {
				log.Printf("MigrateMainSiteModels failed: %v", err)
				panic(err)
			}
			log.Println("Main-site schema OK")
		}

		startCreditMaintenanceLoops()
		job.StartAsynqWorker(sage.LoadConfig())

		log.Println("所有服务初始化完成")
		initDone = true
	})
}

// 配置变化回调函数
func OnConfigChange(configName string) {
	log.Printf("配置已更新: %s", configName)

	// 根据不同的配置类型执行相应的重载逻辑
	switch configName {
	case "app":
		// 应用配置更新，可以在这里处理应用级别的配置变化
		log.Println("应用配置已更新")
	case "pgsql":
		// PostgreSQL数据库配置更新，重新初始化数据库连接
		log.Println("PostgreSQL数据库配置已更新，重新初始化数据库连接")
		resource.InitPostgreSQL()
	case "redis":
		// Redis配置更新，重新初始化Redis连接
		log.Println("Redis配置已更新，重新初始化Redis连接")
		resource.InitRedis()
	case "logger":
		// 日志配置更新，重新初始化日志
		log.Println("日志配置已更新，重新初始化日志")
		logger.Init()
	case "all":
		// 所有配置更新，重新初始化所有服务
		log.Println("所有配置已更新，重新初始化所有服务")
		// 重置初始化状态，允许重新初始化
		initDone = false
		initOnce = sync.Once{}
		MustInit()
	default:
		log.Printf("未知配置类型: %s", configName)
	}
}
