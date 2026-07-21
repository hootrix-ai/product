import type { AppLocale } from "@/i18n/routing";

import { resolveApiUrl } from "@/lib/api-base";
import { clearSessionTokens, getAccessToken, getRefreshToken, setSessionTokens } from "@/lib/auth-session";

export type ApiFetchInit = RequestInit & {
  locale: AppLocale;
  /** 设置 `Authorization: Bearer …`（主站 JWT）。 */
  accessToken?: string | null;
  /** 不在 401 时尝试 refresh（内部用于 `/auth/refresh` 自身）。 */
  _skipAuthRefresh?: boolean;
};

let refreshInFlight: Promise<boolean> | null = null;

function pathAllowsAuthRefresh(path: string): boolean {
  if (!path.startsWith("/api/v1/")) return false;
  return !path.includes("/api/v1/auth/");
}

/**
 * 使用 refresh 换新 access（及可能轮换的 refresh）。并发调用会合并为同一请求。
 * refresh 接口返回 401 时清空本地会话。
 */
export function tryMainSiteTokenRefresh(locale: AppLocale): Promise<boolean> {
  if (typeof window === "undefined") return Promise.resolve(false);
  const refresh = getRefreshToken();
  if (!refresh) return Promise.resolve(false);
  if (refreshInFlight) return refreshInFlight;

  refreshInFlight = (async () => {
    try {
      const access = getAccessToken();
      const body = JSON.stringify(
        access && access.trim() !== "" ? { access_token: access, refresh_token: refresh } : { refresh_token: refresh },
      );
      const res = await apiFetch("/api/v1/auth/refresh", {
        locale,
        method: "POST",
        body,
        _skipAuthRefresh: true,
      });
      const raw = await res.text();
      if (res.status === 401) {
        clearSessionTokens();
        return false;
      }
      if (!res.ok) {
        return false;
      }
      let data: Record<string, unknown> = {};
      try {
        data = raw ? (JSON.parse(raw) as Record<string, unknown>) : {};
      } catch {
        return false;
      }
      const at = data.access_token as string | undefined;
      const rt = data.refresh_token as string | undefined;
      if (!at || !rt) return false;
      setSessionTokens(at, rt);
      return true;
    } finally {
      refreshInFlight = null;
    }
  })();

  return refreshInFlight;
}

/**
 * 主站 BFF / 后端请求封装：附带 Authorization（可选）与 **Accept-Language**（§9.1）。
 * 对受保护路径在 401 时自动尝试 refresh 并重试一次。
 */
export async function apiFetch(path: string, init: ApiFetchInit): Promise<Response> {
  const { locale, accessToken, headers: initHeaders, _skipAuthRefresh, ...rest } = init;
  const url = resolveApiUrl(path);
  const acceptLanguage = locale === "zh-CN" ? "zh-CN" : "en";

  const buildHeaders = (): Headers => {
    const headers = new Headers(initHeaders);
    if (!headers.has("Accept-Language")) {
      headers.set("Accept-Language", acceptLanguage);
    }
    if (!headers.has("Authorization")) {
      const tok = getAccessToken() ?? accessToken ?? null;
      if (tok) {
        headers.set("Authorization", `Bearer ${tok}`);
      }
    }
    if (!headers.has("Accept") && !headers.has("Content-Type") && rest.body && typeof rest.body === "string") {
      headers.set("Content-Type", "application/json");
    }
    return headers;
  };

  let res = await fetch(url, { ...rest, headers: buildHeaders() });

  if (
    res.status === 401 &&
    !_skipAuthRefresh &&
    typeof window !== "undefined" &&
    pathAllowsAuthRefresh(path) &&
    getRefreshToken()
  ) {
    const refreshed = await tryMainSiteTokenRefresh(locale);
    if (refreshed) {
      res = await fetch(url, { ...rest, headers: buildHeaders() });
    }
  }

  return res;
}
