import type { AppLocale } from "./routing";

const ZH_REGIONS = new Set(["CN", "HK", "MO", "TW"]);

/** 根据 ISO 3166-1 alpha-2 国家/地区码推断默认界面语言（与中间件首访策略一致）。 */
export function localeFromGeoCountry(country: string | null | undefined): AppLocale {
  const c = (country ?? "").trim().toUpperCase();
  if (ZH_REGIONS.has(c)) {
    return "zh-CN";
  }
  return "en";
}
