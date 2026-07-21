import pkg from "../../package.json";

/** 发版 tag / 构建注入的版本；去掉 v 前缀，忽略 Docker 浮动 tag。 */
function normalizeVersion(raw: string | undefined): string | undefined {
  const v = raw?.trim();
  if (!v || v === "latest" || v === "latest-dev") return undefined;
  return v.startsWith("v") ? v.slice(1) : v;
}

export const APP_VERSION =
  normalizeVersion(process.env.NEXT_PUBLIC_APP_VERSION) ??
  normalizeVersion(pkg.version as string) ??
  "dev";
