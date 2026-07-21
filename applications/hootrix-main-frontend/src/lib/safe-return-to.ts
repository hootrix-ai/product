/**
 * 登录后 `return_to` 白名单：主站站内路径 + 卫星子域应用（Trace 控制台及扩展）。
 * 扩展子域：构建时设置 `NEXT_PUBLIC_SATELLITE_APP_ORIGINS`（逗号分隔 origin 或应用根 URL）。
 */

const AUTH_RETURN_TO_STORAGE_KEY = "hootrix_auth_return_to";

const BUILTIN_SATELLITE_ORIGINS = [
  "http://127.0.0.1:9824",
  "http://localhost:9824",
] as const;

const MAIN_SITE_PATH_PREFIXES = ["/settings", "/docs", "/product", "/pricing", "/legal", "/connect", "/app"] as const;

function parseOriginFromEnvEntry(entry: string): string | null {
  const s = entry.trim();
  if (!s) return null;
  try {
    if (s.includes("://")) {
      return new URL(s).origin;
    }
    if (s.startsWith("localhost") || s.startsWith("127.0.0.1")) {
      return new URL(`http://${s}`).origin;
    }
    return new URL(`https://${s}`).origin;
  } catch {
    return null;
  }
}

/** 允许作为 `return_to` 绝对 URL 的卫星应用 origin 集合（可扩展）。 */
export function getAllowedSatelliteAppOrigins(): Set<string> {
  const out = new Set<string>(BUILTIN_SATELLITE_ORIGINS);
  const traceApp = process.env.NEXT_PUBLIC_TRACE_APP_URL?.trim();
  if (traceApp) {
    try {
      out.add(new URL(traceApp).origin);
    } catch {
      /* ignore */
    }
  }
  const extra = process.env.NEXT_PUBLIC_SATELLITE_APP_ORIGINS?.trim();
  if (extra) {
    for (const part of extra.split(",")) {
      const origin = parseOriginFromEnvEntry(part);
      if (origin) out.add(origin);
    }
  }
  return out;
}

function parseSafeSatelliteAppReturnTo(s: string): string | null {
  let url: URL;
  try {
    url = new URL(s);
  } catch {
    return null;
  }
  if (url.protocol !== "http:" && url.protocol !== "https:") {
    return null;
  }
  if (!getAllowedSatelliteAppOrigins().has(url.origin)) {
    return null;
  }
  return url.href;
}

/** 是否为卫星子域完整 URL（登录后需 `location.assign`）。 */
export function isSatelliteAppRedirect(path: string): boolean {
  return /^https?:\/\//i.test(path.trim());
}

/**
 * 登录/注册成功后的回跳路径（next-intl 无 locale 前缀的站内路径，或白名单内的卫星应用 URL）。
 * 拒绝开放重定向：非相对路径、协议、双斜杠等。
 */
export function parseSafeReturnTo(raw: string | null | undefined): string | null {
  if (raw == null) {
    return null;
  }
  let s = raw.trim();
  if (s === "") {
    return null;
  }
  try {
    s = decodeURIComponent(s);
  } catch {
    return null;
  }
  if (s.includes("://")) {
    return parseSafeSatelliteAppReturnTo(s);
  }
  if (!s.startsWith("/")) {
    return null;
  }
  if (s.startsWith("//")) {
    return null;
  }
  if (s.includes("\\")) {
    return null;
  }
  if (s.startsWith("/login") || s.startsWith("/register") || s.startsWith("/forgot-password") || s.startsWith("/reset-password")) {
    return null;
  }
  if (s === "/") {
    return "/";
  }
  if (!MAIN_SITE_PATH_PREFIXES.some((p) => s.startsWith(p))) {
    return null;
  }
  return s;
}

/** 登录页进入时持久化 return_to（OAuth 回调 URL 可能不含该参数）。 */
export function persistAuthReturnTo(raw: string | null | undefined): void {
  if (typeof window === "undefined") {
    return;
  }
  const safe = parseSafeReturnTo(raw);
  if (safe) {
    sessionStorage.setItem(AUTH_RETURN_TO_STORAGE_KEY, safe);
  }
}

export function peekStoredAuthReturnTo(): string | null {
  if (typeof window === "undefined") {
    return null;
  }
  return parseSafeReturnTo(sessionStorage.getItem(AUTH_RETURN_TO_STORAGE_KEY));
}

export function clearStoredAuthReturnTo(): void {
  if (typeof window === "undefined") {
    return;
  }
  sessionStorage.removeItem(AUTH_RETURN_TO_STORAGE_KEY);
}

/** @deprecated 请使用 `clearStoredAuthReturnTo` + `resolvePostLoginRedirect`（`auth-redirect.ts`）。 */
export function consumeStoredAuthReturnTo(): string | null {
  const stored = peekStoredAuthReturnTo();
  clearStoredAuthReturnTo();
  return stored;
}

/** 登录成功后跳转：卫星子域用 `location.assign`；主站站内用 router 或 full navigation。 */
export function navigateAfterAuth(path: string, router: { replace: (href: string) => void }) {
  const dest = path.trim();
  if (isSatelliteAppRedirect(dest)) {
    window.location.assign(dest);
    return;
  }
  if (dest.includes("?")) {
    window.location.assign(dest);
    return;
  }
  router.replace(dest);
}

export { AUTH_RETURN_TO_STORAGE_KEY };
