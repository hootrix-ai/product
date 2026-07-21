"use client";

import * as Tooltip from "@radix-ui/react-tooltip";
import { ArrowRight, CalendarDays, Download, Droplet, ExternalLink, Gift, ScrollText } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";

import { HootrixCoinIcon } from "@/components/brand/hootrix-coin-icon";
import { UsageHistoryChart } from "@/components/credits/usage-history-chart";
import { MarketingModal } from "@/components/marketing/marketing-modal";
import { useMessage } from "@/components/message-provider";
import { Link, useRouter } from "@/i18n/navigation";
import { apiFetch } from "@/lib/api";
import { formatLedgerConsumptionDetail, ledgerTypeLabel, type LedgerConsumptionDetail } from "@/lib/credits-api";
import { getAccessToken } from "@/lib/auth-session";
import { getBillingCreditsDocsUrl } from "@/lib/public-docs-url";
import { readApiErrorMessage } from "@/lib/read-api-error";
import { siteBtnAccent, siteBtnBrandGradient, siteBtnOutline } from "@/lib/site-button-styles";
import { cn } from "@/lib/utils";
import type { AppLocale } from "@/i18n/routing";

type Balance = { available: number; deficit: boolean; used_this_month?: number; next_reset_at?: string };
type Package = {
  slug: string;
  credits: number;
  price_usd_cents: number;
  price_cny_cents: number;
  savings_label_en?: string;
  savings_label_zh?: string;
};
type UsageDay = {
  date: string;
  by_meter: Record<string, number>;
  total: number;
};
type LedgerItem = {
  id: string;
  type: string;
  original_credits?: number;
  remaining_credits?: number;
  amount?: number;
  status: string;
  granted_at: string;
  expires_at?: string;
  amount_paid_cents?: number;
  currency?: string;
  invoice_pdf_url?: string;
  provider_receipt_ref?: string;
  consumption_detail?: LedgerConsumptionDetail;
};

function formatCredits(n: number, locale: AppLocale) {
  return new Intl.NumberFormat(locale === "zh-CN" ? "zh-CN" : "en-US", {
    maximumFractionDigits: 2,
  }).format(n);
}

function formatMoney(cents: number, currency: string, locale: AppLocale) {
  return new Intl.NumberFormat(locale === "zh-CN" ? "zh-CN" : "en-US", {
    style: "currency",
    currency: currency === "CNY" ? "CNY" : "USD",
  }).format(cents / 100);
}

function packageSavingsLabel(
  pkg: Package,
  locale: AppLocale,
  fallback: (key: "pkgProSavings" | "pkgScaleSavings") => string,
) {
  if (pkg.slug === "pro") return fallback("pkgProSavings");
  if (pkg.slug === "scale") return fallback("pkgScaleSavings");
  const fromApi = locale === "zh-CN" ? pkg.savings_label_zh : pkg.savings_label_en;
  return fromApi || undefined;
}

