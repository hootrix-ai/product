import { readLoginReturnToParam, hasOAuthCompleteInUrl } from "@/lib/oauth-login-params";
import {
  clearAuthRedirectInProgress,
  schedulePostLoginNavigation,
  setAuthRedirectInProgress,
} from "@/lib/auth-redirect-ui";
import { setSessionTokens, getAccessToken } from "@/lib/auth-session";
import {
  clearStoredAuthReturnTo,
  isSatelliteAppRedirect,
  navigateAfterAuth,
  parseSafeReturnTo,
  peekStoredAuthReturnTo,
  persistAuthReturnTo,
} from "@/lib/safe-return-to";

type AuthRouter = { replace: (href: string) => void };

let postLoginNavigationStarted = false;

/** 进入登录/注册页时调用，允许新一轮登录后跳转。 */
export function resetPostLoginNavigationGuard(): void {
  postLoginNavigationStarted = false;
  clearAuthRedirectInProgress();
}

function markPostLoginNavigationStarted(): boolean {
  if (postLoginNavigationStarted) {
    return false;
  }
  postLoginNavigationStarted = true;
  return true;
}

/** 主站站内默认落点（无合法 return_to 时）。 */
export function defaultMainSitePostLoginPath(): string {
  return "/settings/profile";
}

/**
 * 解析登录后单次跳转目标：URL `return_to` → sessionStorage →  contextual fallback。
 * 不修改 storage；跳转前由 `finishLoginAfterAuth` 统一清除。
 */
export function resolvePostLoginRedirect(options?: {
  urlReturnTo?: string | null;
  includeStorage?: boolean;
  fallback?: string;
}): string {
  const fallback = options?.fallback ?? defaultMainSitePostLoginPath();
  const fromUrl = parseSafeReturnTo(options?.urlReturnTo ?? null);
  if (fromUrl) {
    return fromUrl;
  }
  if (typeof window !== "undefined" && options?.includeStorage !== false) {
    const stored = peekStoredAuthReturnTo();
    if (stored) {
      return stored;
    }
  }
  return fallback;
}

/** OAuth 授权链接需要的 return_to（无合法值时不传参）。 */
export function resolveOAuthStartReturnTo(urlReturnTo?: string | null): string | undefined {
  const resolved = resolvePostLoginRedirect({
    urlReturnTo: urlReturnTo ?? readLoginReturnToParam(),
    includeStorage: true,
    fallback: "",
  });
  return resolved.trim() || undefined;
}

/**
 * 登录成功：写入会话 → 解析 return_to → 清除 storage → 只导航一次。
 */
export function finishLoginAfterAuth(
  tokens: { accessToken: string; refreshToken: string },
  router: AuthRouter,
  options?: { urlReturnTo?: string | null },
): void {
  if (!markPostLoginNavigationStarted()) {
    return;
  }
  const destination = resolvePostLoginRedirect({
    urlReturnTo: options?.urlReturnTo ?? readLoginReturnToParam(),
    includeStorage: true,
  });
  setAuthRedirectInProgress(true, destination);
  setSessionTokens(tokens.accessToken, tokens.refreshToken);
  clearStoredAuthReturnTo();
  schedulePostLoginNavigation(() => navigateAfterAuth(destination, router));
}

/**
 * 已登录用户打开登录页：若不在 OAuth complete 流程中，则直接离开登录页。
 * @returns 是否已发起跳转
 */
export function redirectIfAlreadyAuthenticated(router: AuthRouter): boolean {
  if (!getAccessToken()) {
    return false;
  }
  if (hasOAuthCompleteInUrl()) {
    return false;
  }
  if (!markPostLoginNavigationStarted()) {
    return true;
  }
  const destination = resolvePostLoginRedirect({
    urlReturnTo: readLoginReturnToParam(),
    includeStorage: true,
    fallback: "/",
  });
  setAuthRedirectInProgress(true, destination);
  clearStoredAuthReturnTo();
  schedulePostLoginNavigation(() => navigateAfterAuth(destination, router));
  return true;
}

/** 登录页挂载：持久化 return_to 并重置跳转守卫。 */
export function prepareAuthPageSession(urlReturnTo?: string | null): void {
  resetPostLoginNavigationGuard();
  persistAuthReturnTo(urlReturnTo ?? readLoginReturnToParam());
}

/** @deprecated 兼容旧调用；请用 `resolvePostLoginRedirect`。 */
export function resolveAuthReturnTo(raw: string | null | undefined, fallback = defaultMainSitePostLoginPath()): string {
  const fromUrl = parseSafeReturnTo(raw);
  if (fromUrl) {
    return fromUrl;
  }
  if (typeof window !== "undefined") {
    const stored = peekStoredAuthReturnTo();
    if (stored) {
      return stored;
    }
  }
  if (fallback === "") {
    return "";
  }
  return fallback;
}

export { isSatelliteAppRedirect, persistAuthReturnTo, peekStoredAuthReturnTo, clearStoredAuthReturnTo };
