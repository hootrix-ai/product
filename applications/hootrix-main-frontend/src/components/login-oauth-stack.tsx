"use client";

import { Music2 } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { useEffect, useMemo, useState } from "react";

import { OAuthProviderIcon } from "@/components/oauth-provider-icons";
import { apiFetch } from "@/lib/api";
import { buildOAuthStartUrl } from "@/lib/api-base";
import { readLastUsedOAuthProvider, setLastUsedOAuthProvider } from "@/lib/last-oauth-provider";
import { resolveOAuthStartReturnTo } from "@/lib/auth-redirect";
import { siteBtnSecondary } from "@/lib/site-button-styles";
import { cn } from "@/lib/utils";
import type { AppLocale } from "@/i18n/routing";

type ProviderRow = { id: string; enabled: boolean };

function WechatMark({ className }: { className?: string }) {
  return (
    <svg className={className} viewBox="0 0 24 24" width={20} height={20} aria-hidden>
      <path
        fill="#07C160"
        d="M8.5 10a1.2 1.2 0 1 0 0-2.4 1.2 1.2 0 0 0 0 2.4zm7 0a1.2 1.2 0 1 0 0-2.4 1.2 1.2 0 0 0 0 2.4z"
      />
      <path
        fill="#07C160"
        d="M12 2C6.8 2 2.5 5.4 2.5 9.6c0 2.2 1.2 4.1 3 5.4L4.8 18l3.1-1.5c1 .3 2 .5 3.1.5 5.2 0 9.5-3.4 9.5-7.6C20.5 5.4 16.2 2 12 2zm-1 11.2H8.8c-2 0-3.6-1.4-3.6-3.2 0-1.7 1.6-3.2 3.6-3.2h4.4c2 0 3.6 1.4 3.6 3.2 0 1.8-1.6 3.2-3.6 3.2z"
      />
    </svg>
  );
}

function DouyinMark({ className }: { className?: string }) {
  return <Music2 className={cn("size-5 shrink-0 text-[#FE2C55]", className)} aria-hidden />;
}

/** 登录页暂时不展示微信、抖音 OAuth（后续开放时改回完整列表） */
const providerOrder = ["github", "google"] as const;

export function LoginOAuthStack() {
  const t = useTranslations("auth");
  const locale = useLocale() as AppLocale;
  const searchParams = useSearchParams();
  const authReturnTo = useMemo(
    () => resolveOAuthStartReturnTo(searchParams?.get("return_to")),
    [searchParams],
  );
  const [rows, setRows] = useState<ProviderRow[] | null>(null);
  const [lastUsed, setLastUsed] = useState<string | null>(null);

  useEffect(() => {
    setLastUsed(readLastUsedOAuthProvider());
  }, []);

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      try {
        const res = await apiFetch("/api/v1/auth/oauth/providers", { locale });
        const data = (await res.json()) as { providers?: ProviderRow[] };
        const list = data.providers ?? [];
        if (!cancelled) setRows(list);
      } catch {
        if (!cancelled) setRows([]);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [locale]);

  function rowFor(id: string): ProviderRow {
    const hit = rows?.find((r) => r.id === id);
    return hit ?? { id, enabled: false };
  }

  const loading = rows === null;

  function labelFor(id: string): string {
    switch (id) {
      case "github":
        return t("signInWithGithub");
      case "google":
        return t("signInWithGoogle");
      case "wechat":
        return t("signInWithWechat");
      case "douyin":
        return t("signInWithDouyin");
      default:
        return id;
    }
  }

  function iconFor(id: string) {
    const branded = <OAuthProviderIcon providerId={id} />;
    if (branded) return branded;
    switch (id) {
      case "wechat":
        return <WechatMark className="shrink-0" />;
      case "douyin":
        return <DouyinMark className="shrink-0" />;
      default:
        return null;
    }
  }

  function renderProvider(id: (typeof providerOrder)[number]) {
    const p = rowFor(id);
    const inner = (
      <>
        {iconFor(id)}
        <span className="flex-1">{labelFor(id)}</span>
        {lastUsed === id ? (
          <span className="shrink-0 rounded-full bg-emerald-600 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white">
            {t("lastUsed")}
          </span>
        ) : null}
      </>
    );
    if (p.enabled) {
      return (
        <a
          key={id}
          href={buildOAuthStartUrl(id, locale, authReturnTo)}
          className={siteBtnSecondary("flex disabled:cursor-not-allowed disabled:opacity-55")}
          onClick={() => setLastUsedOAuthProvider(id)}
        >
          {inner}
        </a>
      );
    }
    return (
      <button key={id} type="button" disabled title={t("oauthProviderOff")} className={siteBtnSecondary("flex disabled:cursor-not-allowed disabled:opacity-55")}>
        {inner}
      </button>
    );
  }

  return (
    <div className="flex flex-col gap-3">
      {loading ? (
        <>
          {[1, 2].map((k) => (
            <div key={k} className="h-12 animate-pulse rounded-lg bg-muted" />
          ))}
        </>
      ) : (
        <>{providerOrder.map((id) => renderProvider(id))}</>
      )}
    </div>
  );
}
