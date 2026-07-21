# Crabagent

OpenClaw 旁路 **Trace 采集**、**Collector** 与 **Web 控制台** monorepo。规格见 `docs/`。

## 包结构

| 路径 | 说明 |
|------|------|
| `plugins/openclaw-hootrix-trace` | 独立 npm 插件，经 `plugins.load.paths` 加载 |
| `iseeagentc` | Go Collector / 观测 API（Web 默认对接），默认监听 **8087** |
| `applications/hootrix-trace-frontend` | Next.js 控制台骨架（next-intl 中/英） |
| `applications/hootrix-trace-collector` | Go Collector（PostgreSQL OLTP + ClickHouse OLAP） |

## 开发

```bash
pnpm install --no-frozen-lockfile   # 若 CI 使用 frozen-lockfile，本地首次也需更新 lock
pnpm dev             # 仅 Web；默认请求直连 iseeagentc `http://127.0.0.1:8087`（见 `loadCollectorUrl`）。请先本地启动 Go：`cd iseeagentc && go run .`（或你的部署方式）
pnpm dev:web         # 同上
pnpm build
```

Collector 由 **`applications/hootrix-trace-collector`（Go）** 提供；OLTP 为 **PostgreSQL**（`conf/<env>/pgsql.toml`），OLAP 为 **ClickHouse**（`app.toml` 中 `ClickhouseURL`）。

### 清空本机 trace 数据

在 PostgreSQL 中 truncate 相关 `agent_*` 表，或重建数据库；ClickHouse 侧可 `TRUNCATE` 镜像表。操作前请停掉 collector。

### Trace 列表：按「会话」一行

`GET /v1/traces` 按 **会话线程** 聚合，线程键 `thread_key` = `session_key` → 否则 `session_id` → 否则 `trace_root_id`。同一聊天里多条内部 `trace_root_id` 在详情页合并为 **一条时间线**；实时流 `GET /v1/traces/:threadKey/stream` 也按 `thread_key` 扇入。每条事件仍保留 `trace_root_id` 供开发排查。事件含 **`agent_id`**（OpenClaw 配置里的 agent 名，如 `main`；或由 `session_key` 的 `agent:<id>:` 段推断）。

### 一键写入 OpenClaw 配置（需你确认后执行）

先看将要合并的内容（不写盘）：

```bash
pnpm openclaw:merge-config
# 可选：export hootrix_collector_url=... CRABAGENT_COLLECTOR_API_KEY=...
```

确认无误后写入 `~/.openclaw/openclaw.json`（会先备份 `.bak.<时间戳>`）：

```bash
pnpm openclaw:merge-config -- --write
```

然后**请你本地重启 OpenClaw Gateway**。

Go Collector 示例：

```bash
cd applications/hootrix-trace-collector
go run . -env local
```

插件包 **不**将 `openclaw` 作为 npm 依赖安装（避免拉取完整 OpenClaw 树）；类型检查使用 `stub/openclaw-plugin-sdk-core.ts`。运行时由已安装的 OpenClaw 解析真实的 `openclaw/plugin-sdk/core`。

## 与全局 OpenClaw 联调

1. 类型检查：`pnpm --filter @hootrix/openclaw-hootrix-trace run typecheck`（可选）；宿主通常直接加载插件目录下的 `index.ts`。
2. 在 `~/.openclaw/openclaw.json` 中设置 `plugins.load.paths` 指向  
   `/Users/<you>/www/crabagent/plugins/openclaw-hootrix-trace`
3. 启用插件条目并配置，例如：

```json
{
  "plugins": {
    "load": {
      "paths": ["/absolute/path/to/crabagent/plugins/openclaw-hootrix-trace"]
    },
    "entries": {
      "openclaw-hootrix-trace": {
        "enabled": true,
        "hooks": {
          "allowConversationAccess": true
        },
        "config": {
          "collectorBaseUrl": "http://127.0.0.1:8087",
          "collectorApiKey": "dev-local-key"
        }
      }
    }
  }
}
```

4. 若你配置了 `plugins.allow`（非空白名单），必须把 **`openclaw-hootrix-trace`** 加进列表，否则工作区插件会被禁用；`pnpm openclaw:merge-config -- --write` 会自动追加。自 **OpenClaw 2026.4.23** 起，**非内置**插件必须在 `plugins.entries.openclaw-hootrix-trace.hooks` 中设置 **`allowConversationAccess: true`**，否则 `llm_input` / `llm_output` / `agent_end` 不会注册（合并脚本会写入该项）。
5. 启动 Collector（需与 `collectorApiKey` 一致，环境变量 `hootrix_api_key`）。
6. 重启 OpenClaw Gateway。

### 配置告警说明

- **`plugin id mismatch`**：清单 **`id`** 与包名推导的 **idHint** 须一致或符合 OpenClaw 兼容规则。本插件清单 id 为 **`openclaw-hootrix-trace`**（与 `@hootrix/openclaw-hootrix-trace` 的 unscoped 名相同）。`plugins.entries` 与 **`plugins.allow`**（若使用 allow）均使用 **`openclaw-hootrix-trace`**；合并脚本会移除旧的 **`crabagent-trace`** / **`openclaw-trace`**。
- **`definePluginEntry is not a function`**：插件已改为**不**从 `openclaw/plugin-sdk/core` 导入（避免网关 jiti 互操作问题），请更新 crabagent 代码后重启网关。
- **`not in allowlist`**：在 **`plugins.allow`** 中加入 **`openclaw-hootrix-trace`**，或重新运行合并脚本。

## 文档

- [文档索引](docs/README.md)
