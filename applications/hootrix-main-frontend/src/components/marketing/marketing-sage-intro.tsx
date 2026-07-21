"use client";

import { LineChart, MessageSquarePlus, Target } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { useTranslations } from "next-intl";

import { MarketingScrollStagger } from "@/components/marketing/marketing-scroll-stagger";
import {
  MarketingSection,
  MarketingSectionHeader,
} from "@/components/marketing/marketing-section-eyebrow";
// import sageAvatar from "@/public/marketing/audience/owl-h.png";
import sageAvatar from "@/public/hootrix-logo-glass.png";

const BAR_ROWS = [
  { label: "run-a3f2", width: "92%", color: "#7a5af8" },
  { label: "run-9c1e", width: "78%", color: "#9b8afb" },
  { label: "run-7b04", width: "64%", color: "#b4a5fc" },
  { label: "run-2d88", width: "51%", color: "#c4b5fd" },
  { label: "run-5e61", width: "38%", color: "#ddd6fe" },
] as const;

const DONUT_SEGMENTS = [
  { color: "#7a5af8", label: "42%", nameKey: "sageIntroDonutCache" as const },
  { color: "#f670c7", label: "33%", nameKey: "sageIntroDonutInput" as const },
  { color: "#fdb022", label: "25%", nameKey: "sageIntroDonutOutput" as const },
] as const;

const FEATURE_CARDS: {
  icon: LucideIcon;
  titleKey: "sageIntroFeature1Title" | "sageIntroFeature2Title" | "sageIntroFeature3Title";
  descKey: "sageIntroFeature1Desc" | "sageIntroFeature2Desc" | "sageIntroFeature3Desc";
}[] = [
  { icon: Target, titleKey: "sageIntroFeature1Title", descKey: "sageIntroFeature1Desc" },
  { icon: LineChart, titleKey: "sageIntroFeature2Title", descKey: "sageIntroFeature2Desc" },
  { icon: MessageSquarePlus, titleKey: "sageIntroFeature3Title", descKey: "sageIntroFeature3Desc" },
];

const PROMPT_KEYS = ["sageIntroPrompt1", "sageIntroPrompt2", "sageIntroPrompt3"] as const;

