/** 记录用户上次点击的 OAuth 渠道，用于登录页「上次使用」徽标（仅存客户端）。 */
export const LAST_USED_OAUTH_KEY = "hootrix_last_oauth_provider";

export function readLastUsedOAuthProvider(): string | null {
  if (typeof window === "undefined") return null;
  try {
    const v = localStorage.getItem(LAST_USED_OAUTH_KEY);
    return v && v.trim() ? v.trim() : null;
  } catch {
    return null;
  }
}

export function setLastUsedOAuthProvider(providerId: string) {
  if (typeof window === "undefined") return;
  try {
    localStorage.setItem(LAST_USED_OAUTH_KEY, providerId);
  } catch {
    /* ignore */
  }
}

export function clearLastUsedOAuthProvider() {
  if (typeof window === "undefined") return;
  try {
    localStorage.removeItem(LAST_USED_OAUTH_KEY);
  } catch {
    /* ignore */
  }
}
