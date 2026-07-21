"use client";

import { useLocale } from "next-intl";
import { useCallback, useEffect, useState } from "react";

import { HootrixCoinIcon } from "@/components/brand/hootrix-coin-icon";
import { Link } from "@/i18n/navigation";
import { fetchCreditBalance } from "@/lib/credits-api";
import { getAccessToken } from "@/lib/auth-session";
import { cn } from "@/lib/utils";
import type { AppLocale } from "@/i18n/routing";

export function CreditBalanceBadge({ className }: { className?: string }) {
  const locale = useLocale() as AppLocale;
  const [available, setAvailable] = useState<number | null>(null);
  const [deficit, setDeficit] = useState(false);
  const [lowBalance, setLowBalance] = useState(false);

  const refresh = useCallback(async () => {
    const token = getAccessToken();
    if (!token) return;
    const data = await fetchCreditBalance(locale, token);
    if (!data) return;
    setAvailable(data.available);
    setDeficit(Boolean(data.deficit));
    setLowBalance(!data.deficit && data.available > 0 && data.available <= 10);
  }, [locale]);

  useEffect(() => {
    void refresh();
    function onChanged() {
      void refresh();
    }
    window.addEventListener("hootrix:credits-changed", onChanged);
    return () => window.removeEventListener("hootrix:credits-changed", onChanged);
  }, [refresh]);

  if (available == null) return null;

  const formatted = new Intl.NumberFormat(locale === "zh-CN" ? "zh-CN" : "en-US", {
    maximumFractionDigits: 0,
  }).format(available);

  return (
    <Link
      href="/settings/billing"
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full border border-border bg-muted/50 px-3 py-1.5 text-xs font-medium tabular-nums transition hover:bg-muted",
        deficit && "border-amber-500/40 text-amber-700 dark:text-amber-300",
        !deficit && lowBalance && "border-amber-400/30 text-amber-700 dark:text-amber-300",
        className,
      )}
    >
      <HootrixCoinIcon className="h-4 w-4" />
      {formatted}
    </Link>
  );
}
