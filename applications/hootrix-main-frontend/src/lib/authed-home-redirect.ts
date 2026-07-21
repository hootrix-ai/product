import type { NextRequest } from "next/server";
import { NextResponse } from "next/server";

import type { AppLocale } from "@/i18n/routing";
import { ACCESS_TOKEN_COOKIE } from "@/lib/auth-session";
import { getTraceAppUrlForLocale } from "@/lib/trace-app-url";

function isHomePathname(pathname: string): boolean {
  return (pathname.replace(/\/+$/, "") || "/") === "/";
}

/** 已登录用户访问首页时在 Edge 直接 302 到 Trace，避免渲染营销页闪屏。 */
export function maybeRedirectAuthedHomeToTrace(
  request: NextRequest,
  locale: AppLocale,
): NextResponse | null {
  if (!isHomePathname(request.nextUrl.pathname)) {
    return null;
  }
  const token = request.cookies.get(ACCESS_TOKEN_COOKIE)?.value?.trim();
  if (!token) {
    return null;
  }
  return NextResponse.redirect(getTraceAppUrlForLocale(locale));
}
