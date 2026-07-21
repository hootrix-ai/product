"use client";

import { Copy } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { Link, useRouter } from "@/i18n/navigation";
import { useCallback, useEffect, useState } from "react";

import { useMessage } from "@/components/message-provider";
import { apiFetch } from "@/lib/api";
import { getAccessToken } from "@/lib/auth-session";
import { readApiErrorMessage } from "@/lib/read-api-error";
import { siteBtnSolid } from "@/lib/site-button-styles";
import type { AppLocale } from "@/i18n/routing";

type MeUser = {
  id: string;
  email: string;
  phone?: string;
  display_name: string;
  timezone: string;
  locale: string;
  email_verified: boolean;
};

type MeResponse = {
  user: MeUser;
};

export function UserInformationPanel() {
  const t = useTranslations("settings");
  const message = useMessage();
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const [me, setMe] = useState<MeResponse | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [verifyBusy, setVerifyBusy] = useState(false);
  const [verifyMsg, setVerifyMsg] = useState<string | null>(null);
  const [verifyDevUrl, setVerifyDevUrl] = useState<string | null>(null);

  const redirectLogin = useCallback(() => {
    router.replace("/login");
  }, [router]);

  const load = useCallback(async () => {
    const token = getAccessToken();
    if (!token) {
      redirectLogin();
      return;
    }
    setLoading(true);
    setLoadError(null);
    try {
      const res = await apiFetch("/api/v1/users/me", { locale, accessToken: token });
      const data = (await res.json()) as MeResponse | Record<string, unknown>;
      if (res.status === 401) {
        redirectLogin();
        return;
      }
      if (!res.ok) {
        setLoadError(readApiErrorMessage(data) ?? t("errorGeneric"));
        return;
      }
      setMe(data as MeResponse);
    } catch {
      setLoadError(t("errorGeneric"));
    } finally {
      setLoading(false);
    }
  }, [locale, redirectLogin, t]);

  useEffect(() => {
    void load();
  }, [load]);

  async function sendVerificationEmail() {
    const token = getAccessToken();
    if (!token) {
      redirectLogin();
      return;
    }
    setVerifyBusy(true);
    setVerifyMsg(null);
    setVerifyDevUrl(null);
    try {
      const res = await apiFetch("/api/v1/users/me/request-email-verification", {
        locale,
        accessToken: token,
        method: "POST",
      });
      const raw = await res.text();
      let data: { verification_token?: string } | Record<string, unknown> | null = null;
      try {
        data = raw ? (JSON.parse(raw) as { verification_token?: string }) : null;
      } catch {
        data = null;
      }
      if (res.status === 401) {
        redirectLogin();
        return;
      }
      if (res.status === 204) {
        setVerifyMsg(t("verifyAlreadyDone"));
        await load();
        return;
      }
      if (!res.ok && res.status !== 202) {
        setVerifyMsg(readApiErrorMessage(data) ?? t("errorGeneric"));
        return;
      }
      setVerifyMsg(t("verifySent"));
      const vt = data && typeof data === "object" && "verification_token" in data ? data.verification_token : undefined;
      if (typeof vt === "string" && vt.length > 0 && typeof window !== "undefined") {
        setVerifyDevUrl(`${window.location.origin}/api/v1/auth/verify-email?token=${encodeURIComponent(vt)}`);
      }
    } catch {
      setVerifyMsg(t("errorGeneric"));
    } finally {
      setVerifyBusy(false);
    }
  }

  async function copyPublicId() {
    if (!me?.user.id) return;
    try {
      await navigator.clipboard.writeText(me.user.id);
      message.success(t("copySecretSuccess"));
    } catch {
      /* ignore */
    }
  }

  if (loading) {
    return <p className="text-sm text-muted-foreground">{t("loading")}</p>;
  }
  if (loadError) {
    return <p className="text-sm text-red-600 dark:text-red-400">{loadError}</p>;
  }
  if (!me) {
    return null;
  }

  const usernameDisplay = me.user.display_name?.trim() ? me.user.display_name : t("userInfoEmptyValue");
  const emailDisplay = me.user.email?.trim() ? me.user.email : t("userInfoEmptyValue");
  const phoneDisplay = me.user.phone?.trim() ? me.user.phone : t("userInfoEmptyValue");

  return (
    <div className="space-y-0">
      <section>
        <h2 className="text-lg font-semibold tracking-tight text-foreground">{t("userInfoSectionBasic")}</h2>
        <div className="mt-6 grid gap-8 sm:grid-cols-2">
          <div>
            <p className="text-sm text-muted-foreground">{t("userInfoFieldUsername")}</p>
            <p className="mt-1 text-sm font-medium text-foreground">{usernameDisplay}</p>
          </div>
          <div>
            <p className="text-sm text-muted-foreground">{t("userInfoFieldPhone")}</p>
            <p className="mt-1 text-sm font-medium text-foreground">{phoneDisplay}</p>
          </div>
          <div>
            <p className="text-sm text-muted-foreground">{t("userInfoFieldEmail")}</p>
            <p className="mt-1 text-sm font-medium text-foreground">{emailDisplay}</p>
            {me.user.email && me.user.email_verified ? (
              <p className="mt-1 text-xs text-muted-foreground">{t("emailVerified")}</p>
            ) : null}
            {!me.user.email_verified && me.user.email ? (
              <div className="mt-3 rounded-lg border border-border bg-muted/20 p-3">
                <button
                  type="button"
                  disabled={verifyBusy}
                  onClick={() => void sendVerificationEmail()}
                  className="text-sm font-medium text-foreground underline-offset-4 hover:underline disabled:opacity-50"
                >
                  {verifyBusy ? "…" : t("verifySend")}
                </button>
                {verifyMsg ? <p className="mt-2 text-xs text-muted-foreground">{verifyMsg}</p> : null}
                {verifyDevUrl ? (
                  <p className="mt-2 break-all text-xs">
                    <span className="text-muted-foreground">{t("verifyDevLink")} </span>
                    <a href={verifyDevUrl} className="text-primary underline">
                      {verifyDevUrl}
                    </a>
                  </p>
                ) : null}
              </div>
            ) : null}
          </div>
        </div>

        <div className="mt-6 flex flex-wrap items-center gap-2">
          <span className="text-sm text-muted-foreground">{t("userInfoFieldUid")}</span>
          <span className="font-mono text-sm font-medium text-foreground">{me.user.id}</span>
          <button
            type="button"
            onClick={() => void copyPublicId()}
            className="rounded-md p-1.5 text-muted-foreground transition hover:bg-muted hover:text-foreground"
            aria-label={t("userInfoCopyUidAria")}
          >
            <Copy className="h-4 w-4" strokeWidth={2} />
          </button>
        </div>

        <div className="mt-6">
          <Link href="/settings/api-keys" className={siteBtnSolid()}>
            {t("userInfoGetKeyCta")}
          </Link>
        </div>
      </section>
    </div>
  );
}
