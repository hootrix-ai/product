-- =============================================================================
-- Hootrix · AI 产品聚合平台 PostgreSQL DDL
-- =============================================================================
-- 产品形态：网站 / App / 小程序 / 浏览器插件（可多选）
-- 详情页参考 Toolify：工具信息 / 评价 / 价格 / 分析 / 社交媒体聆听 / 嵌入 / 替代品
-- 扩展策略：
--   1. products 仅存卡片与检索所需的核心字段
--   2. product_page_modules 控制详情页 Tab 开关与模块级 config(JSONB)
--   3. product_content_sections 存储「工具信息」等可扩展段落（section_key + payload）
--   4. 结构化子资源（功能点、定价、媒体）仍用独立表，section 可引用或内联
--
-- 依赖：data/table.sql 中的 users 表
-- 使用：psql … -f data/table_products.sql
-- =============================================================================

SET client_encoding = 'UTF8';

-- ---------------------------------------------------------------------------
-- product_categories — 产品分类（两级：parent_id IS NULL 为一级）
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_categories (
    id          BIGSERIAL PRIMARY KEY,
    parent_id   BIGINT REFERENCES product_categories (id) ON DELETE CASCADE,
    slug        VARCHAR(64)  NOT NULL,
    name        VARCHAR(128) NOT NULL,
    name_zh     VARCHAR(128) NOT NULL DEFAULT '',
    sort_order  INT          NOT NULL DEFAULT 0,
    enabled     BOOLEAN      NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

COMMENT ON TABLE product_categories IS '产品分类；parent_id 为空表示一级分类';

CREATE UNIQUE INDEX IF NOT EXISTS ux_product_categories_root_slug
    ON product_categories (slug)
    WHERE parent_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS ux_product_categories_child_slug
    ON product_categories (parent_id, slug)
    WHERE parent_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_product_categories_parent_sort
    ON product_categories (parent_id, sort_order);

-- ---------------------------------------------------------------------------
-- product_tags — 标签
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_tags (
    id         BIGSERIAL PRIMARY KEY,
    slug       VARCHAR(64)  NOT NULL,
    name       VARCHAR(128) NOT NULL,
    name_zh    VARCHAR(128) NOT NULL DEFAULT '',
    sort_order INT          NOT NULL DEFAULT 0,
    enabled    BOOLEAN      NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

COMMENT ON TABLE product_tags IS '产品标签，用于筛选与详情展示';

CREATE UNIQUE INDEX IF NOT EXISTS ux_product_tags_slug
    ON product_tags (slug);

-- ---------------------------------------------------------------------------
-- products — 产品主表（轻量，详情内容走 sections / 子表）
-- status: draft | pending_review | published | rejected | archived
-- pricing_model: free | freemium | paid | contact | unknown
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS products (
    id                      BIGSERIAL PRIMARY KEY,
    slug       VARCHAR(64)  NOT NULL,
    name                    VARCHAR(256) NOT NULL,
    tagline                 VARCHAR(512) NOT NULL DEFAULT '',
    summary                 TEXT         NOT NULL DEFAULT '',
    logo_url                VARCHAR(2048) NOT NULL DEFAULT '',
    cover_urls              JSONB        NOT NULL DEFAULT '[]',
    official_url            VARCHAR(2048) NOT NULL DEFAULT '',
    pricing_model           VARCHAR(32)  NOT NULL DEFAULT 'unknown',
    pricing_summary         VARCHAR(512) NOT NULL DEFAULT '',
    has_free_tier           BOOLEAN      NOT NULL DEFAULT false,
    has_free_trial          BOOLEAN      NOT NULL DEFAULT false,
    trial_days              INT,
    starting_price_cents    INT,
    starting_price_currency VARCHAR(8)   NOT NULL DEFAULT 'USD',
    default_locale          VARCHAR(16)  NOT NULL DEFAULT 'zh-CN',
    status                  VARCHAR(32)  NOT NULL DEFAULT 'draft',
    is_featured             BOOLEAN      NOT NULL DEFAULT false,
    is_verified             BOOLEAN      NOT NULL DEFAULT false,
    view_count              BIGINT       NOT NULL DEFAULT 0,
    sort_score              INT          NOT NULL DEFAULT 0,
    submitted_by_user_id    BIGINT REFERENCES users (id) ON DELETE SET NULL,
    published_at            TIMESTAMPTZ,
    created_at              TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS product_infos (
    id BIGSERIAL PRIMARY KEY,
    product_id BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    name VARCHAR(256) NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    logo_url VARCHAR(2048) NOT NULL DEFAULT '',
    cover_urls JSONB NOT NULL DEFAULT '[]',
    official_url VARCHAR(2048) NOT NULL DEFAULT '',
    pricing_model VARCHAR(32) NOT NULL DEFAULT 'unknown',
    created_at              TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ  NOT NULL DEFAULT now()
);


COMMENT ON TABLE products IS 'AI 产品主表；详情页长内容不在此表冗余';
COMMENT ON COLUMN products.unique_id IS '全局唯一标识，用于 URL 与 API';
COMMENT ON COLUMN products.tagline IS '卡片/头部一句话';
COMMENT ON COLUMN products.summary IS '列表页短描述';
COMMENT ON COLUMN products.cover_urls IS '封面图 URL 数组，可与 product_media 同步';
COMMENT ON COLUMN products.pricing_summary IS '如「Free」「$39/月起」';

CREATE UNIQUE INDEX IF NOT EXISTS ux_products_unique_id
    ON products (unique_id);
CREATE INDEX IF NOT EXISTS idx_products_status_published
    ON products (status, published_at DESC NULLS LAST)
    WHERE status = 'published';
CREATE INDEX IF NOT EXISTS idx_products_featured
    ON products (is_featured, sort_score DESC, published_at DESC NULLS LAST)
    WHERE status = 'published';
CREATE INDEX IF NOT EXISTS idx_products_submitted_by
    ON products (submitted_by_user_id);

-- ---------------------------------------------------------------------------
-- product_page_modules — 详情页 Tab / 模块开关（对应 Toolify 顶栏）
-- module_key:
--   info | reviews | pricing | analytics | social | embed | alternatives | beta
-- config 示例：
--   embed: {"theme":"light","show_logo":true}
--   analytics: {"provider":"similarweb","refresh_days":30}
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_page_modules (
    product_id  BIGINT      NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    module_key  VARCHAR(32) NOT NULL,
    enabled     BOOLEAN     NOT NULL DEFAULT true,
    sort_order  INT         NOT NULL DEFAULT 0,
    config      JSONB       NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (product_id, module_key)
);

COMMENT ON TABLE product_page_modules IS '详情页模块开关；新增 Tab 只需加 module_key，无需改表结构';
COMMENT ON COLUMN product_page_modules.module_key IS 'info|reviews|pricing|analytics|social|embed|alternatives|beta';

CREATE INDEX IF NOT EXISTS idx_product_page_modules_enabled
    ON product_page_modules (product_id, sort_order)
    WHERE enabled = true;

-- ---------------------------------------------------------------------------
-- product_content_sections — 「工具信息」及可扩展内容段落
-- section_key 推荐值（可自由扩展）：
--   what_is | how_to_use | core_features | use_cases | target_audience
--   integrations | pros_cons | faq | changelog | custom_*
-- render_type:
--   richtext | feature_list | faq_list | pros_cons | media_gallery | data_ref | custom
-- payload 按 render_type 约定结构，例如：
--   feature_list + data_ref: {"source":"product_features"}
--   faq_list: {"items":[{"q":"...","a":"..."}]}
--   pros_cons: {"pros":["..."],"cons":["..."]}
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_content_sections (
    id            BIGSERIAL PRIMARY KEY,
    product_id    BIGINT       NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    locale        VARCHAR(16)  NOT NULL DEFAULT 'zh-CN',
    section_key   VARCHAR(64)  NOT NULL,
    title         VARCHAR(512) NOT NULL DEFAULT '',
    render_type   VARCHAR(32)  NOT NULL DEFAULT 'richtext',
    content_format VARCHAR(16) NOT NULL DEFAULT 'markdown',
    body          TEXT         NOT NULL DEFAULT '',
    payload       JSONB        NOT NULL DEFAULT '{}',
    sort_order    INT          NOT NULL DEFAULT 0,
    visible       BOOLEAN      NOT NULL DEFAULT true,
    source        VARCHAR(32)  NOT NULL DEFAULT 'manual',
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    UNIQUE (product_id, locale, section_key)
);

COMMENT ON TABLE product_content_sections IS '详情页可扩展内容块；对应 Toolify「什么是/如何使用/核心功能」等段落';
COMMENT ON COLUMN product_content_sections.section_key IS '稳定机器键，前端按 key 或 sort_order 渲染';
COMMENT ON COLUMN product_content_sections.render_type IS 'richtext|feature_list|faq_list|pros_cons|media_gallery|data_ref|custom';
COMMENT ON COLUMN product_content_sections.payload IS '结构化扩展数据，随 render_type 解释';

CREATE INDEX IF NOT EXISTS idx_product_content_sections_product
    ON product_content_sections (product_id, locale, sort_order)
    WHERE visible = true;

-- ---------------------------------------------------------------------------
-- product_channels — 产品形态与访问入口
-- channel_type: website | ios_app | android_app | mini_program | browser_extension | desktop | api
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_channels (
    id           BIGSERIAL PRIMARY KEY,
    product_id   BIGINT       NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    channel_type VARCHAR(32)  NOT NULL,
    url          VARCHAR(2048) NOT NULL DEFAULT '',
    store_id     VARCHAR(256) NOT NULL DEFAULT '',
    qr_code_url  VARCHAR(2048) NOT NULL DEFAULT '',
    is_primary   BOOLEAN      NOT NULL DEFAULT false,
    sort_order   INT          NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT now()
);

COMMENT ON TABLE product_channels IS '产品分发形态：网站、App、小程序、插件等';

CREATE UNIQUE INDEX IF NOT EXISTS ux_product_channels_product_type
    ON product_channels (product_id, channel_type);
CREATE INDEX IF NOT EXISTS idx_product_channels_type
    ON product_channels (channel_type);

-- ---------------------------------------------------------------------------
-- product_category_links / product_tag_links
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_category_links (
    product_id  BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    category_id BIGINT NOT NULL REFERENCES product_categories (id) ON DELETE CASCADE,
    is_primary  BOOLEAN NOT NULL DEFAULT false,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (product_id, category_id)
);

CREATE INDEX IF NOT EXISTS idx_product_category_links_category
    ON product_category_links (category_id);

CREATE TABLE IF NOT EXISTS product_tag_links (
    product_id BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    tag_id     BIGINT NOT NULL REFERENCES product_tags (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (product_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_product_tag_links_tag
    ON product_tag_links (tag_id);

-- ---------------------------------------------------------------------------
-- product_related_links — 详情页顶部相关产品条（Toolify 横向卡片）
-- relation_type: similar | same_category | alternative | sponsored
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_related_links (
    product_id         BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    related_product_id BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    relation_type      VARCHAR(32) NOT NULL DEFAULT 'similar',
    label              VARCHAR(128) NOT NULL DEFAULT '',
    sort_order         INT    NOT NULL DEFAULT 0,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (product_id, related_product_id),
    CHECK (product_id <> related_product_id)
);

COMMENT ON TABLE product_related_links IS '详情页顶部推荐/相关产品';

CREATE INDEX IF NOT EXISTS idx_product_related_links_related
    ON product_related_links (related_product_id);

-- ---------------------------------------------------------------------------
-- product_media — 截图、视频
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_media (
    id         BIGSERIAL PRIMARY KEY,
    product_id BIGINT       NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    media_type VARCHAR(32)  NOT NULL DEFAULT 'screenshot',
    url        VARCHAR(2048) NOT NULL,
    alt_text   VARCHAR(512) NOT NULL DEFAULT '',
    sort_order INT          NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_product_media_product_sort
    ON product_media (product_id, sort_order);

-- ---------------------------------------------------------------------------
-- product_features — 核心功能点（可被 section data_ref 引用）
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_features (
    id         BIGSERIAL PRIMARY KEY,
    product_id BIGINT       NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    locale     VARCHAR(16)  NOT NULL DEFAULT 'zh-CN',
    title      VARCHAR(256) NOT NULL,
    body       TEXT         NOT NULL DEFAULT '',
    icon_url   VARCHAR(2048) NOT NULL DEFAULT '',
    sort_order INT          NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_product_features_product_sort
    ON product_features (product_id, locale, sort_order);

-- ---------------------------------------------------------------------------
-- product_pricing_plans — 价格 Tab
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_pricing_plans (
    id              BIGSERIAL PRIMARY KEY,
    product_id      BIGINT       NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    locale          VARCHAR(16)  NOT NULL DEFAULT 'zh-CN',
    name            VARCHAR(128) NOT NULL,
    plan_type       VARCHAR(32)  NOT NULL DEFAULT 'paid',
    price_cents     INT,
    currency        VARCHAR(8)   NOT NULL DEFAULT 'USD',
    billing_period  VARCHAR(32)  NOT NULL DEFAULT 'month',
    description     TEXT         NOT NULL DEFAULT '',
    features        JSONB        NOT NULL DEFAULT '[]',
    is_highlighted  BOOLEAN      NOT NULL DEFAULT false,
    sort_order      INT          NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

COMMENT ON COLUMN product_pricing_plans.billing_period IS 'month|year|one_time|lifetime';

CREATE INDEX IF NOT EXISTS idx_product_pricing_plans_product_sort
    ON product_pricing_plans (product_id, locale, sort_order);

-- ---------------------------------------------------------------------------
-- product_reviews — 评价 Tab
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_reviews (
    id              BIGSERIAL PRIMARY KEY,
    public_id       UUID        NOT NULL DEFAULT gen_random_uuid(),
    product_id      BIGINT      NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    user_id         BIGINT REFERENCES users (id) ON DELETE SET NULL,
    author_name     VARCHAR(128) NOT NULL DEFAULT '',
    rating          SMALLINT    NOT NULL CHECK (rating BETWEEN 1 AND 5),
    title           VARCHAR(256) NOT NULL DEFAULT '',
    body            TEXT        NOT NULL DEFAULT '',
    locale          VARCHAR(16) NOT NULL DEFAULT 'zh-CN',
    source          VARCHAR(32) NOT NULL DEFAULT 'user',
    status          VARCHAR(32) NOT NULL DEFAULT 'published',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON TABLE product_reviews IS '用户评价；source: user|import|editorial';
COMMENT ON COLUMN product_reviews.status IS 'pending|published|hidden';

CREATE UNIQUE INDEX IF NOT EXISTS ux_product_reviews_public_id
    ON product_reviews (public_id);
CREATE INDEX IF NOT EXISTS idx_product_reviews_product
    ON product_reviews (product_id, status, created_at DESC);

-- ---------------------------------------------------------------------------
-- product_metric_snapshots — 分析 Tab（流量、排名等时序数据）
-- metric_key: monthly_visits | global_rank | category_rank | growth_rate | ...
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_metric_snapshots (
    id           BIGSERIAL PRIMARY KEY,
    product_id   BIGINT       NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    metric_key   VARCHAR(64)  NOT NULL,
    metric_value DECIMAL(20, 4),
    unit         VARCHAR(32)  NOT NULL DEFAULT '',
    period_start DATE,
    period_end   DATE,
    source       VARCHAR(64)  NOT NULL DEFAULT 'manual',
    raw_payload  JSONB        NOT NULL DEFAULT '{}',
    captured_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now()
);

COMMENT ON TABLE product_metric_snapshots IS '产品分析指标快照；新增指标只需新 metric_key';

CREATE INDEX IF NOT EXISTS idx_product_metric_snapshots_lookup
    ON product_metric_snapshots (product_id, metric_key, captured_at DESC);

-- ---------------------------------------------------------------------------
-- product_social_snapshots — 社交媒体聆听 Tab
-- platform: twitter | reddit | youtube | weibo | xiaohongshu | ...
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_social_snapshots (
    id              BIGSERIAL PRIMARY KEY,
    product_id      BIGINT      NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    platform        VARCHAR(32) NOT NULL,
    mention_count   INT         NOT NULL DEFAULT 0,
    sentiment_score DECIMAL(5, 4),
    top_keywords    JSONB       NOT NULL DEFAULT '[]',
    sample_posts    JSONB       NOT NULL DEFAULT '[]',
    period_start    DATE,
    period_end      DATE,
    source          VARCHAR(64) NOT NULL DEFAULT 'manual',
    raw_payload     JSONB       NOT NULL DEFAULT '{}',
    captured_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON TABLE product_social_snapshots IS '社交媒体提及与情绪快照';

CREATE INDEX IF NOT EXISTS idx_product_social_snapshots_lookup
    ON product_social_snapshots (product_id, platform, captured_at DESC);

-- ---------------------------------------------------------------------------
-- product_alternatives — 替代品 Tab
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_alternatives (
    product_id     BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    alternative_id BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    reason         TEXT   NOT NULL DEFAULT '',
    sort_order     INT    NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (product_id, alternative_id),
    CHECK (product_id <> alternative_id)
);

CREATE INDEX IF NOT EXISTS idx_product_alternatives_alt
    ON product_alternatives (alternative_id);

-- ---------------------------------------------------------------------------
-- product_submissions — 用户提交/认领（待审核）
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_submissions (
    id                   BIGSERIAL PRIMARY KEY,
    public_id            UUID        NOT NULL DEFAULT gen_random_uuid(),
    product_id           BIGINT REFERENCES products (id) ON DELETE SET NULL,
    submitted_by_user_id BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    submission_type      VARCHAR(32) NOT NULL DEFAULT 'new_product',
    payload              JSONB       NOT NULL DEFAULT '{}',
    note                 TEXT        NOT NULL DEFAULT '',
    review_status        VARCHAR(32) NOT NULL DEFAULT 'pending',
    reviewed_by_user_id  BIGINT REFERENCES users (id) ON DELETE SET NULL,
    review_note          TEXT        NOT NULL DEFAULT '',
    reviewed_at          TIMESTAMPTZ,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_product_submissions_public_id
    ON product_submissions (public_id);
CREATE INDEX IF NOT EXISTS idx_product_submissions_review
    ON product_submissions (review_status, created_at DESC);

-- ---------------------------------------------------------------------------
-- product_beta_programs — 内测招募（必须含优惠条件 + 内测周期）
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_beta_programs (
    id                    BIGSERIAL PRIMARY KEY,
    public_id             UUID        NOT NULL DEFAULT gen_random_uuid(),
    product_id            BIGINT      NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    title                 VARCHAR(256) NOT NULL,
    description           TEXT        NOT NULL DEFAULT '',
    discount_type         VARCHAR(32) NOT NULL DEFAULT 'custom',
    discount_value        DECIMAL(10, 2),
    discount_currency     VARCHAR(8)  NOT NULL DEFAULT 'USD',
    discount_description  TEXT        NOT NULL,
    beta_starts_at        TIMESTAMPTZ NOT NULL,
    beta_ends_at          TIMESTAMPTZ NOT NULL,
    tester_requirements   TEXT        NOT NULL DEFAULT '',
    max_testers           INT,
    approved_tester_count INT         NOT NULL DEFAULT 0,
    application_deadline  TIMESTAMPTZ,
    status                VARCHAR(32) NOT NULL DEFAULT 'draft',
    created_by_user_id    BIGINT REFERENCES users (id) ON DELETE SET NULL,
    published_at          TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (beta_ends_at > beta_starts_at),
    CHECK (discount_description <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_product_beta_programs_public_id
    ON product_beta_programs (public_id);
CREATE INDEX IF NOT EXISTS idx_product_beta_programs_recruiting
    ON product_beta_programs (status, beta_starts_at, beta_ends_at)
    WHERE status = 'recruiting';

-- ---------------------------------------------------------------------------
-- product_beta_applications — 内测申请
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_beta_applications (
    id                  BIGSERIAL PRIMARY KEY,
    public_id           UUID        NOT NULL DEFAULT gen_random_uuid(),
    beta_program_id     BIGINT      NOT NULL REFERENCES product_beta_programs (id) ON DELETE CASCADE,
    user_id             BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    motivation          TEXT        NOT NULL DEFAULT '',
    profile_snapshot    JSONB       NOT NULL DEFAULT '{}',
    status              VARCHAR(32) NOT NULL DEFAULT 'pending',
    review_note         TEXT        NOT NULL DEFAULT '',
    reviewed_by_user_id BIGINT REFERENCES users (id) ON DELETE SET NULL,
    reviewed_at         TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_product_beta_applications_public_id
    ON product_beta_applications (public_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_product_beta_applications_program_user
    ON product_beta_applications (beta_program_id, user_id);

-- ---------------------------------------------------------------------------
-- product_feature_requests — 功能需求反馈
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_feature_requests (
    id                   BIGSERIAL PRIMARY KEY,
    public_id            UUID        NOT NULL DEFAULT gen_random_uuid(),
    product_id           BIGINT REFERENCES products (id) ON DELETE SET NULL,
    requested_by_user_id BIGINT REFERENCES users (id) ON DELETE SET NULL,
    title                VARCHAR(256) NOT NULL,
    body                 TEXT        NOT NULL DEFAULT '',
    contact_email        VARCHAR(320) NOT NULL DEFAULT '',
    status               VARCHAR(32) NOT NULL DEFAULT 'open',
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_product_feature_requests_public_id
    ON product_feature_requests (public_id);

-- ---------------------------------------------------------------------------
-- 默认模块与段落 seed（新商品可 COPY 此模板）
-- ---------------------------------------------------------------------------
-- INSERT INTO product_page_modules (product_id, module_key, enabled, sort_order) VALUES
--   ($1, 'info',         true, 10),
--   ($1, 'reviews',      true, 20),
--   ($1, 'pricing',      true, 30),
--   ($1, 'analytics',    true, 40),
--   ($1, 'social',       true, 50),
--   ($1, 'embed',        true, 60),
--   ($1, 'alternatives', true, 70),
--   ($1, 'beta',         false, 80);
--
-- INSERT INTO product_content_sections (product_id, locale, section_key, title, render_type, body, sort_order) VALUES
--   ($1, 'zh-CN', 'what_is',       '什么是 {{name}}？',       'richtext',     '...', 10),
--   ($1, 'zh-CN', 'how_to_use',    '如何使用 {{name}}？',     'richtext',     '...', 20),
--   ($1, 'zh-CN', 'core_features', '{{name}} 的核心功能',     'feature_list', '',    30),
--   ($1, 'zh-CN', 'use_cases',     '适用场景',                'richtext',     '...', 40),
--   ($1, 'zh-CN', 'faq',           '常见问题',                'faq_list',     '',    50);
