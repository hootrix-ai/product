-- =============================================================================
-- Hootrix 主站 · 积分与计费表 DDL（PostgreSQL）
-- =============================================================================
-- 与 model/site_credit.go 及 MigrateMainSiteModels 对齐。
-- 在 table.sql 之后执行：psql -h … -U … -d hootrix -f data/table_credit.sql
-- =============================================================================

SET client_encoding = 'UTF8';

-- ---------------------------------------------------------------------------
-- credit_ledger — 积分流水（赠送、购买、消费批次）
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS credit_ledger (
    id                   BIGSERIAL PRIMARY KEY,
    public_id            UUID NOT NULL,
    user_id              BIGINT NOT NULL,
    type                 VARCHAR(32) NOT NULL,
    original_credits     DECIMAL(18, 4) NOT NULL DEFAULT 0,
    remaining_credits    DECIMAL(18, 4) NOT NULL DEFAULT 0,
    amount               DECIMAL(18, 4) NOT NULL DEFAULT 0,
    status               VARCHAR(16) NOT NULL DEFAULT 'active',
    granted_at           TIMESTAMPTZ NOT NULL,
    expires_at           TIMESTAMPTZ,
    idempotency_key      VARCHAR(128),
    payment_order_id     BIGINT,
    amount_paid_cents    BIGINT,
    currency             VARCHAR(3),
    invoice_pdf_url      VARCHAR(2048),
    provider_receipt_ref VARCHAR(128),
    metadata_json        TEXT,
    created_at           TIMESTAMPTZ
);

COMMENT ON TABLE credit_ledger IS '用户积分流水：注册赠送、购买、推荐奖励、消费等';

CREATE UNIQUE INDEX IF NOT EXISTS ux_credit_ledger_public_id ON credit_ledger (public_id);
CREATE INDEX IF NOT EXISTS ix_credit_ledger_user_id ON credit_ledger (user_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_credit_ledger_idempotency ON credit_ledger (idempotency_key)
    WHERE idempotency_key IS NOT NULL;

-- ---------------------------------------------------------------------------
-- user_credit_accounts — 余额快照（快速读）
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS user_credit_accounts (
    user_id           BIGINT PRIMARY KEY,
    available_balance DECIMAL(18, 4) NOT NULL DEFAULT 0,
    deficit           BOOLEAN NOT NULL DEFAULT false,
    updated_at        TIMESTAMPTZ
);

COMMENT ON TABLE user_credit_accounts IS '用户积分可用余额快照，与 credit_ledger 双写';

-- ---------------------------------------------------------------------------
-- referral_codes — 用户推荐码
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS referral_codes (
    id             BIGSERIAL PRIMARY KEY,
    user_id        BIGINT NOT NULL,
    code           VARCHAR(32) NOT NULL,
    total_referred INT NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ
);

COMMENT ON TABLE referral_codes IS '每用户唯一推荐码及累计推荐人数';

CREATE UNIQUE INDEX IF NOT EXISTS ux_referral_codes_user_id ON referral_codes (user_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_referral_codes_code ON referral_codes (code);

-- ---------------------------------------------------------------------------
-- credit_meter_rules — 用量计费规则
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS credit_meter_rules (
    id               BIGSERIAL PRIMARY KEY,
    slug             VARCHAR(64) NOT NULL,
    category         VARCHAR(32) NOT NULL,
    display_name_en  VARCHAR(255) NOT NULL,
    display_name_zh  VARCHAR(255) NOT NULL,
    unit             VARCHAR(32) NOT NULL,
    unit_size        DECIMAL(18, 4) NOT NULL DEFAULT 1,
    credits_per_unit DECIMAL(18, 4) NOT NULL,
    route_key        VARCHAR(128),
    enabled          BOOLEAN NOT NULL DEFAULT true,
    effective_from   TIMESTAMPTZ NOT NULL,
    effective_to     TIMESTAMPTZ,
    sort_order       INT NOT NULL DEFAULT 0,
    metadata_json    TEXT,
    created_at       TIMESTAMPTZ,
    updated_at       TIMESTAMPTZ
);

COMMENT ON TABLE credit_meter_rules IS '可配置用量计费规则（trace 存储、Sage token 等）';

CREATE UNIQUE INDEX IF NOT EXISTS ux_credit_meter_rules_slug ON credit_meter_rules (slug);
CREATE INDEX IF NOT EXISTS ix_credit_meter_rules_category ON credit_meter_rules (category);

-- ---------------------------------------------------------------------------
-- credit_packages — 可购积分套餐
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS credit_packages (
    id               BIGSERIAL PRIMARY KEY,
    slug             VARCHAR(32) NOT NULL,
    credits          DECIMAL(18, 4) NOT NULL,
    price_usd_cents  BIGINT NOT NULL,
    price_cny_cents  BIGINT NOT NULL,
    savings_label_en VARCHAR(64),
    savings_label_zh VARCHAR(64),
    stripe_price_id  VARCHAR(128),
    enabled          BOOLEAN NOT NULL DEFAULT true,
    sort_order       INT NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ,
    updated_at       TIMESTAMPTZ
);

COMMENT ON TABLE credit_packages IS '可购买积分套餐';

CREATE UNIQUE INDEX IF NOT EXISTS ux_credit_packages_slug ON credit_packages (slug);

-- ---------------------------------------------------------------------------
-- credit_payment_orders — 统一支付订单
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS credit_payment_orders (
    id                      BIGSERIAL PRIMARY KEY,
    public_id               UUID NOT NULL,
    user_id                 BIGINT NOT NULL,
    package_slug            VARCHAR(32) NOT NULL,
    provider                VARCHAR(16) NOT NULL,
    status                  VARCHAR(16) NOT NULL DEFAULT 'pending',
    amount_cents            BIGINT NOT NULL,
    currency                VARCHAR(3) NOT NULL,
    out_trade_no            VARCHAR(64) NOT NULL,
    provider_transaction_id VARCHAR(128),
    checkout_url            TEXT,
    code_url                TEXT,
    paid_at                 TIMESTAMPTZ,
    expires_at              TIMESTAMPTZ NOT NULL,
    idempotency_key         VARCHAR(128),
    notify_payload_json     TEXT,
    ledger_id               BIGINT,
    created_at              TIMESTAMPTZ,
    updated_at              TIMESTAMPTZ
);

COMMENT ON TABLE credit_payment_orders IS '积分购买支付订单（Stripe/微信/支付宝）';

CREATE UNIQUE INDEX IF NOT EXISTS ux_credit_payment_orders_public_id ON credit_payment_orders (public_id);
CREATE INDEX IF NOT EXISTS ix_credit_payment_orders_user_id ON credit_payment_orders (user_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_credit_payment_orders_out_trade_no ON credit_payment_orders (out_trade_no);
CREATE UNIQUE INDEX IF NOT EXISTS ux_credit_payment_orders_idempotency ON credit_payment_orders (idempotency_key)
    WHERE idempotency_key IS NOT NULL;
