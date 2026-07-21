import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";

import { MarketingReveal } from "@/components/marketing/marketing-reveal";
import { MarketingHeroAmbient } from "@/components/marketing/marketing-hero-ambient";
import { MarketingHeroEntrance } from "@/components/marketing/marketing-hero-entrance";
import { MarketingHeroAgentStrip } from "@/components/marketing/marketing-hero-agent-strip";
import { MarketingHeroLeftColumn } from "@/components/marketing/marketing-hero-left-column";
import { MarketingHeroRightColumn } from "@/components/marketing/marketing-hero-right-column";
import { MarketingCodeOnboarding } from "@/components/marketing/marketing-code-onboarding";
import { MarketingSageIntro } from "@/components/marketing/marketing-sage-intro";
import { MarketingFaqItem } from "@/components/marketing/marketing-faq-item";
import {
  MarketingSection,
  MarketingSectionHeader,
} from "@/components/marketing/marketing-section-eyebrow";
import { getMainSitePublicUrl } from "@/lib/site-url";
import { routing, type AppLocale } from "@/i18n/routing";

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
  const t = await getTranslations({ locale, namespace: "meta" });
  const base = getMainSitePublicUrl();
  const path = "";
  const canonical = new URL(`/${locale}${path}`, base).toString();
  const languages = Object.fromEntries(
    routing.locales.map((l) => [l, new URL(`/${l}${path}`, base).toString()]),
  ) as Record<string, string>;

  return {
    title: { absolute: t("title") },
    description: t("description"),
    alternates: { canonical, languages },
    openGraph: {
      title: t("title"),
      description: t("description"),
      url: canonical,
      locale: locale === "zh-CN" ? "zh_CN" : "en_US",
    },
  };
}

/** 与 `SiteMarketingHeader` / `SiteFooter` 一致的横向栅格（max-w-6xl + px-4） */
const PAGE_SHELL = "relative mx-auto w-full max-w-6xl px-4";

export default async function HomePage() {
  const t = await getTranslations("home");
  return (
    <div className="bg-background">
      {/* Hero */}
      <section className="relative overflow-hidden border-b border-border">
        <MarketingHeroAmbient />
        <div className={PAGE_SHELL}>
          <div className="pb-14 pt-12 md:pb-20 md:pt-16">
            <MarketingHeroEntrance>
              <div className="grid items-stretch gap-10 lg:grid-cols-[minmax(0,1fr)_minmax(0,0.92fr)] lg:gap-12 xl:gap-16">
                <MarketingHeroLeftColumn />

                <MarketingHeroRightColumn />
              </div>

              <MarketingHeroAgentStrip />
            </MarketingHeroEntrance>
          </div>
        </div>
      </section>

      {/* Sage → 接入 → FAQ */}
      <MarketingReveal>
        <MarketingSageIntro />
      </MarketingReveal>

      <MarketingReveal>
        <MarketingCodeOnboarding />
      </MarketingReveal>

      <MarketingSection id="faq" variant="default" innerClassName="py-16 md:py-20">
        <MarketingReveal>
          <MarketingSectionHeader title={t("faqTitle")} />
          <div className="mt-10 grid grid-cols-2 gap-3 md:gap-4">
            <MarketingFaqItem q={t("faq1Q")} a={t("faq1A")} />
            <MarketingFaqItem q={t("faq2Q")} a={t("faq2A")} />
            <MarketingFaqItem q={t("faq3Q")} a={t("faq3A")} />
            <MarketingFaqItem q={t("faq4Q")} a={t("faq4A")} />
            <MarketingFaqItem q={t("faq5Q")} a={t("faq5A")} />
            <MarketingFaqItem q={t("faq6Q")} a={t("faq6A")} />
          </div>
        </MarketingReveal>
      </MarketingSection>
    </div>
  );
}
