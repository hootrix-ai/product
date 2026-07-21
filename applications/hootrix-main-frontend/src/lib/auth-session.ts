export const ACCESS_TOKEN_COOKIE = "hootrix_access_token";
const ACCESS = ACCESS_TOKEN_COOKIE;
const REFRESH = "hootrix_refresh_token";

const COOKIE_MAX_AGE_SEC = 60 * 60 * 24 * 30;

function authCookieDomain(): string | null {
  const fromEnv = process.env.NEXT_PUBLIC_AUTH_COOKIE_DOMAIN?.trim();
  if (fromEnv) return fromEnv;
  if (typeof window === "undefined") return null;
  const h = window.location.hostname.toLowerCase();
  if (h === "localhost" || h === "127.0.0.1") return null;
  if (h === "hootrix.ai" || h.endsWith(".hootrix.ai")) return ".hootrix.ai";
  if (h === "hootrix.com" || h.endsWith(".hootrix.com")) return ".hootrix.com";
  if (h === "hootrix.test" || h.endsWith(".hootrix.test")) return ".hootrix.test";
  return null;
}

function shouldMirrorAuthCookies(): boolean {
  const d = authCookieDomain();
  if (!d || typeof window === "undefined") return false;
  const h = window.location.hostname;
  if (h === "localhost" || h === "127.0.0.1") return false;
  return true;
}

function cookieAttrSegment(): string {
  const parts = [`Path=/`, `Max-Age=${COOKIE_MAX_AGE_SEC}`];
  const d = authCookieDomain();
  if (d) parts.push(`Domain=${d}`);
  if (typeof window !== "undefined" && window.location.protocol === "https:") {
    parts.push("Secure", "SameSite=Lax");
  }
  return parts.join("; ");
}

function readCookieRaw(name: string): string | null {
  if (typeof document === "undefined") return null;
  const prefix = `${name}=`;
  const segments = document.cookie.split(";");
  for (const seg of segments) {
    const s = seg.trim();
    if (s.startsWith(prefix)) {
      try {
        return decodeURIComponent(s.slice(prefix.length));
      } catch {
        return s.slice(prefix.length);
      }
    }
  }
  return null;
}

function mirrorAuthCookiesToDomain(access: string, refresh: string): void {
  if (!shouldMirrorAuthCookies()) return;
  try {
    const attrs = cookieAttrSegment();
    document.cookie = `${ACCESS}=${encodeURIComponent(access)}; ${attrs}`;
    document.cookie = `${REFRESH}=${encodeURIComponent(refresh)}; ${attrs}`;
  } catch {
    /* ignore */
  }
}

function clearDomainAuthCookies(): void {
  if (!authCookieDomain() || typeof document === "undefined") return;
  const h = window.location.hostname;
  if (h === "localhost" || h === "127.0.0.1") return;
  try {
    const parts = [`Path=/`, `Max-Age=0`, `Domain=${authCookieDomain()!}`];
    if (window.location.protocol === "https:") parts.push("Secure");
    const attrs = parts.join("; ");
    document.cookie = `${ACCESS}=; ${attrs}`;
    document.cookie = `${REFRESH}=; ${attrs}`;
  } catch {
    /* ignore */
  }
}

function hasCompleteAuthCookies(): boolean {
  const a = readCookieRaw(ACCESS)?.trim();
  const r = readCookieRaw(REFRESH)?.trim();
  return !!(a && r);
}

function clearLocalAuthStorage(): boolean {
  if (typeof window === "undefined") return false;
  let changed = false;
  try {
    for (const key of [ACCESS, REFRESH] as const) {
      if (localStorage.getItem(key) != null) {
        localStorage.removeItem(key);
        changed = true;
      }
      if (sessionStorage.getItem(key) != null) {
        sessionStorage.removeItem(key);
        changed = true;
      }
    }
  } catch {
    /* ignore */
  }
  return changed;
}

/** 主站与 Trace 等子域通过共享 Cookie 同步登录态时为 true。 */
export function usesCrossSubdomainAuthSync(): boolean {
  return shouldMirrorAuthCookies();
}

/** 主站 JWT 变更时派发，供同标签内组件同步（localStorage 无同页写入事件） */
export const MAIN_SITE_SESSION_CHANGE = "hootrix-main-site-session";

function notifySessionChange() {
  if (typeof window === "undefined") return;
  window.dispatchEvent(new Event(MAIN_SITE_SESSION_CHANGE));
}

