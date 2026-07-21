import { defineRouting } from "next-intl/routing";

export type AppLocale = "en" | "zh-CN";

const localeCookieDomain = process.env.NEXT_PUBLIC_LOCALE_COOKIE_DOMAIN?.trim();

export const routing = defineRouting({
  locales: ["en", "zh-CN"],
  /** 无 URL 前缀时的兜底；首访实际语言由中间件（Geo / set_locale）写入 Cookie。 */
  defaultLocale: "en",
  localePrefix: "never",
  localeCookie: {
    name: "hootrix_locale",
    maxAge: 60 * 60 * 24 * 365,
    ...(localeCookieDomain ? { domain: localeCookieDomain } : {}),
  },
});
