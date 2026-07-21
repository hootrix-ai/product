# 主站 PostgreSQL 数据库说明

主站控制平面使用 **PostgreSQL**（`app.Database.Driver = postgres`）。共 **21 张业务表**，由 `MigrateMainSiteModels`（GORM AutoMigrate）与 `data/*.sql` DDL 共同维护。

> **注意**：旧 MySQL `user` 表及 `UserCenter` 路由已废弃，与 PG `users` / `SiteUser` 无关。

## DDL 文件

| 文件 | 表数 | 域 |
|------|------|-----|
| `data/table.sql` | 7 | 身份、工作空间、运营 |
| `data/table_credit.sql` | 6 | 积分与计费 |
| `data/table_sage.sql` | 8 | Sage 智能分析 |
| `data/migrations/` | — | 增量迁移（索引、外键、rename） |

全新库推荐顺序：`table.sql` → `table_credit.sql` → `table_sage.sql` → `migrations/*.sql`（已有库）。

## 表清单（21 张，均不可整表删除）

### 身份与工作空间

| 表 | 模型 | 作用 |
|----|------|------|
| `users` | `SiteUser` | 用户主表 |
| `workspaces` | `SiteWorkspace` | 工作空间 |
| `workspace_members` | `SiteWorkspaceMember` | 成员与角色 |
| `api_keys` | `SiteAPIKey` | 工作空间 API Key（仅存 secret 哈希） |
| `site_account_tokens` | `SiteAccountToken` | 一次性账户令牌（密码重置、邮箱验证） |
| `oauth_identities` | `SiteOAuthIdentity` | OAuth 绑定 |

### 运营

| 表 | 模型 | 作用 |
|----|------|------|
| `site_announcements` | `SiteAnnouncement` | 主站营销通告；公开只读 + 内部管理 API |

### 积分与计费

| 表 | 模型 | 作用 |
|----|------|------|
| `credit_ledger` | `SiteCreditLedger` | 积分流水 |
| `user_credit_accounts` | `SiteUserCreditAccount` | 余额快照 |
| `referral_codes` | `SiteReferralCode` | 推荐码 |
| `credit_meter_rules` | `SiteCreditMeterRule` | 用量计费规则 |
| `credit_packages` | `SiteCreditPackage` | 可购套餐 |
| `credit_payment_orders` | `SiteCreditPaymentOrder` | 支付订单 |

### Sage

| 表 | 模型 | 作用 |
|----|------|------|
| `sage_analysis_jobs` | `SageAnalysisJob` | 深度分析任务 |
| `sage_analysis_results` | `SageAnalysisResult` | 任务结构化输出 |
| `sage_recommendations` | `SageRecommendation` | 优化建议 |
| `sage_conversations` | `SageConversation` | 分析师会话 |
| `sage_messages` | `SageMessage` | 会话消息 |
| `sage_comparison_experiments` | `SageComparisonExperiment` | A/B 对比实验 |
| `sage_effectiveness_events` | `SageEffectivenessEvent` | 建议采纳效果 |
| `sage_playbook_cases` | `SagePlaybookCase` | Playbook 案例库 |
| `sage_messages_archive` | — | 消息冷归档（见 003） |

## 命名规范

- **新表**：按域前缀 `site_` / `credit_` / `sage_`，禁止泛化名（如单独 `recommendations`）
- **PK**：`id BIGINT GENERATED ALWAYS AS IDENTITY`
- **对外 ID**：`public_id UUID DEFAULT gen_random_uuid()`
- **索引**：`ux_{table}_{cols}` / `idx_{table}_{cols}`
- **外键**：`fk_{child}_{parent}_{column}`

## 高风险表

| 表 | 风险 |
|----|------|
| `credit_ledger` | 消费 FIFO 扫描；需 `(user_id, status, expires_at, granted_at)` 索引 |
| `sage_messages` | 大 TEXT/JSONB，需归档策略 |
| `sage_analysis_results` | 大 JSONB |
| `sage_recommendations` | 经 job 间接隔离 workspace |

## 运维：site_announcements

公开接口：`GET /api/v1/public/site-announcements`

内部管理（需 `Authorization: Bearer <internal_token>`）：

- `GET /api/v1/internal/site-announcements`
- `POST /api/v1/internal/site-announcements`
- `PATCH /api/v1/internal/site-announcements/:id`
- `DELETE /api/v1/internal/site-announcements/:id`

示例 INSERT（SQL）：

```sql
INSERT INTO site_announcements (
  tag_type, tag_text, message, target_url, is_external, locale, sort_order, enabled, created_at, updated_at
) VALUES (
  'text', '新的', 'AI路由器：现已推出独立版本', 'https://doc.hootrix.ai/', true, 'zh-CN', 0, true, NOW(), NOW()
);
```

## 数据 Retention

- 平台默认 **30 天**；用户可选 **30 / 60 / 90 天**（枚举，Collector API 校验）
- Collector 表：`user_retention_settings`（`owner_user_id` = `users.public_id`，`trace_retention_days` NULL = 平台默认）
- 用户 API：`GET/PATCH /v1/retention/settings`（Trace 控制台 → Collector；PATCH 仅接受 30/60/90）
- Internal：`GET /v1/internal/retention/effective?owner_user_id=`（主站 Sage sweeper 拉 per-user 天数）

Sage 清理（硬删除，非归档）：

- `POST /api/v1/internal/sage/retention/purge`（兼容 `/internal/sage/archive`）
- 定时任务：`go run ./cmd/retention-sweeper -env=cloud -run-once`

主站 `users.trace_retention_days` 已废弃（迁移 `006_drop_trace_retention_days.sql`）。历史数据迁移见 trace-collector `scripts/migrate-retention-from-main.sql`。

## 迁移脚本

| 脚本 | 说明 |
|------|------|
| `data/migrate_users_optimize.sql` | users 表 CITEXT / 索引升级 |
| `data/migrations/000_sage_rename_views.sql` | 旧物理表 rename 至 `sage_*` |
| `data/migrations/001_indexes_and_fks.sql` | 复合索引 + 外键 |
| `data/migrations/002_drop_pending_email.sql` | 删除废弃列 |
| `data/migrations/003_sage_archive_table.sql` | 消息归档表 |
| `data/migrations/004_drop_sage_compat_views.sql` | 删除 Sage 旧名兼容 VIEW |
| `data/migrations/005_trace_retention_days.sql` | users.trace_retention_days（已废弃，见 006） |
| `data/migrations/006_drop_trace_retention_days.sql` | 删除 users.trace_retention_days（迁至 Collector） |
| `data/drop_mysql_legacy.sql` | 删除 MySQL 遗留表（`user` / `tool_*` / `app`） |
