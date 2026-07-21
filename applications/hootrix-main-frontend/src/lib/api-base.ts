const envBase = process.env.NEXT_PUBLIC_MAIN_API_URL?.replace(/\/$/, "");
const envBackend = process.env.NEXT_PUBLIC_MAIN_BACKEND_ORIGIN?.replace(/\/$/, "");

/** apex 与 www 视为同一公网站点（hootrix.com ≡ www.hootrix.com）。 */
function publicSiteHostnameMatches(browserHost: string, configuredHost: string): boolean {
  const b = browserHost.toLowerCase();
  const c = configuredHost.toLowerCase();
  if (b === c) return true;
  if (b === `www.${c}` || c === `www.${b}`) return true;
  return false;
}

/** 本机直连 main-backend（:9821），路径不含 Nginx `/api` 前缀。 */
export function isDirectMainBackendOrigin(base: string): boolean {
  const trimmed = base.trim();
  if (!trimmed) return false;
  try {
    const u = new URL(trimmed);
    const host = u.hostname.toLowerCase();
    if (host !== "localhost" && host !== "127.0.0.1") return false;
    const port = u.port || (u.protocol === "https:" ? "443" : "80");
    return port === "9821";
  } catch {
    return trimmed === "http://127.0.0.1:9821" || trimmed.startsWith("http://127.0.0.1:9821/");
  }
}

/** 浏览器走 Nginx 同源 `/api/*` 或 dev 时 Next rewrites；服务端 SSR 用 MAIN_BACKEND_ORIGIN。 */
export function apiBase(): string {
  // 开发态浏览器始终走同源 /api → Next rewrites → 本机 Go
  if (typeof window !== "undefined" && process.env.NODE_ENV === "development") {
    return "";
  }
  const backendOrigin = process.env.MAIN_BACKEND_ORIGIN?.replace(/\/$/, "");
  // SSR：dev 脚本会把 MAIN_BACKEND_ORIGIN 指回本机 Go，优先于 NEXT_PUBLIC_MAIN_API_URL
  if (typeof window === "undefined" && backendOrigin && isDirectMainBackendOrigin(backendOrigin)) {
    return backendOrigin;
  }
  if (envBase) {
    return envBase;
  }
  if (typeof window !== "undefined") {
    return "";
  }
  return backendOrigin ?? "http://127.0.0.1:9821";
}

/**
 * 将 `/api/v1/...` 拼到当前环境的 API 根地址。
 * base 已含 `/api`（如 `https://hootrix.ai/api`）时用 `/v1/...`，避免 `/api/api/`。
 */
export function resolveApiUrl(apiPath: string): string {
  if (apiPath.startsWith("http://") || apiPath.startsWith("https://")) {
    return apiPath;
  }
  const path = apiPath.startsWith("/") ? apiPath : `/${apiPath}`;
  const base = apiBase().replace(/\/$/, "");
  if (!base) {
    return path;
  }
  if (isDirectMainBackendOrigin(base)) {
    return `${base}${path}`;
  }
  try {
    const pathname = new URL(base).pathname.replace(/\/$/, "");
    if (pathname.endsWith("/api")) {
      const suffix = path.startsWith("/api/") ? path.slice(4) : path;
      return `${base}${suffix}`;
    }
  } catch {
    /* fall through */
  }
  return `${base}${path}`;
}

function sameHostAsPublicBackend(hostname: string): boolean {
  const backend = envBackend ?? envBase;
  if (!backend) return false;
  try {
    return publicSiteHostnameMatches(hostname, new URL(backend).hostname);
  } catch {
    return false;
  }
}

function oauthStartPath(provider: string, locale: string, apiBaseForUrl: string): string {
  const segment = `/v1/auth/oauth/${encodeURIComponent(provider)}/start?locale=${encodeURIComponent(locale)}`;
  if (isDirectMainBackendOrigin(apiBaseForUrl)) {
    return segment;
  }
  if (!apiBaseForUrl) {
    return `/api${segment}`;
  }
  try {
    const path = new URL(apiBaseForUrl).pathname.replace(/\/$/, "");
    if (path.endsWith("/api")) {
      return segment;
    }
  } catch {
    /* fall through */
  }
  return `/api${segment}`;
}

/**
 * 浏览器顶层跳转到 OAuth `/start` 时使用的 API 根地址。
 * 单域部署（API 与主站同 host）走同源 `/api`；本机开发直连 Go。
 */
function oauthApiBaseForHostname(hostname: string): string | null {
  if (hostname === "localhost" || hostname === "127.0.0.1") {
    return "http://127.0.0.1:9821";
  }
  if (sameHostAsPublicBackend(hostname)) {
    return envBase ?? "";
  }
  if (envBackend) {
    return envBackend;
  }
  return null;
}

export function oauthApiBaseForNavigation(): string {
  if (envBase) return envBase;
  if (typeof window !== "undefined") {
    const fromHost = oauthApiBaseForHostname(window.location.hostname);
    if (fromHost !== null) return fromHost;
  }
  if (envBackend) return envBackend;
  return "";
}

export function buildOAuthStartUrl(provider: string, locale: string, returnTo?: string | null): string {
  const base = oauthApiBaseForNavigation();
  let url = base ? `${base.replace(/\/$/, "")}${oauthStartPath(provider, locale, base)}` : oauthStartPath(provider, locale, base);
  const safeReturnTo = returnTo?.trim();
  if (safeReturnTo) {
    url += `&return_to=${encodeURIComponent(safeReturnTo)}`;
  }
  return url;
}