/** 首期曾用 sessionStorage（按标签隔离）；迁移到 localStorage 以实现多标签共享 */
function migrateLegacySessionFromSessionStorage(): void {
  if (typeof window === "undefined") return;
  try {
    if (localStorage.getItem(ACCESS)) return;
    const a = sessionStorage.getItem(ACCESS);
    const r = sessionStorage.getItem(REFRESH);
    if (a && r) {
      localStorage.setItem(ACCESS, a);
      localStorage.setItem(REFRESH, r);
      sessionStorage.removeItem(ACCESS);
      sessionStorage.removeItem(REFRESH);
    }
  } catch {
    /* private mode / disabled storage */
  }
}

function isAuthStorageEvent(e: StorageEvent): boolean {
  if (e.storageArea !== localStorage) return false;
  return e.key === null || e.key === ACCESS || e.key === REFRESH;
}

/**
 * 订阅登录态变化：本标签内的 set/clear（自定义事件）以及其他标签对 localStorage 的写入/删除。
 */
export function subscribeMainSiteAuthChanges(callback: () => void): () => void {
  if (typeof window === "undefined") return () => {};
  const onStorage = (e: StorageEvent) => {
    if (isAuthStorageEvent(e)) callback();
  };
  const onSameTab = () => callback();
  window.addEventListener("storage", onStorage);
  window.addEventListener(MAIN_SITE_SESSION_CHANGE, onSameTab);
  return () => {
    window.removeEventListener("storage", onStorage);
    window.removeEventListener(MAIN_SITE_SESSION_CHANGE, onSameTab);
  };
}

export function setSessionTokens(access: string, refresh: string) {
  if (typeof window === "undefined") return;
  migrateLegacySessionFromSessionStorage();
  try {
    localStorage.setItem(ACCESS, access);
    localStorage.setItem(REFRESH, refresh);
  } catch {
    /* ignore */
  }
  mirrorAuthCookiesToDomain(access, refresh);
  notifySessionChange();
}

export function clearSessionTokens() {
  if (typeof window === "undefined") return;
  try {
    localStorage.removeItem(ACCESS);
    localStorage.removeItem(REFRESH);
    sessionStorage.removeItem(ACCESS);
    sessionStorage.removeItem(REFRESH);
  } catch {
    /* ignore */
  }
  clearDomainAuthCookies();
  notifySessionChange();
}

/**
 * 主站 ↔ Trace 子域：共享 Cookie 为跨域真相源（localStorage 按源隔离）。
 * 其它子域退出后 Cookie 已清空，不得用本域残留的 localStorage 把 Cookie 写回去。
 */
export function syncCrossSubdomainSession(): void {
  if (typeof window === "undefined") return;
  migrateLegacySessionFromSessionStorage();
  if (!shouldMirrorAuthCookies()) return;

  if (hasCompleteAuthCookies()) {
    const fromCookieA = readCookieRaw(ACCESS)!;
    const fromCookieR = readCookieRaw(REFRESH)!;
    try {
      const lsA = localStorage.getItem(ACCESS);
      const lsR = localStorage.getItem(REFRESH);
      if (lsA !== fromCookieA || lsR !== fromCookieR) {
        localStorage.setItem(ACCESS, fromCookieA);
        localStorage.setItem(REFRESH, fromCookieR);
        notifySessionChange();
      }
    } catch {
      /* ignore */
    }
    return;
  }

  if (clearLocalAuthStorage()) notifySessionChange();
}

export function getAccessToken(): string | null {
  if (typeof window === "undefined") return null;
  migrateLegacySessionFromSessionStorage();
  try {
    const fromLs = localStorage.getItem(ACCESS);
    if (fromLs) return fromLs;
  } catch {
    /* ignore */
  }
  const fromCookie = readCookieRaw(ACCESS);
  return fromCookie && fromCookie.trim() !== "" ? fromCookie : null;
}

export function getRefreshToken(): string | null {
  if (typeof window === "undefined") return null;
  migrateLegacySessionFromSessionStorage();
  try {
    const fromLs = localStorage.getItem(REFRESH);
    if (fromLs) return fromLs;
  } catch {
    /* ignore */
  }
  const fromCookie = readCookieRaw(REFRESH);
  return fromCookie && fromCookie.trim() !== "" ? fromCookie : null;
}
