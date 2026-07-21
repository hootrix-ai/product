# Main Frontend 环境（`env/<name>.env`）

Next 公网变量由启动脚本加载 `env/<name>.env` 并 `export`（见 `scripts/_hootrix-env.sh`）。

## 环境定义

| 环境 | 文件 | 典型场景 |
|------|------|----------|
| `dev` | `dev.env` | 本机 `http://127.0.0.1:9822` |
| `prod` | `prod.env` | 生产 `https://hootrix.com` |
| `test` | `test.env` | 测试 `https://test.hootrix.ai` |

兼容旧名：`local`→`dev`，`cloud`→`prod`，`cloud-test`→`test`。

## 用法

```bash
./scripts/dev-main-frontend.sh              # 默认 dev
./scripts/dev-main-frontend.sh test
HOOTRIX_STACK_ENV=prod ./scripts/start-local-stack.sh
HOOTRIX_MAIN_FRONTEND_ENV=prod pnpm build
```
