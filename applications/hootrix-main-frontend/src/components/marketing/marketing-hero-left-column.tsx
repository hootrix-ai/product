"use client";

import { ArrowRight } from "lucide-react";
import { useTranslations } from "next-intl";

import { TryDemoCta } from "@/components/marketing/try-demo-cta";
import { siteBtnBrandGradient } from "@/lib/site-button-styles";

export function MarketingHeroLeftColumn() {
  const t = useTranslations("home");

  return (
    <div className="relative z-10 flex h-full flex-col justify-center text-center lg:text-left">
      <div className="flex justify-center lg:justify-start">
        <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-border)] bg-[var(--brand-muted)] px-3.5 py-1 text-xs font-semibold text-[var(--brand)] sm:text-sm">
          <span className="size-1.5 rounded-full bg-[var(--brand)]" aria-hidden />
          {t("kickerText")}
        </span>
      </div>
      <h1 className="mt-6 font-semibold tracking-tight text-foreground">
        <span className="block text-4xl leading-[1.12] md:text-5xl lg:text-[3.25rem]">
          {t("heroTitleLine1")}
        </span>
        <span className="mt-4 block py-1 text-brand-gradient text-2xl leading-[1.3] sm:text-3xl md:mt-5 md:text-4xl lg:text-[2.65rem] xl:text-[3rem]">
          {t("heroTitleLine2")}
        </span>
      </h1>
      <p className="mx-auto mt-6 max-w-xl text-pretty text-base leading-relaxed text-muted-foreground md:mt-7 md:text-lg lg:mx-0">
        {t("heroSub")}
      </p>
      <div className="mt-8 flex flex-wrap items-center justify-center gap-3 lg:justify-start md:mt-10">
        <a href="#code-onboarding" className={siteBtnBrandGradient()}>
          {t("ctaPrimary")}
          <ArrowRight className="size-4 shrink-0" strokeWidth={2.25} aria-hidden />
        </a>
        <TryDemoCta />
      </div>
    </div>
  );
}