export function BillingCreditsPanel() {
  const t = useTranslations("settings");
  const tPricing = useTranslations("pricing");
  const locale = useLocale() as AppLocale;
  const message = useMessage();
  const router = useRouter();
  const searchParams = useSearchParams();
  const handledReturnOrderRef = useRef<string | null>(null);
  const [balance, setBalance] = useState<Balance | null>(null);
  const [lowBalance, setLowBalance] = useState(false);
  const [packages, setPackages] = useState<Package[]>([]);
  const [usageDays, setUsageDays] = useState<UsageDay[]>([]);
  const [ledger, setLedger] = useState<LedgerItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [provider, setProvider] = useState<"stripe" | "wechat_pay" | "alipay">(
    locale === "zh-CN" ? "wechat_pay" : "stripe",
  );
  const [checkoutBusy, setCheckoutBusy] = useState<string | null>(null);
  const [qrPayModal, setQrPayModal] = useState<{
    orderId: string;
    codeUrl?: string;
    checkoutUrl?: string;
    provider: "wechat_pay" | "alipay";
  } | null>(null);

  const load = useCallback(async () => {
    const token = getAccessToken();
    if (!token) {
      router.replace("/login");
      return;
    }
    setLoading(true);
    try {
      const [balRes, pkgRes, ledgerRes, usageRes] = await Promise.all([
        apiFetch("/api/v1/users/me/credits/balance", { locale, accessToken: token }),
        apiFetch("/api/v1/users/me/credits/packages", { locale, accessToken: token }),
        apiFetch("/api/v1/users/me/credits/ledger?page=1&page_size=20", { locale, accessToken: token }),
        apiFetch("/api/v1/users/me/credits/usage?days=30", { locale, accessToken: token }),
      ]);
      if (balRes.status === 401) {
        router.replace("/login");
        return;
      }
      const balData = (await balRes.json()) as Balance;
      const pkgData = (await pkgRes.json()) as { packages?: Package[] };
      const ledgerData = (await ledgerRes.json()) as { items?: LedgerItem[] };
      const usageData = (await usageRes.json()) as { items?: UsageDay[] };
      setBalance(balData);
      setLowBalance(!balData.deficit && balData.available > 0 && balData.available <= 10);
      setPackages(pkgData.packages ?? []);
      setUsageDays(usageData.items ?? []);
      setLedger(ledgerData.items ?? []);
    } catch {
      message.error(t("errorGeneric"));
    } finally {
      setLoading(false);
    }
  }, [locale, message, router, t]);

  useEffect(() => {
    void load();
  }, [load]);

  const fetchOrderStatus = useCallback(
    async (orderId: string) => {
      const token = getAccessToken();
      if (!token) return null;
      const res = await apiFetch(`/api/v1/users/me/credits/orders/${orderId}`, {
        locale,
        accessToken: token,
      });
      if (!res.ok) return null;
      return (await res.json()) as { status?: string };
    },
    [locale],
  );

  const completePaidOrder = useCallback(
    (closeModal = true) => {
      if (closeModal) setQrPayModal(null);
      message.success(t("billingPaymentSuccess"));
      void load();
    },
    [load, message, t],
  );

  // Alipay page-pay return_url lands here with ?order_id=…
  useEffect(() => {
    const orderId = searchParams.get("order_id")?.trim();
    if (!orderId || handledReturnOrderRef.current === orderId) return;
    handledReturnOrderRef.current = orderId;

    void (async () => {
      const data = await fetchOrderStatus(orderId);
      if (data?.status === "paid") {
        router.replace("/settings/billing");
        completePaidOrder();
        return;
      }
      // Sandbox sync return may arrive before webhook/query; poll briefly.
      for (let i = 0; i < 10; i++) {
        await new Promise((r) => setTimeout(r, 2000));
        const retry = await fetchOrderStatus(orderId);
        if (retry?.status === "paid") {
          router.replace("/settings/billing");
          completePaidOrder();
          return;
        }
      }
      router.replace("/settings/billing");
    })();
  }, [searchParams, fetchOrderStatus, completePaidOrder, router]);

  // QR modal: auto-poll so user need not wait for redirect (precreate / wechat).
  useEffect(() => {
    if (!qrPayModal) return;
    let cancelled = false;

    void (async () => {
      const data = await fetchOrderStatus(qrPayModal.orderId);
      if (!cancelled && data?.status === "paid") {
        completePaidOrder();
      }
    })();

    const timer = setInterval(() => {
      void (async () => {
        const data = await fetchOrderStatus(qrPayModal.orderId);
        if (!cancelled && data?.status === "paid") {
          completePaidOrder();
        }
      })();
    }, 3000);

    return () => {
      cancelled = true;
      clearInterval(timer);
    };
  }, [qrPayModal, fetchOrderStatus, completePaidOrder]);

  async function startCheckout(slug: string) {
    if (checkoutBusy) return;
    const token = getAccessToken();
    if (!token) return;
    setCheckoutBusy(slug);
    try {
      const res = await apiFetch("/api/v1/users/me/credits/checkout", {
        locale,
        accessToken: token,
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          package_slug: slug,
          provider,
          idempotency_key: `${slug}:${provider}:${Date.now()}`,
        }),
      });
      const data = (await res.json()) as Record<string, unknown>;
      if (!res.ok) {
        message.error(readApiErrorMessage(data) ?? t("errorGeneric"));
        setCheckoutBusy(null);
        return;
      }
      const orderId = data.order_id ? String(data.order_id) : "";
      const codeUrl = data.code_url ? String(data.code_url) : "";
      const checkoutUrl = data.checkout_url ? String(data.checkout_url) : "";

      if (provider === "wechat_pay" && codeUrl && orderId) {
        setQrPayModal({ orderId, codeUrl, provider });
        setCheckoutBusy(null);
        return;
      }
      if (provider === "alipay" && orderId && (codeUrl || checkoutUrl)) {
        setQrPayModal({
          orderId,
          codeUrl: codeUrl || undefined,
          checkoutUrl: checkoutUrl || undefined,
          provider,
        });
        setCheckoutBusy(null);
        return;
      }
      if (checkoutUrl) {
        window.location.href = checkoutUrl;
        return;
      }
      setCheckoutBusy(null);
    } catch {
      message.error(t("errorGeneric"));
      setCheckoutBusy(null);
    }
  }

  async function pollQrPayOrder() {
    if (!qrPayModal) return;
    const data = await fetchOrderStatus(qrPayModal.orderId);
    if (data?.status === "paid") {
      completePaidOrder();
      return;
    }
    message.success(t("billingQrPollPending"));
  }

  if (loading) {
    return <p className="text-sm text-muted-foreground">{t("loading")}</p>;
  }

  const billingRulesDocsUrl = getBillingCreditsDocsUrl(locale);

  return (
    <div className="space-y-10">
      <div>
        <div
          className={cn(
            "rounded-2xl border bg-card p-6 shadow-sm",
            balance?.deficit && "border-amber-500/30 bg-amber-500/5",
          )}
        >
        <div className="flex flex-wrap items-center justify-between gap-6">
          <div className="flex items-center gap-3">
            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-accent/10">
              <HootrixCoinIcon className="h-10 w-10" />
            </span>
            <div>
              <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                {t("billingBalanceLabel")}
              </p>
              <p className="text-3xl font-semibold tracking-tight tabular-nums">
                {formatCredits(balance?.available ?? 0, locale)}
              </p>
            </div>
          </div>

          <div className="ml-auto flex flex-wrap gap-8 sm:gap-10">
            <div className="flex items-center gap-3">
              <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-accent/10 text-accent">
                <Droplet className="h-4 w-4" aria-hidden />
              </span>
              <div>
                <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                  {t("billingUsedThisMonthLabel")}
                </p>
                <p className="text-lg font-semibold tracking-tight tabular-nums">
                  {formatCredits(balance?.used_this_month ?? 0, locale)}
                </p>
              </div>
            </div>

            <div className="flex items-center gap-3">
              <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-accent/10 text-accent">
                <CalendarDays className="h-4 w-4" aria-hidden />
              </span>
              <div>
                <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                  {t("billingNextResetLabel")}
                </p>
                <p className="text-lg font-semibold tracking-tight tabular-nums">
                  {balance?.next_reset_at ?? "—"}
                </p>
              </div>
            </div>
          </div>
        </div>
        {balance?.deficit ? (
          <p className="mt-4 text-sm text-amber-700 dark:text-amber-300">{t("billingDeficitWarning")}</p>
        ) : lowBalance ? (
          <p className="mt-4 text-sm text-amber-700/90 dark:text-amber-300/90">{t("billingLowBalanceWarning")}</p>
        ) : null}
        </div>
        <Link
          href="/settings/referral"
          className="group mt-4 flex flex-col gap-3 rounded-xl border border-border bg-muted/30 px-4 py-3.5 transition hover:border-[var(--brand)]/25 hover:bg-[rgba(111,76,255,0.04)] hover:shadow-sm sm:flex-row sm:items-center sm:gap-4"
        >
          <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-[rgba(111,76,255,0.1)] text-[var(--brand)]">
            <Gift className="h-5 w-5" aria-hidden />
          </span>
          <span className="min-w-0 flex-1">
            <span className="block text-sm font-semibold text-foreground">{t("billingReferralTitle")}</span>
            <span className="mt-0.5 block text-xs leading-relaxed text-muted-foreground">{t("billingReferralDesc")}</span>
          </span>
          <span className="inline-flex shrink-0 items-center gap-1 self-start text-xs font-medium text-[var(--brand)] sm:self-center">
            {t("billingReferralCta")}
            <ArrowRight className="h-3.5 w-3.5 transition group-hover:translate-x-0.5" aria-hidden />
          </span>
        </Link>
      </div>

      <div>
        <h2 className="text-lg font-semibold">{t("billingPackagesTitle")}</h2>
        <div className="mt-4 flex flex-wrap gap-2">
          {(["stripe", "wechat_pay", "alipay"] as const).map((p) => (
            <button
              key={p}
              type="button"
              disabled={checkoutBusy !== null}
              onClick={() => setProvider(p)}
              className={cn(
                "rounded-full border px-3 py-1.5 text-xs font-medium transition",
                provider === p
                  ? "border-[var(--brand)]/30 bg-[rgba(111,76,255,0.08)] text-[var(--brand)] ring-1 ring-[var(--brand)]/20"
                  : "border-border text-muted-foreground hover:bg-muted",
              )}
            >
              {t(`billingProvider_${p}`)}
            </button>
          ))}
        </div>
        <div className="mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {packages.map((pkg) => {
            const savings = packageSavingsLabel(pkg, locale, tPricing);
            const priceCents = provider === "stripe" ? pkg.price_usd_cents : pkg.price_cny_cents;
            const currency = provider === "stripe" ? "USD" : "CNY";
            return (
              <div
                key={pkg.slug}
                className={cn(
                  "flex flex-col rounded-2xl border border-border bg-card p-5 shadow-sm",
                  pkg.slug === "scale" &&
                    "border-[var(--brand)]/30 bg-gradient-to-br from-[#f3edff]/70 via-card to-card shadow-[0_8px_32px_rgba(111,76,255,0.1)] ring-1 ring-[var(--brand)]/15",
                )}
              >
                <p className="text-sm font-semibold capitalize">{pkg.slug}</p>
                <p className="mt-2 text-2xl font-semibold">{formatMoney(priceCents, currency, locale)}</p>
                <p className="mt-1 text-sm text-muted-foreground">
                  {formatCredits(pkg.credits, locale)} {t("billingCreditsUnit")}
                </p>
                {savings ? <p className="mt-2 text-xs font-semibold text-[var(--brand)]">{savings}</p> : null}
                <div className="mt-6 flex-1" />
                <Tooltip.Root>
                  <Tooltip.Trigger asChild>
                    <span className="block w-full cursor-not-allowed">
                      <button
                        type="button"
                        disabled
                        aria-disabled
                        className={cn(
                          pkg.slug === "scale"
                            ? siteBtnBrandGradient("w-full gap-2 rounded-md")
                            : siteBtnOutline("w-full gap-2"),
                        )}
                      >
                        {t("billingBuyCta")}
                      </button>
                    </span>
                  </Tooltip.Trigger>
                  <Tooltip.Portal>
                    <Tooltip.Content
                      side="top"
                      sideOffset={6}
                      collisionPadding={12}
                      className="z-[400] max-w-xs select-none rounded-full bg-zinc-900 px-2.5 py-1 text-center text-[11px] font-medium leading-tight text-white shadow-lg"
                    >
                      {t("billingBuyDisabledTooltip")}
                    </Tooltip.Content>
                  </Tooltip.Portal>
                </Tooltip.Root>
              </div>
            );
          })}
        </div>
      </div>

      <div>
        <h2 className="text-lg font-semibold">{t("billingUsageTitle")}</h2>
        <p className="mt-1 text-sm text-muted-foreground">{t("billingUsageLead", { days: 30 })}</p>
        {usageDays.every((d) => d.total <= 0) ? (
          <p className="mt-4 text-sm text-muted-foreground">{t("billingUsageEmpty")}</p>
        ) : (
          <div className="mt-4">
            <UsageHistoryChart days={usageDays} locale={locale} />
          </div>
        )}
        <a
          href={billingRulesDocsUrl}
          target="_blank"
          rel="noreferrer"
          className="mt-4 inline-flex items-center gap-2 text-sm text-accent underline-offset-2 hover:underline"
        >
          <ScrollText className="h-4 w-4 shrink-0" aria-hidden />
          {t("billingRulesDocsLink")}
          <ExternalLink className="h-3.5 w-3.5 shrink-0 opacity-70" aria-hidden />
        </a>
      </div>

      <div>
        <h2 className="text-lg font-semibold">{t("billingLedgerTitle")}</h2>
        <div className="mt-4 overflow-x-auto rounded-lg border border-border bg-background">
          <table className="min-w-full text-left text-sm">
            <thead>
              <tr className="border-b border-border bg-muted/60">
                <th className="px-4 py-2 font-medium">{t("billingColType")}</th>
                <th className="px-4 py-2 font-medium">{t("billingColDetail")}</th>
                <th className="px-4 py-2 font-medium">{t("billingColBalance")}</th>
                <th className="px-4 py-2 font-medium">{t("billingColDates")}</th>
                <th className="px-4 py-2 font-medium">{t("billingColStatus")}</th>
                <th className="px-4 py-2 font-medium">{t("billingColPaid")}</th>
              </tr>
            </thead>
            <tbody>
              {ledger.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-muted-foreground">
                    {t("billingLedgerEmpty")}
                  </td>
                </tr>
              ) : (
                ledger.map((row) => (
                  <tr key={row.id} className="border-b border-border last:border-b-0 hover:bg-muted/40">
                    <td className="px-4 py-2">{ledgerTypeLabel(row.type, locale)}</td>
                    <td className="max-w-xs px-4 py-2 text-xs text-muted-foreground">
                      {row.type === "consumption"
                        ? formatLedgerConsumptionDetail(row.consumption_detail, locale)
                        : "—"}
                    </td>
                    <td className="px-4 py-2 tabular-nums">
                      {row.type === "consumption"
                        ? `-${formatCredits(row.amount ?? 0, locale)}`
                        : `${formatCredits(row.remaining_credits ?? 0, locale)} / ${formatCredits(row.original_credits ?? 0, locale)}`}
                    </td>
                    <td className="px-4 py-2 text-xs text-muted-foreground">
                      {row.granted_at.slice(0, 19).replace("T", " ")}
                      {row.expires_at ? ` → ${row.expires_at.slice(0, 10)}` : ""}
                    </td>
                    <td className="px-4 py-2">{row.status}</td>
                    <td className="px-4 py-2">
                      {row.amount_paid_cents != null && row.currency ? (
                        <span className="inline-flex items-center gap-2">
                          {formatMoney(row.amount_paid_cents, row.currency, locale)}
                          {row.invoice_pdf_url ? (
                            <a href={row.invoice_pdf_url} target="_blank" rel="noreferrer" aria-label={t("billingDownloadInvoice")}>
                              <Download className="h-4 w-4" />
                            </a>
                          ) : null}
                        </span>
                      ) : (
                        "—"
                      )}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      <MarketingModal
        open={qrPayModal != null}
        onClose={() => setQrPayModal(null)}
        title={
          qrPayModal?.provider === "alipay"
            ? t("billingAlipayModalTitle")
            : t("billingWechatModalTitle")
        }
        closeAriaLabel={t("cancel")}
        backdropAriaLabel={t("cancel")}
      >
        {qrPayModal ? (
          <div className="flex flex-col items-center gap-4">
            {qrPayModal.checkoutUrl && qrPayModal.provider === "alipay" ? (
              <>
                <p className="text-center text-sm text-foreground/90">{t("billingAlipaySandboxLoginLead")}</p>
                <ol className="list-decimal space-y-1 pl-5 text-left text-xs text-muted-foreground">
                  <li>{t("billingAlipaySandboxStep1")}</li>
                  <li>{t("billingAlipaySandboxStep2")}</li>
                  <li>{t("billingAlipaySandboxStep3")}</li>
                </ol>
                <a
                  href={qrPayModal.checkoutUrl}
                  target="_blank"
                  rel="noreferrer"
                  className={siteBtnAccent()}
                >
                  {t("billingAlipayOpenCashier")}
                </a>
              </>
            ) : null}
            {qrPayModal.codeUrl ? (
              <>
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img
                  src={`https://api.qrserver.com/v1/create-qr-code/?size=200x200&data=${encodeURIComponent(qrPayModal.codeUrl)}`}
                  alt=""
                  className="rounded-xl border border-border"
                  width={200}
                  height={200}
                />
                {qrPayModal.provider === "alipay" ? (
                  <p className="text-center text-xs text-muted-foreground">{t("billingAlipaySandboxHint")}</p>
                ) : null}
              </>
            ) : null}
            <p className="text-center text-xs text-muted-foreground">{t("billingQrAutoSyncHint")}</p>
            <button type="button" className={siteBtnOutline()} onClick={() => void pollQrPayOrder()}>
              {t("billingQrPoll")}
            </button>
          </div>
        ) : null}
      </MarketingModal>
    </div>
  );
}
