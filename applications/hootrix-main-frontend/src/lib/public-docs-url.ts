/** Mint 文档站语言路径前缀：`zh-CN` → `zh/`，英文为根路径。 */
export function getPublicDocsLocalePathPrefix(locale?: string): string {
  return locale === "zh-CN" ? "zh/" : "";
}

function getPublicDocsBaseUrl(): string {
  const raw = process.env.NEXT_PUBLIC_DOCS_URL?.trim();
  const base = raw && raw.length > 0 ? raw : "https://docs.hootrix.ai";
  return base.endsWith("/") ? base : `${base}/`;
}

function getPublicDocsPageUrl(locale: string | undefined, pagePath: string): string {
  return `${getPublicDocsBaseUrl()}${getPublicDocsLocalePathPrefix(locale)}${pagePath}`;
}

/**
 * Mint 文档站首页 URL（概览页）。
 * 中文 `/zh/overview`；英文 `/overview`。
 * 由 `NEXT_PUBLIC_DOCS_URL` 注入；未配置时默认为 `https://docs.hootrix.ai/`。
 */
export function getPublicDocsUrl(locale?: string): string {
  if (locale === "zh-CN") {
    return `${getPublicDocsBaseUrl()}zh/overview`;
  }
  return `${getPublicDocsBaseUrl()}overview`;
}

/** 积分系统文档页（Mint 公网路径为 `/billing/credits`）。 */
export function getBillingCreditsDocsUrl(locale?: string): string {
  return getPublicDocsPageUrl(locale, "billing/credits");
}
