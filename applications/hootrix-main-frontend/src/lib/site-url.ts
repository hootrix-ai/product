/** 去掉末尾 `/`，与启动脚本注入的 NEXT_PUBLIC_SITE_URL 一致。 */
export function normalizeSiteUrl(url: string): string {
  return url.replace(/\/+$/, "") || url;
}

const LOCAL_MAIN_SITE = "http://127.0.0.1:9822";

/**
 * 主站前端公网根地址（SEO、canonical、sitemap）。
 * 须通过 `NEXT_PUBLIC_SITE_URL` 注入；未配置时仅回退本机开发地址。
 */
export function getMainSitePublicUrl(): string {
  const raw = process.env.NEXT_PUBLIC_SITE_URL?.trim();
  if (raw) {
    return normalizeSiteUrl(raw);
  }
  if (typeof window !== "undefined") {
    const path = window.location.pathname;
    if (!path.startsWith("/app")) {
      return window.location.origin;
    }
  }
  return LOCAL_MAIN_SITE;
}
