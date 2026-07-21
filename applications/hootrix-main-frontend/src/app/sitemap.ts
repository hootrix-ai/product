import type { MetadataRoute } from "next";

import { getMainSitePublicUrl } from "@/lib/site-url";

const paths = [
  "",
  "/login",
  "/register",
  "/forgot-password",
  "/reset-password",
  "/settings/profile",
  "/settings/api-keys",
  "/settings/billing",
  "/product/traces",
  "/pricing",
  "/contact",
  "/legal/privacy",
  "/legal/terms",
];

function siteBase(): URL {
  return new URL(getMainSitePublicUrl());
}

/** 无 URL 语言前缀：单一路径；语言由 Cookie / Geo 决定。 */
export default function sitemap(): MetadataRoute.Sitemap {
  const base = siteBase();
  return paths.map((path) => {
    const pathname = path === "" ? "/" : path;
    const url = new URL(pathname, base).toString();
    return {
      url,
      lastModified: new Date(),
      changeFrequency: path === "" ? "weekly" : "monthly",
      priority: path === "" ? 1 : 0.6,
    };
  });
}
