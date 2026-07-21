# Main Backend 配置环境（`-env <name>`）

启动参数 `-env` 对应本目录子文件夹名；`config.Parse` 加载 `conf/<name>/*.toml`。

## 环境定义

| `-env` | 说明 | 典型场景 |
|--------|------|----------|
| `dev` | 开发环境 | `go run . -env dev`、`start-local-stack` |
| `prod` | 生产环境 | 线上 `hootrix.com` |
| `test` | 测试环境 | 线上 `test.hootrix.ai` |

兼容旧名：`local`→`dev`，`cloud`→`prod`，`cloud-test`→`test`。

Docker 全栈容器内仍使用 `docker-prod`（由 `stack.env` 环境变量覆盖 TOML）。

## 与全栈脚本的关系

`HOOTRIX_STACK_ENV=dev|prod|test` 经 `scripts/_hootrix-env.sh` 映射各组件：

- `dev` → 主站 `dev`、收集器 `dev`、前端 `env/dev.env`
- `prod` → 主站 `prod`、收集器 `prod`、前端 `env/prod.env`
- `test` → 主站 `test`、收集器 `test`、前端 `env/test.env`

## 环境变量（覆盖 TOML，适合 Docker / 云托管）

优先级：**环境变量 > `conf/<env>/*.toml`**。`HOOTRIX_*` 与 `PG_*` / `REDIS_*` 等价组中，前者优先。

### PostgreSQL（`pgsql.toml`）

| 环境变量 | TOML 键 |
|----------|---------|
| `HOOTRIX_PG_HOST` / `PG_HOST` | `pgsql.PostgreSQL.Host` |
| `HOOTRIX_PG_PORT` / `PG_PORT` | `pgsql.PostgreSQL.Port` |
| `HOOTRIX_PG_USER` / `PG_USER` | `pgsql.PostgreSQL.Username` |
| `HOOTRIX_PG_PASSWORD` / `PG_PASSWORD` | `pgsql.PostgreSQL.Password` |
| `HOOTRIX_PG_DB` / `PG_DB` / `PG_DBNAME` | `pgsql.PostgreSQL.DBName` |
| `HOOTRIX_PG_SSLMODE` / `PG_SSLMODE` | 连接 `sslmode`（默认 `disable`） |

### Redis（`redis.toml`，支持 `[Redis]` 与 legacy `[Conn]`）

| 环境变量 | TOML 键 |
|----------|---------|
| `HOOTRIX_REDIS_HOST` / `REDIS_HOST` | `Host` |
| `HOOTRIX_REDIS_PORT` / `REDIS_PORT` | `Port` |
| `HOOTRIX_REDIS_PASSWORD` / `REDIS_PASSWORD` | `Password` |
| `HOOTRIX_REDIS_USERNAME` / `REDIS_USERNAME` | `Username` |
| `HOOTRIX_REDIS_DB` / `REDIS_DB` | `DB` |

### SMTP（`app.toml` `[MainSite.SMTP]`）

| 环境变量 | 说明 |
|----------|------|
| `HOOTRIX_SMTP_ENABLED` | `true` / `false` |
| `HOOTRIX_SMTP_PROVIDER` | 预设：`qq`（QQ 邮箱）、`aliyun`（阿里企业邮箱）；未填 `SMTPServer` 时自动填充主机 |
| `HOOTRIX_SMTP_SERVER` | SMTP 主机（覆盖预设） |
| `HOOTRIX_SMTP_PORT` | SSL 端口（默认 465） |
| `HOOTRIX_SMTP_PORT_TLS` | STARTTLS 端口（默认 587） |
| `HOOTRIX_SMTP_SENDER` | 发件邮箱地址 |
| `HOOTRIX_SMTP_AUTH_CODE` | 授权码 / 密码 |
| `HOOTRIX_SMTP_SENDER_NAME` | 发件人显示名（默认 `Hootrix`） |

TOML 示例（阿里企业邮箱，仅需填 Provider 与账号）：

```toml
[MainSite.SMTP]
Enabled = true
Provider = "aliyun"
Sender = "noreply@yourdomain.com"
AuthCode = "邮箱密码或客户端安全密码"
SenderName = "Hootrix"
```
