"use client";

import { Compass, Eye, ShieldCheck, TriangleAlert } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import type { StaticImageData } from "next/image";
import { useTranslations } from "next-intl";

import { MarketingScrollStagger } from "@/components/marketing/marketing-scroll-stagger";
import {
  MarketingSection,
  MarketingSectionHeader,
} from "@/components/marketing/marketing-section-eyebrow";
import { cn } from "@/lib/utils";
import pain01 from "@/public/marketing/audience/pain-01-debug.png";
import pain02 from "@/public/marketing/audience/pain-02-agent.png";
import pain03 from "@/public/marketing/audience/pain-03-drift.png";
import pain04 from "@/public/marketing/audience/pain-04-security.png";

type PainCardConfig = {
  index: string;
  image: StaticImageData;
  titleKey: "pain1Title" | "pain2Title" | "pain3Title" | "pain4Title";
  leadKey: "pain1Lead" | "pain2Lead" | "pain3Lead" | "pain4Lead";
  listKey: "pain1List" | "pain2List" | "pain3List" | "pain4List";
  punchKey: "pain1Punch" | "pain2Punch" | "pain3Punch" | "pain4Punch";
  punchIcon: LucideIcon;
  theme: {
    card: string;
    badge: string;
    dot: string;
    punch: string;
    punchIcon: string;
  };
};

const PAIN_CARDS: PainCardConfig[] = [
  {
    index: "01",
    image: pain01,
    titleKey: "pain1Title",
    leadKey: "pain1Lead",
    listKey: "pain1List",
    punchKey: "pain1Punch",
    punchIcon: Eye,
    theme: {
      card: "border-red-100/80 bg-gradient-to-br from-[#fff5f5] via-white to-white",
      badge: "bg-[#f04438]",
      dot: "bg-[#f04438]",
      punch: "bg-[#fee4e2] text-[#b42318]",
      punchIcon: "text-[#f04438]",
    },
  },
  {
    index: "02",
    image: pain02,
    titleKey: "pain2Title",
    leadKey: "pain2Lead",
    listKey: "pain2List",
    punchKey: "pain2Punch",
    punchIcon: TriangleAlert,
    theme: {
      card: "border-orange-100/80 bg-gradient-to-br from-[#fff9f0] via-white to-white",
      badge: "bg-[#f79009]",
      dot: "bg-[#f79009]",
      punch: "bg-[#fef0c7] text-[#b54708]",
      punchIcon: "text-[#f79009]",
    },
  },
  {
    index: "03",
    image: pain03,
    titleKey: "pain3Title",
    leadKey: "pain3Lead",
    listKey: "pain3List",
    punchKey: "pain3Punch",
    punchIcon: Compass,
    theme: {
      card: "border-violet-100/80 bg-gradient-to-br from-[#f5f3ff] via-white to-white",
      badge: "bg-[#7a5af8]",
      dot: "bg-[#7a5af8]",
      punch: "bg-[#f0ebff] text-[#5925dc]",
      punchIcon: "text-[#7a5af8]",
    },
  },
  {
    index: "04",
    image: pain04,
    titleKey: "pain4Title",
    leadKey: "pain4Lead",
    listKey: "pain4List",
    punchKey: "pain4Punch",
    punchIcon: ShieldCheck,
    theme: {
      card: "border-emerald-100/80 bg-gradient-to-br from-[#f0fdf4] via-white to-white",
      badge: "bg-[#12b76a]",
      dot: "bg-[#12b76a]",
      punch: "bg-[#d1fadf] text-[#027a48]",
      punchIcon: "text-[#12b76a]",
    },
  },
];

function splitLines(text: string): string[] {
  return text
    .split("\n")
    .map((s) => s.trim())
    .filter(Boolean);
}

function PainIllustration({ image }: { image: StaticImageData }) {
  return (
    // eslint-disable-next-line @next/next/no-img-element -- PNG 在 src/public，须走 bundler
    <img
      src={image.src}
      alt=""
      width={image.width}
      height={image.height}
      className="pointer-events-none max-h-full w-auto max-w-[128%] select-none object-contain object-right"
      loading="eager"
      decoding="async"
    />
  );
}

export function MarketingPainPoints() {
  const t = useTranslations("home");

  return (
    <MarketingSection id="pain-points" variant="alt">
      <MarketingSectionHeader
        eyebrow={t("problemEyebrow")}
        title={t("problemTitle")}
        lead={t("problemSub")}
        titleClassName="text-[1.75rem] leading-snug md:text-4xl lg:text-[2.625rem] lg:leading-[1.2]"
      />

      <MarketingScrollStagger className="mt-10 grid gap-5 md:mt-14 lg:grid-cols-2 lg:gap-6">
        {PAIN_CARDS.map((card) => {
          const PunchIcon = card.punchIcon;
          const bullets = splitLines(t(card.listKey));

          return (
            <article
              key={card.index}
              className={cn(
                "overflow-hidden rounded-2xl border shadow-[0_2px_12px_rgba(15,23,42,0.05)]",
                card.theme.card,
              )}
            >
              {/* GSAP transform 不能加在 flex 布局容器上，Safari 会错乱 */}
              <div
                data-stagger-item
                className="flex min-h-[288px] flex-col sm:min-h-[300px] md:min-h-[292px] md:flex-row md:items-stretch"
              >
              <div className="relative z-10 flex min-w-0 flex-1 flex-col px-5 py-5 sm:px-6 sm:py-6 md:w-[54%] md:max-w-[54%] md:flex-none md:py-6 md:pl-6 md:pr-2 lg:pl-7 lg:pr-3">
                <div className="flex items-center gap-2.5">
                  <span
                    className={cn(
                      "flex size-7 shrink-0 items-center justify-center rounded-full text-[11px] font-bold tabular-nums text-white",
                      card.theme.badge,
                    )}
                  >
                    {card.index}
                  </span>
                  <h3 className="text-base font-semibold leading-snug text-foreground">
                    {t(card.titleKey)}
                  </h3>
                </div>

                <p className="mt-2.5 text-sm leading-relaxed text-muted-foreground">
                  {t(card.leadKey)}
                </p>

                <ul className="mt-3.5 space-y-2">
                  {bullets.map((line) => (
                    <li key={line} className="flex gap-2.5 text-sm leading-relaxed text-foreground/90">
                      <span
                        className={cn("mt-[0.55rem] size-1.5 shrink-0 rounded-full", card.theme.dot)}
                        aria-hidden
                      />
                      <span>{line}</span>
                    </li>
                  ))}
                </ul>

                <div className="mt-4 md:mt-auto md:pt-4">
                  <p
                    className={cn(
                      "inline-flex max-w-full items-center gap-2 rounded-full px-3.5 py-2 text-sm font-medium leading-snug",
                      card.theme.punch,
                    )}
                  >
                    <PunchIcon
                      className={cn("size-4 shrink-0", card.theme.punchIcon)}
                      strokeWidth={2.25}
                      aria-hidden
                    />
                    <span>{t(card.punchKey)}</span>
                  </p>
                </div>
              </div>

              <div className="flex min-h-[190px] flex-1 items-center justify-end px-2 pb-4 sm:min-h-[210px] sm:pb-5 md:w-[46%] md:flex-none md:self-stretch md:px-3 md:py-4 md:pb-4">
                <PainIllustration image={card.image} />
              </div>
              </div>
            </article>
          );
        })}
      </MarketingScrollStagger>
    </MarketingSection>
  );
}
