package resource

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"

	"hootrix-main-backend/internal/envcfg"
)

/*
   Author : lucbine
   DateTime : 2024/4/21
   Description :
*/

var DB *gorm.DB

type DBDebugLog struct {
}

func (D DBDebugLog) Printf(s string, i ...interface{}) {

}

// InitPostgreSQL 初始化PostgreSQL连接
func InitPostgreSQL() {
	pg := envcfg.LoadPostgreSQLSettings()

	// 空密码时不要写 `password= `（等号后空格再接 dbname），否则部分 pgx 会把 ` dbname=…` 吞进 password，dbname 丢失后服务器会选用与 user 同名的库。
	var conn string
	if pg.Password != "" {
		conn = fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=Asia/Shanghai",
			pg.Host, pg.Username, pg.Password, pg.DBName, pg.Port, pg.SSLMode,
		)
	} else {
		conn = fmt.Sprintf(
			"host=%s user=%s dbname=%s port=%d sslmode=%s TimeZone=Asia/Shanghai",
			pg.Host, pg.Username, pg.DBName, pg.Port, pg.SSLMode,
		)
	}

	dialector := postgres.Open(conn)

	dbLogger := logger.New(
		&DBDebugLog{},
		logger.Config{
			LogLevel: logger.Info,
			Colorful: false,
		},
	)

	db, err := gorm.Open(dialector, &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true, // 表名不使用复数
			TablePrefix:   "",   // 表名前缀
		},
		Logger: dbLogger,
	})

	if err != nil {
		panic(err)
	}

	DB = db
}
