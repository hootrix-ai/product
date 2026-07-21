"use client";

import { ArrowRight, Play } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useMemo, useState } from "react";

import { HootrixCoinIcon } from "@/components/brand/hootrix-coin-icon";
import {
  MARKETING_GRADIENT_CARD,
  MarketingSectionEyebrow,
} from "@/components/marketing/marketing-section-eyebrow";
import { useClientAuthed } from "@/hooks/use-client-authed";
import { Link } from "@/i18n/navigation";
import type { AppLocale } from "@/i18n/routing";
import { siteBtnBrandGradient, siteBtnBrandOutline } from "@/lib/site-button-styles";
import { getTraceAppUrlForLocale } from "@/lib/trace-app-url";
import { cn } from "@/lib/utils";

type Currency = "USD" | "CNY";

const PACKAGES = [
  { slug: "starter", credits: 1000, priceUsdCents: 1000, priceCnyCents: 6800 },
  { slug: "growth", credits: 5000, priceUsdCents: 5000, priceCnyCents: 33800 },
  { slug: "pro", credits: 10000, priceUsdCents: 9000, priceCnyCents: 62800 },
  { slug: "scale", credits: 50000, priceUsdCents: 40000, priceCnyCents: 278800 },
] as const;

const PKG_NAME_KEYS = {
  starter: "pkgStarter",
  growth: "pkgGrowth",
  pro: "pkgPro",
  scale: "pkgScale",
} as const;

function formatMoney(cents: number, currency: Currency, locale: string) {
  return new Intl.NumberFormat(locale === "zh-CN" ? "zh-CN" : "en-US", {
    style: "currency",
    currency,
    maximumFractionDigits: cents % 100 === 0 ? 0 : 2,
    minimumFractionDigits: cents % 100 === 0 ? 0 : 2,
  }).format(cents / 100);
}

function formatCredits(n: number, locale: string) {
  return new Intl.NumberFormat(locale === "zh-CN" ? "zh-CN" : "en-US", {
    maximumFractionDigits: 0,
  }).format(n);
}

function packageLabels(slug: string, t: ReturnType<typeof useTranslations<"pricing">>) {
  if (slug === "scale") {
    return { highlight: true, badge: t("pkgScaleBadge"), savings: t("pkgScaleSavings") };
  }
  if (slug === "pro") {
    return { highlight: false, savings: t("pkgProSavings") };
  }
  return { highlight: false };
}

