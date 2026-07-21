package envcfg

// PostgreSQLSettings holds resolved PostgreSQL connection parameters.
type PostgreSQLSettings struct {
	Host     string
	Port     int
	Username string
	Password string
	DBName   string
	SSLMode  string
}

// LoadPostgreSQLSettings reads pgsql.toml with MAIN_* env overrides (stack.env 请只用 MAIN_PG_*)。
// 本地 .env 仍兼容 PG_* / HOOTRIX_PG_* 别名。
func LoadPostgreSQLSettings() PostgreSQLSettings {
	port := EnvOrConfigInt("pgsql.PostgreSQL.Port", "MAIN_PG_PORT", "HOOTRIX_PG_PORT", "PG_PORT")
	if port <= 0 {
		port = 5432
	}
	ssl := EnvOrConfig("pgsql.PostgreSQL.SSLMode", "MAIN_PG_SSLMODE", "HOOTRIX_PG_SSLMODE", "PG_SSLMODE")
	if ssl == "" {
		ssl = "disable"
	}
	return PostgreSQLSettings{
		Host:     EnvOrConfig("pgsql.PostgreSQL.Host", "MAIN_PG_HOST", "HOOTRIX_PG_HOST", "PG_HOST"),
		Username: EnvOrConfig("pgsql.PostgreSQL.Username", "MAIN_PG_USER", "HOOTRIX_PG_USER", "PG_USER"),
		Password: EnvOrConfig("pgsql.PostgreSQL.Password", "MAIN_PG_PASSWORD", "HOOTRIX_PG_PASSWORD", "PG_PASSWORD"),
		DBName:   EnvOrConfig("pgsql.PostgreSQL.DBName", "MAIN_PG_DB", "HOOTRIX_PG_DB", "PG_DB", "PG_DBNAME"),
		Port:     port,
		SSLMode:  ssl,
	}
}
