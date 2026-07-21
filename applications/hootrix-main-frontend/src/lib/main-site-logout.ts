import { apiFetch } from "@/lib/api";
import { clearSessionTokens, getAccessToken } from "@/lib/auth-session";
import type { AppLocale } from "@/i18n/routing";

/**
 * 调用主站 `POST /api/v1/auth/logout`，并清除 localStorage 中的 JWT（各标签页会通过 storage 事件同步 UI）。
 * 忽略网络错误，始终清理本地令牌（首期服务端可无吊销表，仍返回 204）。
 */
export async function logoutMainSiteSession(locale: AppLocale): Promise<void> {
  const token = getAccessToken();
  if (token) {
    try {
      await apiFetch("/api/v1/auth/logout", { locale, accessToken: token, method: "POST" });
    } catch {
      /* ignore */
    }
  }
  clearSessionTokens();
}
