import type { NextResponse } from "next/server";

import type { AppLocale } from "@/i18n/routing";

const APP_LOCALES: AppLocale[] = ["en", "zh-CN"];

export const HOOTRIX_LOCALE_COOKIE = "hootrix_locale";

const MAX_AGE_SEC = 60 * 60 * 24 * 365;

/** 按访问主机推断共享 Cookie 域（构建时 env 优先）。 */
export function localeCookieDomainForHost(host: string): string | undefined {
  const fromEnv = process.env.NEXT_PUBLIC_LOCALE_COOKIE_DOMAIN?.trim();
  if (fromEnv) return fromEnv;

  const h = host.split(":")[0]?.toLowerCase() ?? "";
  if (h === "hootrix.ai" || h.endsWith(".hootrix.ai")) return ".hootrix.ai";
  if (h === "hootrix.com" || h.endsWith(".hootrix.com")) return ".hootrix.com";
  if (h === "hootrix.test" || h.endsWith(".hootrix.test")) return ".hootrix.test";
  return undefined;
}

function cookieBaseOptions(host: string) {
  const domain = localeCookieDomainForHost(host);
  return {
    path: "/",
    maxAge: MAX_AGE_SEC,
    sameSite: "lax" as const,
    ...(domain ? { domain } : {}),
  };
}

/** 在中间件响应上写入/刷新共享域 `hootrix_locale`。 */
export function applyLocaleCookieToResponse(
  response: NextResponse,
  host: string,
  locale: AppLocale,
): NextResponse {
  response.cookies.set(HOOTRIX_LOCALE_COOKIE, locale, cookieBaseOptions(host));
  return response;
}

/** 客户端切换语言：显式写入 `.hootrix.ai` 等共享域（避免仅绑定当前 host）。 */
export function persistLocaleCookie(locale: AppLocale): void {
  if (typeof document === "undefined" || !APP_LOCALES.includes(locale)) {
    return;
  }
  const host = window.location.hostname;
  const domain = localeCookieDomainForHost(host);
  let cookie = `${HOOTRIX_LOCALE_COOKIE}=${encodeURIComponent(locale)}; path=/; max-age=${MAX_AGE_SEC}; samesite=lax`;
  if (domain) {
    cookie += `; domain=${domain}`;
  }
  document.cookie = cookie;
}
