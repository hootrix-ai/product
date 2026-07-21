"use client";

import { useSearchParams } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useRouter } from "@/i18n/navigation";
import { useMemo, useState } from "react";

import { apiFetch } from "@/lib/api";
import { readApiErrorMessage } from "@/lib/read-api-error";
import type { AppLocale } from "@/i18n/routing";
import { siteBtnSubmit } from "@/lib/site-button-styles";

export function ResetPasswordForm() {
  const t = useTranslations("auth");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const searchParams = useSearchParams();
  const token = useMemo(() => searchParams?.get("token")?.trim() ?? "", [searchParams]);
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!token) {
      setError(t("resetMissingToken"));
      return;
    }
    setError(null);
    setLoading(true);
    try {
      const res = await apiFetch("/api/v1/auth/reset-password", {
        locale,
        method: "POST",
        body: JSON.stringify({ token, new_password: password }),
      });
      const raw = await res.text();
      let data: unknown = null;
      try {
        data = raw ? JSON.parse(raw) : null;
      } catch {
        data = null;
      }
      if (!res.ok) {
        setError(readApiErrorMessage(data) ?? t("errorGeneric"));
        return;
      }
      router.replace("/login?password_reset=1");
    } catch {
      setError(t("errorGeneric"));
    } finally {
      setLoading(false);
    }
  }

  if (!token) {
    return <p className="text-sm text-red-600 dark:text-red-400">{t("resetMissingToken")}</p>;
  }

  return (
    <form className="mt-8 space-y-4" onSubmit={onSubmit}>
      <div>
        <label className="block text-sm text-muted-foreground" htmlFor="rp-pw">
          {t("newPasswordLabel")}
        </label>
        <input
          id="rp-pw"
          type="password"
          autoComplete="new-password"
          required
          minLength={8}
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          className="mt-1 w-full rounded-lg border border-border bg-background px-3 py-2 text-sm"
        />
        <p className="mt-1 text-xs text-muted-foreground">{t("passwordHint")}</p>
      </div>
      {error ? <p className="text-sm text-red-600 dark:text-red-400">{error}</p> : null}
      <button
        type="submit"
        disabled={loading}
        className={siteBtnSubmit("py-2 font-medium")}
      >
        {loading ? "…" : t("resetSubmit")}
      </button>
    </form>
  );
}
