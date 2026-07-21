import { getTranslations } from "next-intl/server";
import { ArrowRight } from "lucide-react";

import { TryDemoCta } from "@/components/marketing/try-demo-cta";
import { MARKETING_DARK_CTA_CARD } from "@/components/marketing/marketing-section-eyebrow";
import { siteBtnBrandGradient, siteBtnOnDarkOutline } from "@/lib/site-button-styles";
import { CODE_ONBOARDING_SECTION_ID } from "@/lib/marketing-agents";
import { cn } from "@/lib/utils";

type Props = Record<string, never>;

export async function MarketingHomeCtaBand(_props: Props) {
  const t = await getTranslations("home");
  return (
    <section className="border-b border-border">
      <div className="mx-auto w-full max-w-6xl px-4 py-16 md:py-20">
        <div
          className={cn(
            MARKETING_DARK_CTA_CARD,
            "relative overflow-hidden px-6 py-10 text-center sm:px-10 sm:py-14",
          )}
        >
          <div
            className="pointer-events-none absolute -right-20 -top-20 size-64 rounded-full bg-[var(--brand)]/20 blur-3xl"
            aria-hidden
          />
          <div
            className="pointer-events-none absolute -bottom-16 -left-16 size-48 rounded-full bg-[#4f86f7]/20 blur-3xl"
            aria-hidden
          />

          <div className="relative mx-auto max-w-2xl">
            <h2 className="text-balance text-2xl font-semibold tracking-tight text-white md:text-3xl lg:text-4xl">
              {t("ctaBandTitle")}
            </h2>
            <p className="mx-auto mt-4 max-w-xl text-pretty text-sm leading-relaxed text-white/70 md:text-base">
              {t("ctaBandSub")}
            </p>
            <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
              <a href={`#${CODE_ONBOARDING_SECTION_ID}`} className={siteBtnBrandGradient()}>
                {t("ctaPrimary")}
                <ArrowRight className="size-4 shrink-0" strokeWidth={2.25} aria-hidden />
              </a>
              <TryDemoCta className={siteBtnOnDarkOutline("gap-2 rounded-full")} />
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
