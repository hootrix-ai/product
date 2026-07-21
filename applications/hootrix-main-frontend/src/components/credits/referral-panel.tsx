"use client";

import { Copy } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useCallback, useEffect, useState } from "react";

import { useMessage } from "@/components/message-provider";
import { useRouter } from "@/i18n/navigation";
import { apiFetch } from "@/lib/api";
import { getAccessToken } from "@/lib/auth-session";
import type { AppLocale } from "@/i18n/routing";

export function ReferralPanel() {
  const t = useTranslations("settings");
  const locale = useLocale() as AppLocale;
  const message = useMessage();
  const router = useRouter();
  const [url, setUrl] = useState("");
  const [total, setTotal] = useState(0);

  const load = useCallback(async () => {
    const token = getAccessToken();
    if (!token) {
      router.replace("/login");
      return;
    }
    const res = await apiFetch("/api/v1/users/me/referral", { locale, accessToken: token });
    if (res.status === 401) {
      router.replace("/login");
      return;
    }
    const data = (await res.json()) as { referral_url?: string; total_referred?: number };
    setUrl(data.referral_url ?? "");
    setTotal(data.total_referred ?? 0);
  }, [locale, router]);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <div className="rounded-2xl border border-border bg-card p-6 shadow-sm">
      <p className="text-sm text-muted-foreground">{t("referralStats", { count: total })}</p>
      <div className="mt-4 flex flex-wrap items-center gap-2">
        <code className="flex-1 break-all rounded-lg bg-muted px-3 py-2 text-xs">{url || "—"}</code>
        <button
          type="button"
          className="rounded-md border border-border p-2 hover:bg-muted"
          aria-label={t("referralCopy")}
          onClick={() => {
            void navigator.clipboard.writeText(url);
            message.success(t("copySecretSuccess"));
          }}
        >
          <Copy className="h-4 w-4" />
        </button>
      </div>
    </div>
  );
}
