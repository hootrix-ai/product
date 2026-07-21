import type { AppLocale } from "@/i18n/routing";

/**
 * Trace 应用入口 URL（用于「试用演示」等外链）。
 * 须通过 `NEXT_PUBLIC_TRACE_APP_URL` 注入；未配置时回退本机 :9824 或当前 /app 路径。
 */
export function getTraceAppPublicUrl(): string {
  const raw = process.env.NEXT_PUBLIC_TRACE_APP_URL?.trim();
  if (raw) return normalizeUrl(raw);

  if (typeof window !== "undefined") {
    const basePath = process.env.NEXT_PUBLIC_BASE_PATH?.replace(/\/+$/, "") ?? "";
    if (basePath && window.location.pathname.startsWith(basePath)) {
      return `${window.location.origin}${basePath}`;
    }
  }

  return "http://127.0.0.1:9824";
}

function normalizeUrl(url: string): string {
  return url.replace(/\/+$/, "") || url;
}

/**
 * 主站跳转 Trace 控制台时携带当前语言（`set_locale` 由 trace 中间件写入 Cookie 后立即剥离，不留在地址栏）。
 */
export function getTraceAppUrlForLocale(locale: AppLocale): string {
  const base = getTraceAppPublicUrl();
  try {
    const url = new URL(base);
    url.searchParams.set("set_locale", locale);
    return url.toString();
  } catch {
    const sep = base.includes("?") ? "&" : "?";
    return `${base}${sep}set_locale=${encodeURIComponent(locale)}`;
  }
}

export function getTraceAppDataRetentionUrl(): string {
  return `${getTraceAppPublicUrl()}/settings/data-retention`;
}
