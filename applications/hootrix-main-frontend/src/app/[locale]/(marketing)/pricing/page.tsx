import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";

import { MarketingFaqItem } from "@/components/marketing/marketing-faq-item";
import { MarketingSectionHeader } from "@/components/marketing/marketing-section-eyebrow";
import { MarketingReveal } from "@/components/marketing/marketing-reveal";
import { PricingHeroGlow } from "@/components/marketing/pricing-hero-glow";
import { PricingTierCards } from "@/components/marketing/pricing-tier-cards";
import { getMainSitePublicUrl } from "@/lib/site-url";
import { routing, type AppLocale } from "@/i18n/routing";

const PAGE_SHELL = "relative mx-auto w-full max-w-6xl px-4";

const bonusCardClass =
  "rounded-[1.25rem] border border-border bg-card p-6 shadow-sm transition-shadow hover:shadow-md";

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string }>;
}): Promise<Metadata> {
  const { locale: localeParam } = await params;
  if (!routing.locales.includes(localeParam as AppLocale)) {
    return {};
  }
  const locale = localeParam as AppLocale;
  const t = await getTranslations({ locale, namespace: "pricing" });
  const base = getMainSitePublicUrl();
  const path = "/pricing";
  const canonical = new URL(`/${locale}${path}`, base).toString();
  const languages = Object.fromEntries(
    routing.locales.map((l) => [l, new URL(`/${l}${path}`, base).toString()]),
  ) as Record<string, string>;

  return {
    title: { absolute: t("metaTitle") },
    description: t("metaDescription"),
    alternates: { canonical, languages },
    openGraph: {
      title: t("metaTitle"),
      description: t("metaDescription"),
      url: canonical,
      locale: locale === "zh-CN" ? "zh_CN" : "en_US",
    },
  };
}

export default async function PricingPage() {
  const t = await getTranslations("pricing");

  return (
    <div className="bg-background">
      <section className="relative overflow-hidden border-b border-border pb-12 pt-14 md:pb-16 md:pt-20">
        <PricingHeroGlow />
        <div className={PAGE_SHELL}>
          <MarketingReveal>
            <div className="relative mx-auto max-w-3xl text-center">
              <span className="inline-flex items-center rounded-full bg-[rgba(111,76,255,0.1)] px-3.5 py-1 text-sm font-medium text-[var(--brand)]">
                {t("heroEyebrow")}
              </span>
              <h1 className="mt-5 text-balance text-3xl font-semibold tracking-tight text-foreground md:text-4xl lg:text-5xl">
                {t("heroTitle")}
              </h1>
              <p className="mx-auto mt-5 max-w-2xl text-pretty text-lg leading-relaxed text-muted-foreground md:text-xl">
                {t("heroSub")}
              </p>
            </div>
          </MarketingReveal>
          <div className="relative mt-14">
            <PricingTierCards />
          </div>
        </div>
      </section>

      <div className={PAGE_SHELL}>
        <section className="border-b border-border py-16 md:py-24">
          <MarketingReveal>
            <MarketingSectionHeader eyebrow={t("bonusEyebrow")} title={t("bonusTitle")} />
            <div className="mt-10 grid gap-4 md:grid-cols-2">
              <div className={bonusCardClass}>
                <p className="text-sm font-semibold text-foreground">{t("bonusSignupTitle")}</p>
                <p className="mt-2 text-sm leading-relaxed text-muted-foreground">{t("bonusSignupBody")}</p>
              </div>
              <div className={bonusCardClass}>
                <p className="text-sm font-semibold text-foreground">{t("bonusReferralTitle")}</p>
                <p className="mt-2 text-sm leading-relaxed text-muted-foreground">{t("bonusReferralBody")}</p>
              </div>
            </div>
          </MarketingReveal>
        </section>

        <section className="py-16 md:py-24">
          <MarketingReveal>
            <MarketingSectionHeader eyebrow={t("faqEyebrow")} title={t("faqTitle")} />
            <div className="mx-auto mt-10 max-w-3xl space-y-3">
              <MarketingFaqItem q={t("faq1Q")} a={t("faq1A")} />
              <MarketingFaqItem q={t("faq2Q")} a={t("faq2A")} />
              <MarketingFaqItem q={t("faq3Q")} a={t("faq3A")} />
              <MarketingFaqItem q={t("faq4Q")} a={t("faq4A")} />
            </div>
          </MarketingReveal>
        </section>
      </div>
    </div>
  );
}
