import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";
import { fileURLToPath } from "node:url";

const withNextIntl = createNextIntlPlugin("./src/i18n/request.ts");
const monorepoRoot = fileURLToPath(new URL("../..", import.meta.url));

function defaultDevApiPort(): string {
  return process.env.HOOTRIX_MAIN_API_LOCAL_PORT ?? "9821";
}

/** Next dev rewrites：代理到本机 Go :9821，勿直连线上 api.hootrix.ai */
function resolveMainBackendOrigin(): string {
  const raw = process.env.MAIN_BACKEND_ORIGIN ?? `http://127.0.0.1:${defaultDevApiPort()}`;
  if (process.env.NODE_ENV !== "development") return raw;
  if (process.env.HOOTRIX_DEV_PROXY_VIA_PUBLIC_HTTPS === "1") {
    if (process.env.HOOTRIX_DEV_INSECURE_TLS === "1") {
      process.env.NODE_TLS_REJECT_UNAUTHORIZED = "0";
    }
    return raw;
  }
  try {
    const u = new URL(raw);
    const isLocalHost = u.hostname === "127.0.0.1" || u.hostname === "localhost";
    if (isLocalHost) return raw;
    return `http://127.0.0.1:${defaultDevApiPort()}`;
  } catch {
    return `http://127.0.0.1:${defaultDevApiPort()}`;
  }
}

const mainBackendOrigin = resolveMainBackendOrigin();

function useNextApiRewrite(): boolean {
  if (process.env.HOOTRIX_USE_NEXT_API_REWRITE === "1") return true;
  if (process.env.HOOTRIX_USE_NEXT_API_REWRITE === "0") return false;
  return process.env.NODE_ENV === "development";
}

/** 本地 `dev-main-frontend.sh prod` 时经 nginx/hosts 用生产域名访问 :9822，须放行跨域 `/_next/*`。 */
const allowedDevOrigins = [
  "hootrix.ai",
  "www.hootrix.ai",
  "hootrix.com",
  "www.hootrix.com",
  "*.hootrix.ai",
  "*.hootrix.test",
  "local.hootrix.test",
];

const nextConfig: NextConfig = {
  reactStrictMode: true,
  output: "standalone",
  outputFileTracingRoot: monorepoRoot,
  allowedDevOrigins,
  async rewrites() {
    if (!useNextApiRewrite()) {
      return [];
    }
    return [{ source: "/api/:path*", destination: `${mainBackendOrigin}/api/:path*` }];
  },
};

export default withNextIntl(nextConfig);
