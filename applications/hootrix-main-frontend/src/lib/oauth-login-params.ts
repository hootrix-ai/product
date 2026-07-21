/** 登录页 URL 查询参数（从 window 读取，避免 searchParams 变更触发 OAuth complete 重复兑换）。 */

export function readOAuthCompleteCode(): string | null {
  if (typeof window === "undefined") {
    return null;
  }
  const code = new URLSearchParams(window.location.search).get("oauth_complete")?.trim();
  return code || null;
}

export function readLoginReturnToParam(): string | null {
  if (typeof window === "undefined") {
    return null;
  }
  return new URLSearchParams(window.location.search).get("return_to");
}

export function hasOAuthCompleteInUrl(): boolean {
  return readOAuthCompleteCode() != null;
}
