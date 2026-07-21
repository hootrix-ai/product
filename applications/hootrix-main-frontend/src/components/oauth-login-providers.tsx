"use client";

import { useLocale, useTranslations } from "next-intl";
import { useEffect, useState } from "react";

import { OAuthProviderIcon } from "@/components/oauth-provider-icons";
import { apiFetch } from "@/lib/api";
import { buildOAuthStartUrl } from "@/lib/api-base";
import type { AppLocale } from "@/i18n/routing";
import { siteBtnChip } from "@/lib/site-button-styles";

type ProviderRow = { id: string; enabled: boolean };

const providerOrder = ["github", "google", "wechat", "douyin"] as const;

const providerLabels: Record<string, string> = {
  github: "GitHub",
  google: "Google",
  wechat: "WeChat",
  douyin: "Douyin",
};

export function OAuthLoginProviders() {
  const t = useTranslations("auth");
  const locale = useLocale() as AppLocale;
  const [rows, setRows] = useState<ProviderRow[] | null>(null);

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      try {
        const res = await apiFetch("/api/v1/auth/oauth/providers", { locale });
        const data = (await res.json()) as { providers?: ProviderRow[] };
        const list = data.providers ?? [];
        if (!cancelled) {
          list.sort((a, b) => {
            const ia = providerOrder.indexOf(a.id as (typeof providerOrder)[number]);
            const ib = providerOrder.indexOf(b.id as (typeof providerOrder)[number]);
            return (ia === -1 ? 999 : ia) - (ib === -1 ? 999 : ib);
          });
          setRows(list);
        }
      } catch {
        if (!cancelled) setRows([]);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [locale]);

  if (rows === null || rows.length === 0) {
    return null;
  }

  return (
    <div className="mt-8 border-t border-border pt-8">
      <p className="text-center text-xs font-medium uppercase tracking-wide text-muted-foreground">{t("oauthLoginLead")}</p>
      <div className="mt-4 flex flex-wrap justify-center gap-2">
        {rows.map((p) => {
          const label = providerLabels[p.id] ?? p.id;
          const className = siteBtnChip(
            "inline-flex items-center justify-center gap-2 disabled:cursor-not-allowed",
          );
          const inner = (
            <>
              <OAuthProviderIcon providerId={p.id} />
              {label}
            </>
          );
          if (p.enabled) {
            return (
              <a
                key={p.id}
                href={buildOAuthStartUrl(p.id, locale)}
                className={className}
              >
                {inner}
              </a>
            );
          }
          return (
            <button
              key={p.id}
              type="button"
              disabled
              title={t("oauthProviderOff")}
              className={className}
            >
              {inner}
            </button>
          );
        })}
      </div>
      <p className="mt-3 text-center text-xs text-muted-foreground">{t("oauthLoginHint")}</p>
    </div>
  );
}