export function PricingTierCards() {
  const t = useTranslations("pricing");
  const locale = useLocale() as AppLocale;
  const authed = useClientAuthed();
  const [currency, setCurrency] = useState<Currency>(locale === "zh-CN" ? "CNY" : "USD");

  const traceAppUrl = useMemo(() => getTraceAppUrlForLocale(locale), [locale]);

  const creditAnchor = useMemo(
    () => (currency === "CNY" ? t("creditAnchorCny") : t("creditAnchor")),
    [currency, t],
  );

  return (
    <div>
      <div className={cn("mx-auto max-w-3xl px-6 py-8 text-center md:px-10 md:py-10", MARKETING_GRADIENT_CARD)}>
        <div className="relative mx-auto flex h-16 w-16 items-center justify-center">
          <div
            className="absolute inset-0 rounded-full opacity-80"
            style={{ background: "radial-gradient(circle, rgba(111,76,255,0.18) 0%, transparent 72%)" }}
            aria-hidden
          />
          <HootrixCoinIcon className="relative h-14 w-14 drop-shadow-[0_6px_16px_rgba(111,76,255,0.28)]" />
        </div>
        <h2 className="mt-5 text-balance text-xl font-semibold tracking-tight text-foreground md:text-2xl">
          {t("freeCreditsBannerTitle")}
        </h2>
        <p className="mx-auto mt-3 max-w-xl text-pretty text-sm leading-relaxed text-muted-foreground md:text-base">
          {t("freeCreditsBannerBody")}
        </p>
        {authed ? (
          <a
            href={traceAppUrl}
            target="_blank"
            rel="noopener noreferrer"
            className={cn(siteBtnBrandGradient("mt-6"), "inline-flex")}
          >
            <Play className="size-4 shrink-0" strokeWidth={2} aria-hidden />
            {t("freeCreditsBannerCtaAuthed")}
          </a>
        ) : (
          <Link href="/register" className={cn(siteBtnBrandGradient("mt-6"), "inline-flex")}>
            {t("freeCreditsBannerCta")}
            <ArrowRight className="size-4 shrink-0" strokeWidth={2.25} aria-hidden />
          </Link>
        )}
      </div>

      <div className="mt-16 text-center">
        <MarketingSectionEyebrow>{t("packagesEyebrow")}</MarketingSectionEyebrow>
        <h2 className="mt-4 text-balance text-2xl font-semibold tracking-tight text-foreground md:text-3xl">
          {t("packagesTitle")}
        </h2>
      </div>

      <div className="mx-auto mt-8 flex w-full max-w-lg flex-col items-center gap-3 sm:flex-row sm:justify-center">
        <span className="text-xs font-medium uppercase tracking-wider text-muted-foreground">{t("currencyLabel")}</span>
        <div
          className="inline-flex rounded-full border border-border bg-muted/50 p-1"
          role="group"
          aria-label={t("currencyAria")}
        >
          {(["USD", "CNY"] as const).map((c) => (
            <button
              key={c}
              type="button"
              className={cn(
                "rounded-full px-4 py-2 text-sm font-semibold transition",
                currency === c
                  ? "bg-background text-foreground shadow-sm ring-1 ring-[var(--brand)]/25"
                  : "text-muted-foreground hover:text-foreground",
              )}
              onClick={() => setCurrency(c)}
            >
              {c === "USD" ? t("currencyUsd") : t("currencyCny")}
            </button>
          ))}
        </div>
        <span className="rounded-full bg-[rgba(111,76,255,0.08)] px-2.5 py-1 text-xs font-medium text-[var(--brand)]">
          {creditAnchor}
        </span>
      </div>

      <div className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4 lg:gap-5">
        {PACKAGES.map((pkg) => {
          const priceCents = currency === "USD" ? pkg.priceUsdCents : pkg.priceCnyCents;
          const labels = packageLabels(pkg.slug, t);

          return (
            <div
              key={pkg.slug}
              className={cn(
                "relative flex flex-col rounded-[1.25rem] border border-border bg-card p-6 shadow-sm transition-shadow hover:shadow-md",
                labels.highlight &&
                  "border-[var(--brand)]/30 bg-gradient-to-br from-[#f3edff]/70 via-card to-card shadow-[0_8px_32px_rgba(111,76,255,0.1)] ring-1 ring-[var(--brand)]/15 lg:-mt-1",
              )}
            >
              {labels.badge ? (
                <span className="absolute -top-3 left-1/2 -translate-x-1/2 rounded-full bg-gradient-to-r from-[var(--brand-gradient-start)] via-[var(--brand-gradient-mid)] to-[var(--brand-gradient-end)] px-3 py-1 text-[11px] font-bold uppercase tracking-wide text-white shadow-[0_4px_12px_rgba(111,76,255,0.35)]">
                  {labels.badge}
                </span>
              ) : null}
              <p className={cn("text-sm font-semibold text-foreground", labels.highlight && "mt-2")}>
                {t(PKG_NAME_KEYS[pkg.slug])}
              </p>
              <p className="mt-3 text-3xl font-semibold tracking-tight tabular-nums text-foreground">
                {formatMoney(priceCents, currency, locale)}
              </p>
              <p className="mt-1 flex items-center gap-1.5 text-sm text-muted-foreground">
                <HootrixCoinIcon className="h-4 w-4" />
                {formatCredits(pkg.credits, locale)} {t("creditsUnit")}
              </p>
              {labels.savings ? (
                <p className="mt-2 text-xs font-semibold text-[var(--brand)]">{labels.savings}</p>
              ) : null}
              <p className="mt-3 text-xs text-muted-foreground">{t("validOneYear")}</p>
              <div className="mt-6 flex-1" />
              <Link
                href="/settings/billing"
                className={cn(
                  labels.highlight ? siteBtnBrandGradient("w-full") : siteBtnBrandOutline("w-full justify-center"),
                )}
              >
                {t("pkgCta")}
              </Link>
            </div>
          );
        })}
      </div>

      <p className="mx-auto mt-6 max-w-2xl text-center text-xs leading-relaxed text-muted-foreground md:text-sm">
        {t("paymentNote")}
      </p>
    </div>
  );
}