function SageChatPreviews() {
  const t = useTranslations("home");

  return (
    <div
      className="relative mx-auto w-full max-w-xl lg:max-w-none"
      style={{ aspectRatio: "548 / 420" }}
      aria-hidden
    >
      <div className="pointer-events-none absolute inset-0 overflow-hidden rounded-[2rem]">
        <div className="absolute -right-8 top-0 size-40 rounded-full bg-[#7a5af8]/10 blur-3xl md:size-48" />
        <div className="absolute bottom-0 left-1/4 size-32 rounded-full bg-[#fdb022]/10 blur-3xl md:size-40" />
      </div>

      <div className="absolute left-0 top-[2%] z-[1] w-[min(58%,320px)] rounded-2xl border border-white/90 bg-white p-3 shadow-[0_20px_48px_rgba(15,23,42,0.1)] sm:p-4">
        <div className="flex items-center gap-2.5 border-b border-border/60 pb-2.5">
          <div className="flex size-8 shrink-0 items-center justify-center overflow-hidden rounded-full border border-border/50 bg-white p-1">
            {/* eslint-disable-next-line @next/next/no-img-element -- PNG 在 src/public，须走 bundler */}
            <img
              src={sageAvatar.src}
              alt=""
              width={32}
              height={32}
              className="size-full object-contain"
            />
          </div>
          <div className="min-w-0">
            <p className="text-xs font-semibold text-foreground sm:text-sm">Sage</p>
            <p className="truncate text-[10px] text-muted-foreground sm:text-[11px]">
              {t("sageIntroChatStatus")}
            </p>
          </div>
        </div>

        <div className="mt-3 space-y-2.5">
          <div className="ml-auto max-w-[88%] rounded-2xl rounded-tr-md bg-[#f4f0ff] px-3 py-2 text-[11px] leading-relaxed text-foreground sm:text-xs">
            {t("sageIntroChatQuestion")}
          </div>
          <div className="max-w-[95%] rounded-2xl rounded-tl-md border border-border/50 bg-[#fafafa] px-3 py-2.5 text-[11px] leading-relaxed text-foreground/90 sm:text-xs">
            {t("sageIntroChatAnswer")}
          </div>
        </div>

        <div className="mt-3 rounded-xl border border-border/50 bg-white p-2.5 sm:p-3">
          <p className="text-[10px] font-semibold text-foreground sm:text-[11px]">
            {t("sageIntroChartTitle")}
          </p>
          <div className="mt-2.5 space-y-1.5">
            {BAR_ROWS.map((row) => (
              <div key={row.label} className="flex items-center gap-2">
                <span className="w-14 shrink-0 truncate font-mono text-[9px] text-muted-foreground sm:text-[10px]">
                  {row.label}
                </span>
                <div className="h-2 min-w-0 flex-1 overflow-hidden rounded-full bg-[#f4f0ff]">
                  <div
                    className="h-full rounded-full"
                    style={{ width: row.width, backgroundColor: row.color }}
                  />
                </div>
              </div>
            ))}
          </div>
        </div>

        <div className="mt-2.5 flex items-center gap-2 rounded-xl border border-border/60 bg-[#fafafa] px-2.5 py-1.5">
          <span className="min-w-0 flex-1 truncate text-[10px] text-muted-foreground sm:text-[11px]">
            {t("sageIntroChatInputPlaceholder")}
          </span>
          <span className="shrink-0 rounded-md bg-[var(--brand)] px-2 py-0.5 text-[9px] font-medium text-white sm:text-[10px]">
            {t("sageIntroChatSend")}
          </span>
        </div>
      </div>

      <div className="absolute right-0 top-[18%] z-[2] w-[min(52%,290px)] rounded-2xl border border-white/90 bg-white p-3 shadow-[0_16px_40px_rgba(111,76,255,0.12)] sm:p-4">
        <div className="space-y-1.5 text-[10px] sm:text-[11px]">
          {(
            [
              ["sageIntroCostCache", "1.2M", "sageIntroCostCacheLabel"],
              ["sageIntroCostOutput", "842K", "sageIntroCostOutputLabel"],
              ["sageIntroCostTotal", "2.4M", "sageIntroCostTotalLabel"],
            ] as const
          ).map(([valueKey, value, labelKey]) => (
            <div
              key={valueKey}
              className="flex items-center justify-between gap-2 border-b border-border/40 pb-1.5 last:border-0 last:pb-0"
            >
              <span className="text-muted-foreground">{t(labelKey)}</span>
              <span className="font-mono font-medium tabular-nums text-foreground">{value}</span>
            </div>
          ))}
        </div>

        <div className="mt-3 rounded-xl bg-[#f6f4ff] p-2.5 sm:p-3">
          <p className="text-[10px] font-semibold text-foreground sm:text-[11px]">
            {t("sageIntroDonutTitle")}
          </p>
          <div className="mt-2 flex items-center gap-3">
            <svg viewBox="0 0 40 40" className="size-11 shrink-0 sm:size-12" aria-hidden>
              <circle cx="20" cy="20" r="13" fill="none" stroke="#ede9fe" strokeWidth="6" />
              <circle
                cx="20"
                cy="20"
                r="13"
                fill="none"
                stroke={DONUT_SEGMENTS[0].color}
                strokeWidth="6"
                strokeDasharray="34 82"
                strokeLinecap="round"
                transform="rotate(-90 20 20)"
              />
              <circle
                cx="20"
                cy="20"
                r="13"
                fill="none"
                stroke={DONUT_SEGMENTS[1].color}
                strokeWidth="6"
                strokeDasharray="27 82"
                strokeDashoffset="-34"
                strokeLinecap="round"
                transform="rotate(-90 20 20)"
              />
              <circle
                cx="20"
                cy="20"
                r="13"
                fill="none"
                stroke={DONUT_SEGMENTS[2].color}
                strokeWidth="6"
                strokeDasharray="21 82"
                strokeDashoffset="-61"
                strokeLinecap="round"
                transform="rotate(-90 20 20)"
              />
            </svg>
            <div className="min-w-0 space-y-1">
              {DONUT_SEGMENTS.map(({ color, label, nameKey }) => (
                <div key={nameKey} className="flex items-center gap-1.5 text-[9px] sm:text-[10px]">
                  <span className="size-2 shrink-0 rounded-full" style={{ backgroundColor: color }} />
                  <span className="text-muted-foreground">{t(nameKey)}</span>
                  <span className="ml-auto font-medium tabular-nums text-foreground">{label}</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export function MarketingSageIntro() {
  const t = useTranslations("home");

  return (
    <MarketingSection id="sage" variant="alt" aria-labelledby="sage-intro-title">
      <MarketingSectionHeader
        eyebrow={
          <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-border)] bg-[var(--brand-muted)] px-3.5 py-1 text-sm font-medium text-[var(--brand)]">
            {/* eslint-disable-next-line @next/next/no-img-element -- PNG 在 src/public，须走 bundler */}
            <img
              src={sageAvatar.src}
              alt=""
              width={20}
              height={20}
              className="size-5 object-contain"
            />
            {t("sageIntroEyebrow")}
          </span>
        }
        title={t("sageIntroTitle")}
        lead={t("sageIntroSub")}
        titleId="sage-intro-title"
        titleClassName="text-[1.75rem] leading-snug md:text-4xl lg:text-[2.625rem] lg:leading-[1.2]"
      />

      <div className="mt-12 grid items-center gap-10 lg:mt-16 lg:grid-cols-[minmax(0,1fr)_minmax(0,0.95fr)] lg:gap-8 xl:gap-12">
        <div>
          <p className="max-w-xl text-pretty text-base leading-relaxed text-foreground/90 md:text-lg">
            {t("sageIntroDesc")}
          </p>
          <div className="mt-8 flex flex-wrap gap-2.5">
            {PROMPT_KEYS.map((key) => (
              <span
                key={key}
                className="rounded-full border border-border/80 bg-white/80 px-4 py-2 text-sm font-medium text-foreground shadow-[0_1px_4px_rgba(15,23,42,0.04)] backdrop-blur-sm"
              >
                {t(key)}
              </span>
            ))}
          </div>

          <MarketingScrollStagger className="mt-8 grid grid-cols-3 gap-3 sm:gap-4">
            {FEATURE_CARDS.map(({ icon: Icon, titleKey, descKey }) => (
              <article
                key={titleKey}
                data-stagger-item
                className="rounded-2xl border border-border/80 bg-background p-3 shadow-[0_4px_20px_rgba(15,23,42,0.04)] sm:p-4"
              >
                <div className="flex items-center gap-2">
                  <span className="flex size-6 shrink-0 items-center justify-center rounded-md bg-[var(--brand-muted)] text-[var(--brand)] sm:size-7 sm:rounded-lg">
                    <Icon className="size-3 sm:size-3.5" strokeWidth={2.25} aria-hidden />
                  </span>
                  <h3 className="min-w-0 text-xs font-semibold leading-snug text-foreground sm:text-sm">
                    {t(titleKey)}
                  </h3>
                </div>
                <p className="mt-2 text-[11px] leading-relaxed text-muted-foreground sm:mt-2.5 sm:text-xs">
                  {t(descKey)}
                </p>
              </article>
            ))}
          </MarketingScrollStagger>
        </div>

        <SageChatPreviews />
      </div>
    </MarketingSection>
  );
}
