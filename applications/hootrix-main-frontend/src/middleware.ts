import createMiddleware from "next-intl/middleware";
import { NextRequest } from "next/server";

import { localeFromGeoCountry } from "./i18n/geo-locale";
import { type AppLocale, routing } from "./i18n/routing";
import { maybeRedirectAuthedHomeToTrace } from "./lib/authed-home-redirect";
import {
  applyLocaleCookieToResponse,
  HOOTRIX_LOCALE_COOKIE,
  localeCookieDomainForHost,
} from "./lib/locale-cookie";

const intlMiddleware = createMiddleware(routing);

function readLocaleCookie(request: NextRequest): AppLocale | undefined {
  const v = request.cookies.get(HOOTRIX_LOCALE_COOKIE)?.value;
  if (v && routing.locales.includes(v as AppLocale)) {
    return v as AppLocale;
  }
  return undefined;
}

function hasValidLocaleCookie(request: NextRequest): boolean {
  return Boolean(readLocaleCookie(request));
}

function syntheticLocaleForRequest(request: NextRequest): AppLocale {
  const fromQuery = request.nextUrl.searchParams.get("set_locale");
  if (fromQuery && routing.locales.includes(fromQuery as AppLocale)) {
    return fromQuery as AppLocale;
  }
  const country =
    request.headers.get("x-vercel-ip-country") ||
    request.headers.get("cf-ipcountry") ||
    "";
  return localeFromGeoCountry(country);
}

function runIntl(request: NextRequest) {
  const res = intlMiddleware(request);
  const locale = readLocaleCookie(request);
  if (locale) {
    return applyLocaleCookieToResponse(res, request.nextUrl.hostname, locale);
  }
  return res;
}

export default function middleware(request: NextRequest) {
  const host = request.nextUrl.hostname;

  if (hasValidLocaleCookie(request)) {
    const authedRedirect = maybeRedirectAuthedHomeToTrace(request, readLocaleCookie(request)!);
    if (authedRedirect) {
      return authedRedirect;
    }
    return runIntl(request);
  }

  const locale = syntheticLocaleForRequest(request);
  const authedRedirect = maybeRedirectAuthedHomeToTrace(request, locale);
  if (authedRedirect) {
    return authedRedirect;
  }
  const headers = new Headers(request.headers);
  const existing = request.headers.get("cookie") ?? "";
  const domain = localeCookieDomainForHost(host);
  const segment = domain
    ? `${HOOTRIX_LOCALE_COOKIE}=${locale}; Domain=${domain}`
    : `${HOOTRIX_LOCALE_COOKIE}=${locale}`;
  headers.set("cookie", existing ? `${existing}; ${segment}` : segment);

  const res = intlMiddleware(new NextRequest(request.url, { headers }));
  return applyLocaleCookieToResponse(res, host, locale);
}

export const config = {
  matcher: ["/((?!api|_next|_vercel|.*\\..*).*)"],
};
