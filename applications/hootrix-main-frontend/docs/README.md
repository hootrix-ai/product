# Hootrix 文档

本目录为 [Mintlify](https://mintlify.com) 用户文档，内容与主站/控制台产品话术一致。

## 文档结构

| 分组 | 页面 |
|------|------|
| **Overview / 概览** | 产品愿景、治理闭环（感知→推理→决策→动作）、Connect → Observe → Improve |
| **Getting Started / 快速开始** | 注册与 API Key → 安装 OpenClaw 插件 → 控制台与实例 |
| **Trace Analysis / Trace 分析** | 指标总览与 Trace 列表、Span 详情视图 |
| **Ask Sage** | 内置 AI 治理助手 |
| **Billing & Credits / 计费** | 积分套餐、Span/Sage 扣费、使用历史 |
| **Account / 账号** | 资料、API Key、推荐计划 |

中英文双语，配置见 [`docs.json`](./docs.json)。

## 独立域名部署（`docs.hootrix.com`）

生产文档站使用独立域名 `https://docs.hootrix.com`（根路径部署，无需子路径前缀）。主站 `hootrix.com/docs` 会 301 跳转至文档域名。

| 环境 | `NEXT_PUBLIC_DOCS_URL` | 说明 |
|------|------------------------|------|
| 本地 `mint dev` | `http://127.0.0.1:9825` | 根路径 |
| 生产 Docker | `https://docs.hootrix.com` | Nginx 反代 `main-docs :9825` |
| 测试 Docker | `https://test.doc.hootrix.ai` | 独立子域，根路径 |

构建与运行时流程（见 `Dockerfile.main-docs`）：

1. `mint export` — 静态导出
2. `scripts/patch-mintlify-export.mjs` — 禁用 HotReloader socket、隐藏搜索 UI、阻止 `/_mintlify/api/user` CLI 探测

生产文档站不提供 Mintlify 全文搜索，无需 `mint login` 或 `MINTLIFY_*` 配置。

修改文档公网地址只需改 `stack.env` 的 `NEXT_PUBLIC_DOCS_URL`，重启 `main-docs` 即可。

## 关键产品术语

- **Thread → Trace → Span** — 控制台数据模型（会话 → 单次运行 → 单步）
- **Collector** — 接收插件上报的 API（云端 `https://trace.hootrix.com`）
- **Trace 控制台** — [hootrix.com/app](https://hootrix.com/app)
- **主站** — [hootrix.com](https://hootrix.com)（账号、Billing、API Keys）

## 本地预览

```bash
pnpm docs:dev
```

## Docker 部署

文档已纳入全栈 Compose（`main-docs` 服务）：镜像由 CI 构建（`mint export` 静态导出），容器内 Node 监听 `:9825`，生产由宿主机 Nginx 反代 `docs.hootrix.com`。详见 [`deployments/README.md`](../../../deployments/README.md)。

```bash
# 本地构建
docker build -f deployments/docker/Dockerfile.main-docs -t hootrix/main-docs:local .
```

## 内部规格

| 文档 | 说明 |
| --- | --- |
| [产品与技术设计](./main-site/product-and-technical-design.md) | 工程向需求与验收标准 |
| [对外叙事（中文）](./zh/main-site/external-narrative.md) | GTM / 官网 / 融资话术底稿 |
| [External narrative (EN)](./main-site/external-narrative.md) | Brand narrative and messaging (English) |

以上页面不在公开 Mintlify 导航中。
