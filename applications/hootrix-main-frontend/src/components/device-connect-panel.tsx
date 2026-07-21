"use client";

import { useLocale, useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { apiFetch } from "@/lib/api";
import { getAccessToken } from "@/lib/auth-session";
import { persistAuthReturnTo } from "@/lib/safe-return-to";
import { readApiErrorMessage } from "@/lib/read-api-error";
import type { AppLocale } from "@/i18n/routing";

type CompleteState = "idle" | "loading" | "success" | "error";

export function DeviceConnectPanel() {
  const t = useTranslations("connect");
  const locale = useLocale() as AppLocale;
  const searchParams = useSearchParams();
  const sessionId = useMemo(() => searchParams?.get("session")?.trim() ?? "", [searchParams]);
  const [state, setState] = useState<CompleteState>("idle");
  const [error, setError] = useState<string | null>(null);
  const [displayName, setDisplayName] = useState<string | null>(null);
  const startedRef = useRef(false);

  const redirectLogin = useCallback(() => {
    const returnTo = sessionId ? `/connect?session=${encodeURIComponent(sessionId)}` : "/connect";
    persistAuthReturnTo(returnTo);
    window.location.assign(`/login?return_to=${encodeURIComponent(returnTo)}`);
  }, [sessionId]);

  const completeSession = useCallback(async () => {
    if (!sessionId) {
      setState("error");
      setError(t("missingSession"));
      return;
    }
    const token = getAccessToken();
    if (!token) {
      redirectLogin();
      return;
    }
    setState("loading");
    setError(null);
    try {
      const res = await apiFetch(`/api/v1/device-auth/sessions/${encodeURIComponent(sessionId)}/complete`, {
        locale,
        accessToken: token,
        method: "POST",
      });
      const data = (await res.json()) as Record<string, unknown>;
      if (res.status === 401) {
        redirectLogin();
        return;
      }
      if (!res.ok) {
        setState("error");
        setError(readApiErrorMessage(data) ?? t("errorGeneric"));
        return;
      }
      const user = data.user as { display_name?: string } | undefined;
      setDisplayName(typeof user?.display_name === "string" ? user.display_name : null);
      setState("success");
    } catch {
      setState("error");
      setError(t("errorGeneric"));
    }
  }, [locale, redirectLogin, sessionId, t]);

  useEffect(() => {
    if (!sessionId) {
      setState("error");
      setError(t("missingSession"));
      return;
    }
    if (startedRef.current) {
      return;
    }
    startedRef.current = true;
    if (!getAccessToken()) {
      redirectLogin();
      return;
    }
    void completeSession();
  }, [completeSession, redirectLogin, sessionId, t]);

  if (state === "loading" || state === "idle") {
    return (
      <div className="mx-auto max-w-lg rounded-2xl border border-border bg-card px-8 py-10 text-center shadow-sm">
        <h1 className="text-xl font-semibold text-foreground">{t("title")}</h1>
        <p className="mt-3 text-sm text-muted-foreground">{t("loading")}</p>
      </div>
    );
  }

  if (state === "success") {
    return (
      <div className="mx-auto max-w-lg rounded-2xl border border-border bg-card px-8 py-10 text-center shadow-sm">
        <h1 className="text-xl font-semibold text-foreground">{t("successTitle")}</h1>
        <p className="mt-3 text-sm leading-relaxed text-muted-foreground">
          {displayName ? t("successLeadNamed", { name: displayName }) : t("successLead")}
        </p>
        <p className="mt-4 text-xs text-muted-foreground">{t("successHint")}</p>
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-lg rounded-2xl border border-border bg-card px-8 py-10 text-center shadow-sm">
      <h1 className="text-xl font-semibold text-foreground">{t("errorTitle")}</h1>
      <p className="mt-3 text-sm text-red-600 dark:text-red-400">{error ?? t("errorGeneric")}</p>
      <button
        type="button"
        onClick={() => void completeSession()}
        className="mt-6 rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800"
      >
        {t("retry")}
      </button>
    </div>
  );
}
