import { apiFetch } from "@/lib/api";
import type { AppLocale } from "@/i18n/routing";

export type OAuthExchangeResult =
  | { ok: true; accessToken: string; refreshToken: string }
  | { ok: false; errorCode: string; message?: string };

/** 同一 `oauth_complete` 码只发起一次 POST（Strict Mode / 重挂载共享 Promise）。 */
const exchanges = new Map<string, Promise<OAuthExchangeResult>>();

export function exchangeOAuthCompletionCode(code: string, locale: AppLocale): Promise<OAuthExchangeResult> {
  const key = code.trim();
  if (!key) {
    return Promise.resolve({ ok: false, errorCode: "invalid_parameter" });
  }

  const existing = exchanges.get(key);
  if (existing) {
    return existing;
  }

  const promise = (async (): Promise<OAuthExchangeResult> => {
    try {
      const res = await apiFetch("/api/v1/auth/oauth/complete", {
        locale,
        method: "POST",
        body: JSON.stringify({ completion_code: key }),
      });
      const data = (await res.json()) as Record<string, unknown>;
      if (!res.ok) {
        exchanges.delete(key);
        const err = data.error as { code?: string; message?: string } | undefined;
        return {
          ok: false,
          errorCode: (err?.code ?? "invalid_token").trim().toLowerCase(),
          message: err?.message,
        };
      }
      return {
        ok: true,
        accessToken: data.access_token as string,
        refreshToken: data.refresh_token as string,
      };
    } catch {
      exchanges.delete(key);
      return { ok: false, errorCode: "internal" };
    }
  })();

  exchanges.set(key, promise);
  return promise;
}
