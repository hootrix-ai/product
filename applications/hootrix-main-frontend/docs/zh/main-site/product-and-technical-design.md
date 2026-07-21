---
title: 主站 — 产品与技术设计
description: 营销主站、账号与租户、国际化、OAuth/SSO、Agent 分析等产品与技术规格（草案）。
---

# Hootrix 主站 — 产品与技术设计

> **状态**：草案；**§0** 整理为团队可直接用于开发、联调与验收的 **执行标准**。评审通过后可将 §0 冻结为 **Baseline**（在 **§17 修订记录** 登记版本号与日期）。  
> **范围**：面向公众的 **营销 / 产品主站** + **账号与租户入口**（类 [Comet Opik 主站](https://www.comet.com/site/) 的形态），与「Trace 数据面控制台」可同品牌、分应用演进。  
> **代码落位**：后端 `applications/hootrix-main-backend`，前端 `applications/hootrix-main-frontend`。

---

## 0. 执行标准（可交付与验收）

本节为 **规范性摘要**：与下文各章冲突时，以 **本节 + §9–§12** 为优先；产品细则以 **§5** 模块 ID 为需求索引。

### 0.1 用语强度（执行约定）

| 用语 | 含义 |
|------|------|
| **必须（MUST）** | 未满足则 **不合并主分支 / 不发布** 该里程碑。 |
| **应当（SHOULD）** | 默认遵守；有偏离须在 PR / ADR 说明理由与补救计划。 |
| **可以（MAY）** | 由迭代裁剪；不阻塞 MVP。 |

### 0.2 MVP 范围与阶段门禁（对齐 §15）

| 阶段 | 门禁（必须可演示或可自动化验证） |
|------|-----------------------------------|
| **P0** | 满足 **§0.3 P0 检查清单** 全部勾选。 |
| **P1** | Workspace 创建/邀请可用；**Workspace 级 API Key** 创建/吊销可用；asynq 邮件（验证/重置）**双语**可收信。 |
| **P2** | 企业 **SSO（OIDC）** 至少一条 E2E；**审计** 覆盖登录与密钥事件。 |
| **P4** | **§0.4 Agent 分析门禁** 全部满足（与 §5.8、§7.1 一致）。 |

### 0.3 P0 检查清单（主站 MVP — 执行用）

以下为 **MUST**，完成后在 PR 描述中粘贴勾选结果。

**国际化与营销**

- [ ] 全站 UI 仅 **`en`**、**`zh-CN`** 两语种；文案 **禁止** 硬编码长句（见 §6.1）。  
- [ ] 公开路由为 **`/[locale]/...`**；`/` **必须** 302 至合法 `locale`（§4、§4.1）。  
- [ ] `hreflang` + 双语种 **sitemap** 可生成（§5.1 M5）。  
- [ ] 前端请求带 **`Accept-Language`**，与当前 `locale` 一致（§9.1）。

**身份与账号**

- [ ] **邮箱+密码**：注册、验证邮件、登录、忘记密码（§5.2 A1/A3）。  
- [ ] **OAuth**：`github`、`google`、`wechat`、`feishu`、`dingtalk`、`douyin` 六渠道 **可配置开关**；启用则 **必须** 完成 E2E（§5.2 A0、§8.3）。  
- [ ] OAuth **`state`** **必须** 校验；`redirect_uri` **白名单**（§12）。  
- [ ] JWT：**access + refresh** 策略落地；**禁止** 日志输出 refresh 明文（§8.1、§12）。  
- [ ] 数据表：**`users`**（含 `locale`、`timezone` 等）、**`oauth_identities`** 已迁移并可写入（§10）。

**用户管理中心（最小集）**

- [ ] **`/[locale]/settings/profile`**：读改 `GET/PATCH /users/me`（§4、§9.2、§5.2.1 U1）。  
- [ ] **`/[locale]/settings/account`**：改密、换绑邮箱流程可跑通（§9.2、U2）。  
- [ ] **`/[locale]/settings/api-keys`**：对当前 Workspace **创建/列表/吊销** `.../workspaces/:id/api-keys`（§9.2、U4）。  

**工程与健康**

- [ ] API **版本前缀** `/api/v1`；错误体含 **稳定 `error.code`**（§9.1）。  
- [ ] **`GET /healthz`**、**`GET /readyz`**（依赖 PG+Redis）可用（§14）。  
- [ ] **CI**：前后端 **lint + unit test** 在默认分支为 **必过项**（§0.8）。

### 0.4 Agent 分析（P4）门禁 — 执行用

**MUST**（与 §7.1 数据验证约定一致）：

- [ ] 分析 Job：**创建 / 查询状态 / 取消** API 可用；asynq **独立队列** `trace_ai`（§9.2、§11）。  
- [ ] Worker **只读** Collector/Trace 数据面；**禁止** 把生产密钥写入 LLM 提示（§7）。  
- [ ] 输出经 **JSON Schema 校验**；**L2 文案不得覆盖 L1 数值**；无证据的 token 节省 **不得** 展示为事实（§7.1）。  
- [ ] 高危写操作 **不得** 默认自动执行（§7.1 操作分级）。

### 0.5 技术 MUST 清单（索引）

| 主题 | 必须项 | 详见 |
|------|--------|------|
| 技术栈 | 前端 Next+TS+Tailwind+shadcn+TanStack Query+Zustand；后端 Go+PG+Redis+asynq | §6 |
| 服务边界 | Trace 写入/查询在 Collector；主站为控制平面 + 分析编排 | §7 |
| REST | `Accept-Language`；`error.code` 稳定；Workspace 资源路径带 `:id` | §9 |
| 数据 | `api_keys` 仅存 **hash**；`oauth_identities` 唯一约束 | §10、§12 |
| 安全 | TLS、OAuth state、API Key 与密码不落日志 | §12 |

### 0.6 需求 ID → 规范章节（追溯矩阵）

| 域 | ID 前缀 | 规范章节 | 说明 |
|----|---------|----------|------|
| 营销 | M1–M6 | §5.1、§4、§4.1 | 含 SEO/i18n |
| 账号 / 组织 | A0–A7 | §5.2、§8–§10 | 含 OAuth/SSO |
| 用户中心 | U1–U8 | §5.2.1、§4、§9、§10 | Profile/Billing 等 |
| 数据面衔接 | D1–D3 | §5.3 | 与 trace 应用 |
| Agent 可视化 | V1–V5 | §5.5 | 与 trace-frontend 协同 |
| Agent 优化 | O1–O5 | §5.6 | |
| Agent 安全 | S1–S5 | §5.7、§8.4 | |
| AI Trace 分析 | T1–T8 | §5.8、§7.1–7.2、§9–§11 | |

**执行规则**：PR / Issue **应当** 标注至少一个上表需求 ID；无法对应则先补 §5 或 ADR。

### 0.7 契约与协作（SHOULD → 可升级为 MUST）

- **OpenAPI**：`hootrix-main-backend` **应当** 维护 `/api/v1` 的 **OpenAPI 3** 工件；`hootrix-main-frontend` **应当** 由契约生成或校验请求/响应类型。  
- **破坏性变更**：路径或 `error.code` 变更 **必须** 记修订记录并 bump **API 次版本**（如 `v1` → `v2`）或提供兼容期（在 PR 说明）。  
- **跨仓（trace-frontend / collector）**：接口变更 **必须** 在 PR 中 `@` 或链接对方维护者；**D1–D3** 为联调检查项。

### 0.8 质量门禁（CI / 合并策略）

| 门禁 | MUST/SHOULD |
|------|-------------|
| `pnpm` / `go test` 默认套件通过 | MUST（与仓库现有 CI 对齐） |
| Lint / format | MUST |
| 含 DB 迁移的 PR 附带 `migrate up/down` 说明 | SHOULD |
| 安全依赖扫描 | SHOULD（有则 MUST 处理高危） |

### 0.9 发版 / 迭代准入（复制到 Release Checklist）

- [ ] §0.3 或 §0.4 对应阶段清单已勾选并有证据（截图、E2E 链接、或 CI）。  
- [ ] 无 **P0** 安全项违反（§12）。  
- [ ] 配置与密钥 **未** 提交仓库；生产密钥来自环境/KMS（§13）。  
- [ ] **§17 修订记录** 已追加一行（摘要 + 可选版本号）。

### 0.10 文档地图（便于检索）

| 块 | 章节 | 内容 |
|----|------|------|
| 产品与叙事 | §1–§5 | 目的、品牌、定位、IA、功能模块 ID |
| 技术栈与架构 | §6–§8 | 前后端、拓扑、认证授权 |
| 接口与数据 | §9–§11 | REST、PG 模型、Redis/asynq |
| 安全与运维 | §12–§14 | 安全清单、部署、健康检查 |
| 计划与模板 | §15–§16 | 里程碑、附录填空 |
| 变更 | §17 | 修订记录 |

---

## 1. 文档目的

1. **执行与验收**以 **§0** 为最高优先级摘要；详细设计见后续章节。  
2. 对齐 **Hootrix 主站** 的定位、受众与首屏叙事。  
3. 给出 **信息架构（IA）** 与 **功能模块清单（可勾选迭代）**，便于你方填入 PRD 细节。  
4. 约定 **技术栈、服务边界、认证模型、API 风格** 与 **异步任务** 用法，减少前后端返工。  
5. 标明与仓库内 **Trace Collector / Trace 前端** 的协作关系，避免职责混淆。  
6. 细化 **Agent 可视化、成本/效率优化、安全执行** 三大能力，并规划 **「AI 分析 Agent Trace → 可验证建议 → 可调优操作」** 的下一迭代主轴。  
7. 约定主站 **多语言（i18n）** 第一版仅 **英文（`en`）** 与 **简体中文（`zh-CN`）**，覆盖 UI、SEO 元数据与 **用户触达类邮件**。  
8. 约定 **用户管理中心**：**Profile**、**Account/Security**、**Workspace API Key**、**Billing/用量** 等能力与路由/API 草案。

---

## 2. 品牌与叙事

### 2.1 品牌释义

- **Hootrix** = **Hoot** + **Metrics**（猫头鹰的「鸣叫 / 警觉」+ 可量化指标）  
- **一句话**：**Hootrix listens to everything your agents do.**  
  - 中文可译为：**Hootrix 倾听智能体的一举一动。**（你可替换为更贴近市场的版本）

### 2.2 Slogan（待你方定稿）

建议在主站 Hero 区只保留 **一条主 Slogan** + **一条副文案**。下列为占位选项，可二选一或改写：

| 类型 | 英文示例 | 中文示例 |
|------|-----------|-----------|
| 主 Slogan | *Observe. Understand. Improve every agent.* | *观测每一次推理，改进每一个智能体。* |
| 副文案 | *Traces, metrics, and experiments — in one place.* | *Trace、指标与实验 —— 一站汇聚。* |

> 定稿后请同步到前端 `metadata`、Open Graph 与邮件页脚。

### 2.3 与 Opik 主站的类比（非复制）

| 维度 | Opik / Comet 主站常见做法 | Hootrix 主站建议 |
|------|---------------------------|------------------|
| 首屏 | 产品价值 + CTA（注册 / 登录 / 文档） | 同上；强调 **Agent 可观测性** 差异化 |
| 转化 | Demo、客户 Logo、定价 | 按你方 GTM 填入；可先「联系我们」 |
| 产品入口 | 控制台子域或路径跳转 | 控制台 URL 可配置；登录后重定向 |

---

## 3. 产品定位

### 3.1 一句话定位

**Hootrix 是面向 AI Agent 与 LLM 应用的可观测与持续优化平台**：采集 Trace 与运行证据，在 **可视化** 上对齐团队心智模型，在 **优化** 上围绕「更少 token / 更短时延 / 更少返工」给出可验证改进，在 **安全执行** 上约束高风险工具调用与越权行为，并用 **AI 分析** 将原始 Trace 转为可执行建议（人审 + 数据验算）。

### 3.4 三大产品支柱（Agent 主线）

| 支柱 | 用户可感知价值 | 数据/技术依赖（摘要） |
|------|----------------|----------------------|
| **Agent 可视化** | 按会话 / Run / span 看清推理链、工具调用、分支与失败；支持对比与标注 | Trace 模型、时间线 UI、DAG/序列图（与 `hootrix-trace-frontend` 协同） |
| **Agent 优化（成本 + 效率）** | 识别冗余上下文、重复工具轮询、过大 system prompt、过度 ReAct 步数等；给出降噪、缓存、裁剪、换路由等动作 | Token / 延迟 / 步数字段，基线聚合，「优化前后」对照作业 |
| **Agent 安全执行** | 敏感工具护栏、参数脱敏展示、策略命中审计、（可选）审批队列与沙箱 | 策略引擎、trace 中的敏感分级、与 IdP/组织策略对齐 |

三者交叉：**AI Trace 分析** 既服务可视化（自动生成摘要、异常聚类），又服务优化（省 token 建议）与安全（风险模式检测）。下一阶段开发重心见 **§5.8** 与 **§7.1–7.3**。

### 3.2 目标用户

| 角色 | 诉求（示例） |
|------|----------------|
| 平台 / 后端工程师 | SDK 接入、鉴权、数据保留、告警 |
| ML / 应用工程师 | Trace 查询、对比 Prompt/模型版本、**采纳 AI 优化建议**并验证收益 |
| AI / Prompt 工程师 | 从 Trace 反推 prompt/工具 schema 改动、**token 预算**与质量权衡 |
| 安全 / 风控 | **工具调用策略**、敏感数据检出、审计与例外审批 |
| 技术负责人 | SSO（单点登录）、审计、配额、多环境隔离 |
| 市场 / 运营 | 主站内容、案例、活动落地页 |

### 3.3 非目标（首期可明确不做）

以下内容建议写在「Out of Scope」以免范围膨胀；若需要可单列 Phase 2。

- 复杂计费引擎（可先人工合同 + Stripe 占位）  
- 实时协作编辑（文档类）  
- 完全自研向量库（若需要，明确是否对接外部）  
- **未经审批的 AI 自动变更线上 Agent 路由或安全策略**（与 §7.1 操作分级冲突，列为反模式）

---

## 4. 信息架构（IA）

以下为 **主站前端** 建议路由树（Next.js App Router 友好）。具体文案与模块由你方细化。

```text
# 语言前缀（第一版仅两种，见 §4.1）：locale ∈ { en, zh-CN }
# 可选：GET / → 302 至 /en 或 /zh-CN（按 Accept-Language 或默认策略）

/[locale]/
/[locale]/product
  /[locale]/product/traces
  /[locale]/product/metrics
  /[locale]/product/experiments
  /[locale]/product/agent-insights
  /[locale]/product/trace-ai
/[locale]/pricing
/[locale]/docs                     # 外链或重定向
/[locale]/blog
/[locale]/customers
/[locale]/about
/[locale]/legal/privacy
/[locale]/legal/terms

# 账号与租户（仍在 locale 下，便于 UI 一致）
/[locale]/login
/[locale]/register
/[locale]/forgot-password

# OAuth / SSO：推荐 API 域无 locale 前缀，避免各 IdP 多注册回调 URL
/api/v1/auth/oauth/:provider/callback   # 或等价路径；见 §9.2
/sso/callback                             # 企业 IdP 回调（可与 API 同域）

# 用户管理中心（登录后；建议与营销站一致带 [locale]）
/[locale]/settings                    # 总览或重定向至 profile
/[locale]/settings/profile            # 头像、显示名、locale、时区（等）
/[locale]/settings/account            # 邮箱、密码、OAuth 绑定/解绑、删除账号（流程另定）
/[locale]/settings/security           # 可选：活跃会话、2FA、登录历史
/[locale]/settings/api-keys           # 当前 **Workspace 上下文** 下的 API Key（见 §5.2.1）
/[locale]/settings/billing            # 当前 Workspace：**订阅/用量/发票/支付方式**（权限 billing）
/[locale]/settings/members            # 可选：与 workspace 成员/邀请同页或子路由

# 登录后跳转控制台（可无 locale，由子应用自带 i18n）
/app                                   # 可选：deeplink 至 trace-frontend
```

### 4.1 多语言（第一版：英文 + 简体中文）

| 项目 | 约定 |
|------|------|
| **支持范围（v1）** | **英语 `en`**、**简体中文 `zh-CN`**（BCP 47）；不纳入日语等第三语言（归 **§15 P3+**）。 |
| **URL 策略** | 路径前缀 **`/[locale]/...`**；营销与账号页 **必须** 带 locale，便于分享与 SEO。 |
| **默认语言** | 由配置 `DEFAULT_LOCALE`（如 `en`）+ `Accept-Language` 协商；根路径 `/` 只做重定向，不承载内容。 |
| **切换器** | 页眉语言切换：同路径替换 `en` ↔ `zh-CN`，保留 query；登录态下 **同步写入** `users.locale`（见 §10）。 |
| **SEO** | `metadata.alternates.languages`（`en`、`zh-CN`）、`hreflang`；`sitemap` 为两语种各列 URL。 |
| **后端错误信息** | 优先返回 **稳定 `error.code`**，由前端按 locale 映射文案；若返回 `message`，须与请求 **`Accept-Language`** 一致（`en` / `zh-CN`）。 |
| **邮件 / asynq** | 验证、重置密码等模板 **双语** 或按 `user.locale` 择一发送。 |
| **与 Trace 控制台** | 若跳转至 `hootrix-trace-frontend`，须约定双方 locale 参数或 Cookie 键名一致（如 `NEXT_LOCALE`），避免语言跳变。 |

**说明**：

- **营销页** 与 **已登录应用** 建议分层缓存与布局（营销页可 ISR/SSG，账号区 CSR + RSC 数据获取）。  
- **Trace 详细 UI** 若已在 `hootrix-trace-frontend`，主站只需 **统一登录态** 与 **跳转链接**（避免两套重复实现）。  
- **登录 / 注册**：须支持 **GitHub、Google、微信、飞书、钉钉、抖音** 的 OAuth（或各平台等价流程）及 **自定义邮箱**（密码 + 邮箱验证）；具体分轨与账号合并见 **§8.3**。

---

## 5. 功能模块清单（供你方补细节）

下列每条可扩展为：用户故事、验收标准、埋点、依赖服务。

### 5.1 营销与内容

| ID | 模块 | 说明 | 优先级（建议） |
|----|------|------|----------------|
| M1 | 首页 Hero | 品牌、Slogan、主 CTA、产品截图/视频 | P0 |
| M2 | 特性分块 | Trace / **Agent 可视化** / **成本优化** / **安全执行** / AI 洞察卡片 | P0 |
| M3 | 社会证明 | Logo 墙、引用、案例入口 | P1 |
| M4 | 页脚 | 链接矩阵、状态页、GitHub/Discord | P1 |
| M5 | SEO / OG | `metadata`、**`hreflang`（en / zh-CN）**、双语种 **sitemap** | P0 |
| M6 | **国际化 i18n（v1）** | **仅 `en` + `zh-CN`**：路由前缀、文案目录、默认语言与切换器；与 **§4.1** 一致 | P0 |

### 5.2 账号与组织（主站后端核心）

| ID | 模块 | 说明 | 优先级 |
|----|------|------|----------|
| A0 | **登录 / 注册方式（总览）** | **GitHub**、**Google**、**微信**、**飞书**、**钉钉**、**抖音** OAuth + **自定义邮箱**（密码注册/登录）；账号绑定与合并策略见 **§8.3** | P0 |
| A1 | 自定义邮箱 | 注册、邮箱验证、密码登录、改密；`email` 建议 **可空** 直至 OAuth 用户补绑 | P0 |
| A2 | 社交 / 应用 OAuth 登录 | 各渠道独立 Client ID、回调 URL、scope；登录成功后签发与本系统一致的 JWT | P0 |
| A3 | 忘记密码 | 仅适用于 **邮箱+密码** 用户；OAuth-only 用户走「渠道重新授权」 | P0 |
| A4 | 企业 SSO（单点登录） | 组织自有 IdP（OIDC 优先 / SAML 可选）；与 A0 社交 OAuth **分轨**（配置维度不同） | P1 |
| A5 | 组织（Workspace） | 创建、邀请成员、角色 RBAC | P0 |
| A6 | API Key（Workspace 级） | 创建/轮换/吊销；详见 **§5.2.1 U4** | P1 |
| A7 | 审计日志 | 登录、OAuth 绑定/解绑、密钥轮换、企业 SSO 事件 | P2 |

### 5.2.1 用户管理中心（Profile / API Keys / Billing 等）

> **范围**：登录后「**我的账号 + 当前 Workspace 设置**」聚合区（主站 `hootrix-main-frontend`）；与 **组织/成员**（A5）、**审计**（A7）交叉。API 以 **Workspace 为计费与密钥边界**（个人开发者可为默认自建 Workspace）。

| ID | 模块 | 说明 | 优先级 |
|----|------|------|----------|
| U1 | **Profile** | 展示名、头像（上传或 Gravatar）、**`locale`**、时区；与 `GET/PATCH /users/me` 对齐 | P0 |
| U2 | **Account（账号安全）** | 邮箱修改（重验证）、**改密**（仅邮箱用户）、**OAuth 绑定列表**与「关联更多登录方式」、登出所有设备（可选） | P0 |
| U3 | **Security（安全）** | 活跃会话列表、可选 **TOTP 2FA**、登录通知；与审计（A7）联动 | P2 |
| U4 | **API Key** | 在当前 Workspace 下 **创建 / 列表（脱敏）/ 吊销**；前缀 + 一次性明文 secret；**scope**（读 trace / 写 collector 等）可后续细化 | P1 |
| U5 | **Billing** | **计划（Plan）**、用量摘要（trace 条数、分析 Job 次数等占位）、**支付方式**、**发票/收据**列表；首期可「占位 + 联系我们」 | P1 占位 / P2 对接 Stripe 等 |
| U6 | **用量与配额** | Workspace 级配额展示（与 Collector / AI 分析限额一致）；超限提示与升级 CTA | P1 |
| U7 | **通知偏好** | 邮件：产品更新、账单、安全告警（按类别开关） | P2 |
| U8 | **删除账号** | 冷静期 + 确认文案；处理 Workspace **owner** 转移或解散策略（PRD 必写） | P2 |

**权限**：**U5 / U6** 默认仅 `owner` 与 **`billing` 角色**（见 §8.4）；**U4** 建议 `admin`+；**U1–U2** 为本人。

**前端上下文**：设置区内须明确 **当前 `workspace_id`**（来自 JWT claim、子路径如 `/settings/w/:wid/...` 或 Workspace 切换器），**U4 / U5 / U6** 的 API 均带该 id。

**渠道实现备注（供研发拆任务）**

| 渠道 | 典型协议 | 备注 |
|------|-----------|------|
| GitHub | OAuth2 Authorization Code | `user:email` 等 scope；企业场景可配合组织限制 |
| Google | OIDC / OAuth2 | Google Identity；注意国内网络与合规 |
| 微信 | OAuth2（开放平台 **网站应用** 或 **移动应用**） | 与公众号、小程序体系不同，需在 PRD 固定「扫码 Web 登录」或「微信内 H5」场景；需 **微信开放平台** 资质与审核 |
| 飞书 | OAuth2 | 飞书开放平台；企业自建应用 vs 商店应用按 GTM 选择 |
| 钉钉 | OAuth2 / 扫码登录 | 企业内部应用、第三方企业应用路径不同，需二选一并写清 |
| 抖音 | 抖音开放平台 OAuth | 以 **抖音账号** 登录为主的产品形态需核对开放平台能力与主体资质；若仅作补充渠道可排 P1 |

### 5.3 与可观测数据面的衔接

| ID | 模块 | 说明 |
|----|------|------|
| D1 | 控制台入口 URL | 按环境配置 `NEXT_PUBLIC_TRACE_APP_URL` 等 |
| D2 | 跨应用登录 | 方案 A：共享顶级域 Cookie；方案 B：OIDC 委托；需安全评审 |
| D3 | 租户上下文传递 | Collector 用户隔离以平台 `user_id` 为准（见 [Trace 用户鉴权与数据隔离](../../../docs/trace-user-auth-and-isolation.md)）；观测层可传 `workspace_name` 作 UI 筛选，**不含**主站 `workspace_id` |

### 5.4 运营与增长（可选）

| ID | 模块 | 说明 |
|----|------|------|
| G1 | 订阅邮件 | 对接 ESP |
| G2 | Demo 预约表单 | 写入 CRM 或邮件 |
| G3 | 文档搜索 | 若文档外置，主站仅搜索框跳转 |

### 5.5 Agent 可视化（产品清单）

| ID | 模块 | 说明 | 优先级 |
|----|------|------|----------|
| V1 | 推理链时间线 | 按 `thread_key` / `trace_root_id` 聚合 llm_input / tool / error 事件；支持折叠子树 | P0（与 trace-frontend 对齐） |
| V2 | 工具调用图 | 将 tool 节点与依赖关系可视化（DAG / Flow）；高亮失败与重试 | P1 |
| V3 | Token 热力 | 在单次 run 或 span 上展示 prompt / completion 分量，辅助定位「谁在吃 token」 | P1 |
| V4 | 跨 Run 对比 | 同 Prompt 版本、不同模型或路由下的 trace 对比视图 | P2 |
| V5 | 语义摘要 | 一键生成「本次 Agent 目标—结局—关键分支」中文/英文摘要（可由 **§5.8** 的 AI 分析产出） | P1 |

### 5.6 Agent 优化：成本与效率（产品清单）

| ID | 模块 | 说明 | 优先级 |
|----|------|------|----------|
| O1 | 冗余上下文诊断 | 检测重复 system 片段、历史轮次堆积、无关检索块；估算可裁剪 token | P0 |
| O2 | 步数 / 工具风暴 | ReAct 循环过长、同工具无进展重复调用等模式告警 | P0 |
| O3 | 路由与缓存建议 | 建议「小模型先试」「意图分类后走 cheap 路由」「工具结果短期缓存键」等（需人审） | P1 |
| O4 | Prompt 级 diff 与版本标签 | trace 携带 prompt_version / agent_id，对照分析 | P1 |
| O5 | 优化实验作业 | 用户勾选建议 → 生成「对照 trace 任务」或导出为新配置草案（与其实验台集成） | P2 |

**北极星指标（建议你在 PRD 中量化）**：单次任务 **token 成本**、**P95 端到端时延**、**工具调用次数**、**一次成功率**（无人工介入完成）；所有「优化」类功能应可回归到上述之一。

### 5.7 Agent 安全执行（产品清单）

| ID | 模块 | 说明 | 优先级 |
|----|------|------|----------|
| S1 | 工具风险分级 | 对写库、转账、对公网请求、执行代码等打风险标签；trace 中高亮 | P0 |
| S2 | 参数脱敏与展示策略 | UI 默认脱敏；下载/复制走权限与审计 | P0 |
| S3 | 策略与护栏 | 组织级规则：禁止某工具、限制域名白名单、参数 schema 校验失败即拦截（执行侧 + trace 印证） | P1 |
| S4 | 审批队列（可选） | 高风险工具「先发后批」或「先批后发」，trace 与审计关联 | P2 |
| S5 | 越狱 / 注入模式库 | 从 trace 聚类可疑用户输入与异常 assistant 行为（与 AI 分析共用模型/规则层） | P2 |

### 5.8 AI Trace 分析引擎（**下一开发阶段重心**）

> **目标**：对已有 Agent Trace 做 **离线/近实时 AI 分析**，输出 **结构化优化建议** 与 **可操作项**（部分自动、部分需确认），使 **效率提升与 token 节约** 有 **可复算的 trace 级证据**，并形成「建议 →（可选）应用补丁 → 再跑对照」闭环。

| ID | 模块 | 说明 | 验收要点（草案） |
|----|------|------|------------------|
| T1 | **分析作业（Job）** | 用户或规则触发：针对单次 thread、时间窗内批量、或定时扫描；状态 `queued/running/succeeded/failed` | Job 可查询、可取消；幂等键避免重复扣费 |
| T2 | **特征抽取（确定性）** | 从 trace 解析：每轮 token、工具调用序列、错误码、重试次数、首尾跨度、模型名等，**不经过 LLM** | 与 Collector/DB 字段一致；单元测试覆盖解析器 |
| T3 | **LLM 分析层** | 将「结构化特征 + 脱敏片段」送入分析模型，输出 JSON schema：问题根因、建议列表、置信度 | 输出经 **schema 校验**；失败重试与降级（仅规则） |
| T4 | **建议类型（初版枚举）** | 例如：`trim_context`、`merge_tools`、`reduce_react_steps`、`add_cache_key`、`change_routing`、`harden_tool_schema`、`add_safety_check` | 每条建议绑定 **证据指针**（span_id / event_idx / 聚合 SQL） |
| T5 | **数据基础验证** | 每条建议附带 **基线指标** 与 **估算 delta**（如「若删去 3 段重复 history，本次约省 N tokens」）；支持「**假设应用**」仿真（仅基于 trace 重放统计，不调用真 LLM）或可配置 **影子跑** | 用户可见「依据来自哪几条 span」；禁止无证据的数值 |
| T6 | **操作闭环** | CTA：**复制 Prompt 补丁**、**生成 MR 描述**、**写回 Agent 配置草稿**（YAML/JSON）、**创建对照实验** | 操作写审计；敏感写操作需权限 |
| T7 | **人审与反馈** | 用户对建议点赞/驳回/标注原因，用于后续评估与微调（不作为无同意下的自动训练食源，除非你方政策允许） | 隐私与合规评审 |
| T8 | **成本与配额** | 工作区级：分析模型调用次数、trace 样本上限；防滥用限流（Redis） | 可观测：分析 job 自身也有 trace（Dogfooding） |

### 5.9 与 `hootrix-trace-frontend` 的分工

| 能力 | 建议落点 | 说明 |
|------|-----------|------|
| Trace 浏览、实时流、调试级详情 | `hootrix-trace-frontend` | 已存在能力，避免主站重复造轮子 |
| AI 分析 Job、建议存储、配额、与企业策略联动 | `hootrix-main-backend` + PG | 控制平面与分析结果权属清晰 |
| 分析读取 trace | **读 Collector 已有 API** 或主站后端经内网转发 | 所有权与密钥分治；避免 Postgres 双写 trace |
| 主站「卖点」与登录导流 | `hootrix-main-frontend` | 深度页可 iframe/同域反向代理或跳转带 SSO |

---

## 6. 技术栈（约定）

### 6.1 前端（`hootrix-main-frontend`）

| 技术 | 用途 |
|------|------|
| **Next.js**（建议 App Router） | SSR/SSG、路由、SEO |
| **next-intl**（或与现有 `hootrix-trace-frontend` 对齐的同类方案） | **v1：`en`、`zh-CN`** 路由前缀、服务端/客户端文案、`metadata` 多语言 |
| **TypeScript** | 类型安全 |
| **Tailwind CSS** | 布局与设计令牌 |
| **shadcn/ui** | 可访问组件基座 |
| **TanStack Query** | 服务端状态、缓存、重试；**分析 Job 轮询 / SSE** |
| **Zustand** | 轻量客户端 UI 状态（主题、抽屉、向导步骤等）；**locale 以 URL 为准**，避免与 RSC 水合不一致 |

**工程建议**：

- 文案集中 **`messages/en.json`**、**`messages/zh-CN.json`**（或按域拆分）；禁止硬编码用户可见长句。  
- API 客户端集中一层（`lib/api`），统一附加 `Authorization`、**`Accept-Language`**（与当前 `locale` 同步）、错误归一化。  
- 与后端契约可用 **OpenAPI** 生成类型，或手写 Zod 校验响应。  
- 营销页尽量少 `use client`，账号表单再客户端化。

### 6.2 后端（`hootrix-main-backend`）

| 技术 | 用途 |
|------|------|
| **Go**（现有 Gin 栈可延续） | REST API、中间件、业务服务 |
| **中间件** | 解析 **`Accept-Language: en | zh-CN`**（非法值回落默认），用于 **邮件任务** 与可选的服务端 `error.message` |
| **PostgreSQL** | 用户、组织、权限、审计、配置等主事务数据 |
| **Redis** | 缓存（会话附加信息、公开展示配置）、限流计数 |
| **asynq** | 邮件、Webhook、**Trace AI 分析作业**、批处理与重试 |

**与现有代码对齐**：仓库内主后端已具备 JWT、SSO（单点登录）、Redis、DB 等基础能力时，本设计视为 **演进目标**；落地时以实际包结构为准做增量改造。  
**Trace AI 分析**：优先以 **asynq Worker + 独立分析包** 实现，与 HTTP API 进程可同二进制多模式启动，或拆微服务；**分析用 LLM API Key** 与租户数据隔离存放。

---

## 7. 系统架构（逻辑视图）

```mermaid
flowchart TB
  subgraph clients [Clients]
    Browser[浏览器主站]
    SDK[Agent SDK / Collector]
  end

  subgraph main_fe [hootrix-main-frontend]
    Marketing[营销页面]
    AuthUI[登录注册设置]
  end

  subgraph main_be [hootrix-main-backend]
    API[REST API]
    Auth[JWT + SSO]
    Worker[asynq Worker]
  end

  subgraph data [Data]
    PG[(PostgreSQL)]
    Redis[(Redis)]
  end

  subgraph trace_stack [可选：既有 Trace 栈]
    TraceFE[hootrix-trace-frontend]
    TraceCol[hootrix-trace-collector]
  end

  Browser --> Marketing
  Browser --> AuthUI
  AuthUI --> API
  API --> Auth
  API --> PG
  API --> Redis
  API --> Worker
  Worker --> PG
  Worker --> Redis
  AuthUI -.跳转.-> TraceFE
  SDK --> TraceCol
  TraceCol -.API Key / 租户.-> API
```

**边界原则**：

- **主站后端**：身份、组织、计费占位、面向控制台/Collector 的 **控制平面** API；**Trace AI 分析作业编排、建议与实验元数据持久化、配额**。  
- **Trace Collector**：高吞吐写入、Trace 查询、流式接口；**不**承担营销站逻辑；**可为分析器提供只读查询接口**（内网 + 服务账号）。  
- 若短期不打通「TraceCol → main-backend」校验，可在 Collector 侧保留本地 API Key，主站仅发跳转链接（渐进演进）。  
- **分析 Worker**：默认 **只读** Collector/对象存储中的 trace；**禁止**将完整生产密钥写入分析提示；输出需经 **schema + 证据链** 校验后才展示。

### 7.1 AI Trace 分析流水线（下一阶段架构）

```mermaid
flowchart LR
  subgraph ingest [只读数据面]
    TraceCol[hootrix-trace-collector]
  end

  subgraph control [控制平面 hootrix-main-backend]
    API2[REST: 创建/查询分析 Job]
    Feat[特征抽取器 确定性]
    Val[证据与指标验算]
    Store[(PostgreSQL: 建议与 Job)]
  end

  subgraph async [异步]
    Q[asynq Redis 队列]
    W[Analysis Worker]
  end

  subgraph llm [外部]
    LLM[分析用 LLM API]
  end

  API2 --> Q
  Q --> W
  W --> TraceCol
  W --> Feat
  Feat --> LLM
  LLM --> Val
  Val --> Store
  API2 --> Store
```

**数据基础验证（硬性约定）**

1. **分层证据**：`L0` 原始事件引用（event id / offset）；`L1` 确定性聚合（如 `sum(completion_tokens)`）；`L2` LLM 生成的语义解释。展示给用户时 **L2 不得覆盖 L1 数值**；若冲突，以 L1 为准并标红 LLM 输出。  
2. **「省 token」类建议**：必须附带 **可复算公式** 或 **影子裁剪仿真** 结果（例如：在 trace 内对 history 做规则裁剪后的字符/token 估计），并注明模型 tokenizer 若未知则使用 **上界/下界区间**。  
3. **「改路由 / 换模型」类建议**：默认仅 **文档化 + 配置草案**，不自动改线上路由；若未来支持自动下发，须 **双人审批 + 回滚点**。  
4. **安全类建议**：须引用 **具体工具名、参数 schema、命中规则 ID**；避免泛泛「加强安全」。

**建议 → 操作（权限分级）**

| 操作类型 | 示例 | 默认策略 |
|----------|------|----------|
| 只读 | 展示证据链、下载分析报告 | 登录可读 |
| 低危写 | 复制 prompt 片段、创建配置草稿 JSON | `member`+ |
| 中危写 | 写回 GitOps 仓库分支、触发影子对照 run | `admin`+ |
| 高危写 | 生产 Agent 路由切换、关闭工具护栏 | `owner` + 审计 +（可选）审批工单 |

### 7.2 LLM 分析提示与输出 Schema（技术草案）

- **输入**：脱敏后的 span 摘要表（JSON）+ 确定性特征向量 + 组织允许的「优化目标」权重（成本 vs 质量 vs 时延）。  
- **输出 JSON Schema（示例字段）**：`issues[]`、`recommendations[]`（含 `type`、`rationale`、`evidence_refs`、`estimated_token_delta`、`confidence`）、`safety_flags[]`。  
- **实现**：Go 内 `jsonschema` 校验；可选用 **结构化输出**（供应商 JSON mode / tool calling）降低解析失败率。

---

## 8. 认证与授权

**术语说明**：文中的 **SSO** 即 **单点登录**（Single Sign-On）。用户通过企业 **身份提供商（IdP）** 完成一次身份校验后，即可访问已与 IdP 建立信任关系的多个应用（例如主站、Trace 控制台），而无需为每个应用单独维护一套账号密码（可与本地账号密码登录并存，具体合并策略见下节）。

### 8.1 JWT Auth

| 议题 | 建议 |
|------|------|
| Access Token | 短 TTL（如 15m），HS256/RS256 择一；多服务建议 **RS256** + JWKS |
| Refresh Token | 长 TTL + 轮转；存 HttpOnly Cookie 或安全存储 |
| Claims | `sub`（用户 ID）、`org_id` / `workspace_ids`、角色列表；可选 **`amr`**（认证方式：`password` / `oauth:github` 等）便于审计 |
| 吊销 | Redis 维护 `jti` 黑名单或版本号 `token_version` |

### 8.2 SSO（单点登录 / Single Sign-On）

| 议题 | 建议 |
|------|------|
| 协议 | 优先 **OIDC**；SAML 按企业客户需求排期 |
| 绑定 | 组织级启用单点登录（SSO）；域名邮箱自动入组（可选） |
| 账户合并 | 邮箱冲突策略需在 PRD 写明 |

### 8.3 登录与注册方式（GitHub / Google / 微信 / 飞书 / 钉钉 / 抖音 + 自定义邮箱）

**产品清单（须全部支持，可分阶段上线）**

| 方式 | 说明 |
|------|------|
| **自定义邮箱** | 邮箱 + 密码注册；邮件验证；登录 / 忘记密码 / 改密；限流与防爆破（Redis） |
| **GitHub** | OAuth2 Authorization Code，拉取公开邮箱或 `user:email` |
| **Google** | OAuth2 / OIDC（Google Identity） |
| **微信** | 微信开放平台 OAuth（**网站应用扫码**或你方选定的 H5/PC 方案）；与公众号、小程序登录 **不是同一套凭证**，须在配置中写死一种 |
| **飞书** | 飞书开放平台 OAuth2（自建应用为主） |
| **钉钉** | 钉钉开放平台 OAuth2 / 扫码登录（企业内应用路径需在环境间区分） |
| **抖音** | 抖音开放平台 OAuth；若资质或场景受限，可先灰度开关关闭，代码保留扩展点 |

**与 §8.2 企业 SSO 的区分**

| 维度 | 社交 / 平台 OAuth（本节） | 企业 SSO（§8.2） |
|------|---------------------------|------------------|
| 典型场景 | 个人开发者、中小团队快速注册 | 企业强制走自有 IdP |
| 配置主体 | 平台级 Client ID（全局或分环境） | 按 `workspace` 配置 IdP metadata |
| 回调路径 | `/oauth/callback` 或 `/api/v1/oauth/...` | `/sso/callback` 等 |

**账号合并（须在 PRD 写死规则）**

- **同一邮箱**：OAuth 返回邮箱与已存在本地用户邮箱一致 → 自动关联或提示确认绑定。  
- **无邮箱 OAuth**（部分渠道）：创建 `user` 时 `email` 为空，要求补绑邮箱后方可敏感操作（邀请、账单等）。  
- **禁止静默合并**：不同渠道 `subject` 相同概率忽略；以 **verified email** 或 **用户显式确认** 为准。  
- **首访语言（v1）**：注册或 OAuth **首次创建用户** 时写入 **`users.locale`**，取值仅限 **`en` \| `zh-CN`**，来源优先级：`hootrix_locale` Cookie → `Accept-Language` → `DEFAULT_LOCALE`（与 **§4.1** 一致）。

最小集合：`owner`、`admin`、`member`、`billing`（可选）。  
资源维度：`workspace`、`api_key`、`audit_log`、**`user_profile`**（本人或管理端）、**`billing`**（Workspace 订阅与支付）、**`trace_analysis_job`**、**`recommendation`**、**`guardrail_policy`**（与 §5.7 对齐）。

---

## 9. REST API 约定

### 9.1 通用

- **版本前缀**：`/api/v1/...`  
- **Content-Type**：`application/json`；文件上传另议  
- **Accept-Language**：客户端应发送 **`en`** 或 **`zh-CN`**（与当前页面 `locale` 一致）；未发送时后端按用户偏好 `users.locale` 或 `DEFAULT_LOCALE`。  
- **错误体**：统一结构，例如 `{ "error": { "code": "string", "message": "string", "details": {} } }` —— **`code` 稳定**；`message` 为人类可读文案，语言须与 **Accept-Language** 一致（v1 仅英/简中）。  
- **分页**：`cursor` 或 `page+page_size`，响应含 `next_cursor` / `total`（视场景）

### 9.2 路由草案（供 OpenAPI 展开）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/auth/register` | **邮箱+密码** 注册（触发验证邮件） |
| POST | `/api/v1/auth/login` | **邮箱+密码** 登录，返回 JWT |
| GET | `/api/v1/auth/oauth/providers` | 返回当前环境已启用的 OAuth 列表（供登录页渲染） |
| GET | `/api/v1/auth/oauth/:provider/start` | 302 至 IdP；服务端生成 **state** 存 Redis（防 CSRF） |
| GET | `/api/v1/auth/oauth/:provider/callback` | 校验 `state`、换 token、创建/关联用户、签发 JWT（或 Set-Cookie） |
| POST | `/api/v1/auth/refresh` | 刷新 |
| POST | `/api/v1/auth/logout` | 吊销 refresh |
| GET | `/api/v1/users/me` | 当前用户（Profile 汇总：含 `locale`、头像 URL、OAuth 摘要等） |
| PATCH | `/api/v1/users/me` | 更新资料（**`locale`**、display_name、时区等） |
| POST | `/api/v1/users/me/password` | **改密**（邮箱用户；body：旧密码 + 新密码） |
| POST | `/api/v1/users/me/email/request-change` | 发起换绑邮箱（发验证邮件至新邮箱） |
| POST | `/api/v1/users/me/email/confirm` | 确认换绑（token） |
| GET | `/api/v1/users/me/oauth-identities` | 已绑定的社交登录列表 |
| DELETE | `/api/v1/users/me/oauth-identities/:id` | 解绑（须保留至少一种登录方式） |
| GET | `/api/v1/users/me/sessions` | 可选：活跃 refresh / 会话列表 |
| DELETE | `/api/v1/users/me/sessions/:id` | 可选：吊销单会话 |
| POST | `/api/v1/workspaces` | 创建工作区 |
| GET | `/api/v1/workspaces` | 列表 |
| GET | `/api/v1/workspaces/:id` | 详情 |
| POST | `/api/v1/workspaces/:id/invites` | 邀请成员 |
| POST | `/api/v1/workspaces/:id/api-keys` | 创建 **Workspace** API Key（**一次性**返回 secret；仅存 hash） |
| GET | `/api/v1/workspaces/:id/api-keys` | 列表（脱敏） |
| DELETE | `/api/v1/workspaces/:id/api-keys/:key_id` | 吊销 |
| GET | `/api/v1/workspaces/:id/billing/summary` | **Billing 摘要**：计划、周期、用量占位（需 `billing` 或 `owner`） |
| GET | `/api/v1/workspaces/:id/billing/invoices` | 发票/收据列表（占位可空数组） |
| POST | `/api/v1/workspaces/:id/billing/checkout` | 发起结账会话（Stripe 等；占位可 501） |
| PATCH | `/api/v1/workspaces/:id/billing` | 更新账单信息（如税号、账单邮箱；字段另定） |
| POST | `/api/v1/workspaces/:id/trace-analysis/jobs` | 创建 **AI Trace 分析**作业（body：`thread_key` / `trace_root_id` / 时间窗等） |
| GET | `/api/v1/trace-analysis/jobs/:job_id` | 查询 Job 状态与进度 |
| GET | `/api/v1/trace-analysis/jobs/:job_id/result` | 获取结构化结果（建议列表 + 证据）；未完成时 202 |
| POST | `/api/v1/trace-analysis/jobs/:job_id/cancel` | 取消排队中作业 |
| POST | `/api/v1/recommendations/:id/feedback` | 用户对单条建议采纳/驳回/备注（驱动迭代） |
| POST | `/api/v1/recommendations/:id/actions` | 触发 **低危** 操作（如生成配置草稿）；中高危走独立审批 API（另定） |

单点登录（SSO）相关：`/.well-known/openid-configuration` 由 **企业** IdP 提供；本服务提供 `GET/POST /api/v1/sso/...` 具体路径按所选库定稿。  
**`:provider` 枚举（建议）**：`github`、`google`、`wechat`、`feishu`、`dingtalk`、`douyin`（与配置键一致，便于审计与开关）。

### 9.3 Idempotency

对 **创建类** 且可能重试的接口（邀请、密钥、**billing checkout**），建议支持 `Idempotency-Key` 头（可选 Phase 2）。

---

## 10. 数据模型草案（PostgreSQL）

以下实体名供评审，字段由你方在子文档细化。

| 实体 | 关键字段（示例） |
|------|-------------------|
| `users` | id, email **nullable**, password_hash **nullable**, email_verified_at, display_name, avatar_url, **timezone**（可空，IANA）, **locale**（`en` \| `zh-CN`，默认 `DEFAULT_LOCALE`）, **sso_subject**（可空，**企业 SSO §8.2** IdP 主体）, created_at |
| `oauth_identities` | id, user_id, provider（github/google/wechat/feishu/dingtalk/douyin）, provider_user_id **unique(provider, provider_user_id)**, raw_profile JSONB, linked_at |
| `workspaces` | id, name, slug, plan, created_at |
| `workspace_members` | workspace_id, user_id, role |
| `refresh_tokens` | id, user_id, jti, expires_at, revoked_at |
| `api_keys` | id, **workspace_id**, created_by_user_id, name, prefix, secret_hash, scopes, last_used_at, revoked_at |
| `user_notification_prefs` | user_id, channel, categories JSONB（产品/账单/安全），可选 |
| `billing_customers` | id, workspace_id, provider（`stripe` 等）, external_customer_id **unique**, created_at |
| `billing_subscriptions` | id, workspace_id, provider, external_subscription_id, status, current_period_end, plan_slug, metadata JSONB |
| `billing_invoices` | id, workspace_id, provider, external_invoice_id, amount_cents, currency, status, issued_at, pdf_url |
| `audit_events` | id, actor_id, action, resource, metadata, created_at |
| `trace_analysis_jobs` | id, workspace_id, trigger_user_id, target_thread_key, status, idempotency_key, model_id, token_usage, error, created_at, finished_at |
| `trace_analysis_results` | id, job_id, feature_snapshot JSONB, raw_llm_output JSONB, validated_output JSONB, schema_version |
| `recommendations` | id, job_id, type, title, body, evidence_refs JSONB, metrics_before JSONB, estimated_metrics_after JSONB, confidence, user_feedback |
| `guardrail_policies` | id, workspace_id, rules JSONB, enabled, version（与执行侧同步策略另议） |

**索引建议**：`users.email` **部分唯一**（`WHERE email IS NOT NULL`）；`workspace_members (workspace_id, user_id)` 唯一；`api_keys.prefix` 唯一（便于 O(1) 查找）；`billing_customers (workspace_id)`；`billing_subscriptions (workspace_id, status)`；`trace_analysis_jobs (workspace_id, status, created_at)`；`recommendations (job_id)`；**`oauth_identities (provider, provider_user_id)` 唯一**。

---

## 11. Redis 与 asynq

### 11.1 Redis 用途划分

| 用途 | Key 示例 | 说明 |
|------|-----------|------|
| 限流 | `ratelimit:ip:{ip}` | 登录、注册、OAuth start |
| 缓存 | `config:public` | 定价表、功能开关（短 TTL） |
| 会话辅助 | `session:{sid}` | 若采用服务端 session 扩展 |
| OAuth | `oauth:state:{state}` | 短期存储 PKCE verifier / redirect_uri（TTL 建议 ≤10min） |

### 11.2 asynq 任务类型（示例）

| 队列 | 任务 | 说明 |
|------|------|------|
| `mail` | `send_verification_email` | 注册验证；语言取自 **`user.locale`** 或注册请求 locale |
| `mail` | `send_password_reset` | 重置密码；同上 |
| `webhook` | `notify_crm` | 表单提交（可选） |
| **`trace_ai`** | **`run_trace_analysis_job`** | 拉取 trace → 特征抽取 → 调 LLM → 验算 → 写 PG；支持重试与死信 |
| **`trace_ai`** | **`recompute_metrics_only`** | 仅确定性重算（无 LLM），用于成本核对或用户「只要数据」 |
| **`trace_ai`** | **`shadow_simulate_trim`** | 对单 Job 做上下文裁剪仿真，刷新 `estimated_metrics_after` |

**可靠性**：任务幂等键、死信队列、监控（Prometheus / OTel）建议在运维文档补全。**分析队列** 与邮件队列 **隔离**，避免相互阻塞。

---

## 12. 安全与合规（清单）

- **传输**：全站 TLS；HSTS。  
- **密码**：Argon2id 或 bcrypt（成本因子可配置）。  
- **Headers**：CORS 白名单；`Content-Security-Policy` 基线。  
- **日志**：禁止明文密码与 refresh token；API Key 仅存哈希。  
- **OAuth**：强制 **`state`**（及可选 **PKCE**）；**redirect_uri** 白名单；各渠道 Client Secret 走密钥管理；**禁止**将第三方 `access_token` 长期存库（除非产品明确需要且加密）。
- **隐私**：隐私政策 URL、数据保留周期、导出与删除（GDPR 类需求按需排期）。  
- **AI 分析**：提示词与 trace 片段 **最小必要原则**；保留 **数据留存策略**（如 30 天内删除 `raw_llm_output`）；用户可关闭「语义层」仅保留 L0/L1 指标。  
- **提示注入**：分析接口入参须校验 `thread_key` 属于当前 workspace；防止通过恶意 ID 诱导泄露他租户 trace。

---

## 13. 部署与环境

| 环境 | 用途 |
|------|------|
| `local` | 本地 Docker Compose：Postgres + Redis + 前后端 |
| `staging` | 联调、预览单点登录（SSO） |
| `production` | 主站域名 + 控制台子域 |

**配置**：12-factor；密钥来自环境变量或密钥管理（Vault / KMS）。

---

## 14. 观测与健康

主站后端自身应暴露：

- `GET /healthz`（存活）  
- `GET /readyz`（依赖 Postgres/Redis）  
- **OpenTelemetry**（可选）：与 Hootrix 品牌一致的「自举可观测」。

---

## 15. 里程碑建议（你可改优先级）

| Phase | 交付物 |
|-------|--------|
| P0 | 首页 + 静态页脚；**`[locale]`：`en` + `zh-CN` 全站 UI 与 SEO**；**邮箱注册登录 + GitHub/Google/微信/飞书/钉钉/抖音 OAuth**；JWT；Postgres + `oauth_identities`；基础 CI |
| P1 | Workspace + 邀请；API Key；asynq 邮件任务（**双语模板**） |
| P2 | 单点登录（SSO）OIDC；审计日志；控制台跳转与共享登录方案 |
| P3 | 定价页、计费对接；**第三语言及区域变体**（超出 v1 的 `en` / `zh-CN`） |
| **P4（Agent 智能）** | **确定性特征抽取 + Job API + asynq 分析 Worker**；**L0/L1 证据链与 schema 校验后的建议列表**；trace-frontend 侧 **「一键分析」入口** 与主站配额 |
| P5 | **影子裁剪 / token 估计**、对照实验联动；**护栏规则**与 trace 高亮联动；多模型路由建议的人审闭环 |

---

## 16. 待你方填写的附录（模板）

### 16.1 竞品与差异化

（空白：列出 3 家竞品 + Hootrix 差异点）

### 16.2 首屏文案表

| 区块 | 标题 | 副文案 | CTA |
|------|------|--------|-----|
| Hero | | | |
| 特性 1 | | | |

### 16.3 非功能需求（NFR）

| 项 | 目标值 |
|----|--------|
| 首页 TTFB | |
| API P99 | |
| RTO / RPO | |

---

### 16.4 AI 建议验收与数据验证（模板）

| 建议类型 | 必须附带的 L1 证据 | 用户可见的验证动作 |
|-----------|-------------------|---------------------|
| trim_context | 各段 token 计数、重复度哈希 | 展开被裁剪 span 列表、仿真区间 |
| … | … | … |

---

## 17. 修订记录

| 日期 | 作者 | 变更摘要 |
|------|------|----------|
| 2026-05-12 | 架构草案 | 初版：品牌、IA、功能清单、前后端技术栈、认证、API 与数据草案 |
| 2026-05-12 | 架构草案 | 增补：Agent 可视化/优化/安全、**AI Trace 分析**、§7.1–7.2、REST/DB/asynq、里程碑 P4–P5 等 |
| 2026-05-12 | 架构草案 | 增补：登录/注册 **GitHub/Google/微信/飞书/钉钉/抖音** + 邮箱；§8.3、`oauth_identities`、Redis `oauth:state` |
| 2026-05-12 | 架构草案 | 增补：**多语言 v1** `en` + `zh-CN`（§4.1、§6、§9.1、`users.locale`、邮件双语、P0/P3） |
| 2026-05-12 | 架构草案 | 增补：**用户管理中心**（Profile、Account、Security、**Workspace API Key**、**Billing/用量**）；§4 `settings/*` 路由、§5.2.1、§8.4 资源、§9.2 REST、§10 计费相关表草案 |
| 2026-05-12 | 架构草案 | **整理 §0「执行标准」**：MVP/P4 门禁清单、MUST 索引、需求追溯矩阵、契约与 CI 门禁、发版准入；引用 **§17 修订记录** 做 Baseline 登记 |
