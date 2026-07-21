"use client";

import gsap from "gsap";
import { ArrowUpRight, Check, Users } from "lucide-react";
import { useLayoutEffect, useRef } from "react";
import { useTranslations } from "next-intl";

import { MARKETING_GRADIENT_CARD } from "@/components/marketing/marketing-section-eyebrow";
import { focusCodeIntegrationFromHero } from "@/lib/marketing-integration-focus";
import { COMMUNITY_QR_ITEMS } from "@/lib/community-qr-assets";
import { HERMES_ICON_BG_CLASS, MARKETING_AGENTS, type HeroAgentId } from "@/lib/marketing-agents";
import { cn } from "@/lib/utils";

const AGENT_ACCENT: Record<HeroAgentId, { card: string; icon: string; ring: string }> = {
  openclaw: {
    card: "from-[#fff7f5]/90 via-background to-background hover:from-[#fff0ec]/95",
    icon: "bg-gradient-to-br from-[#ffe8e3] to-[#ffd4cc]/60 ring-[#f97316]/15",
    ring: "group-hover:shadow-[0_0_0_1px_rgba(249,115,22,0.18),0_16px_40px_-12px_rgba(249,115,22,0.15)]",
  },
  hermes: {
    card: "from-[rgb(227,235,255)]/35 via-background to-background hover:from-[rgb(227,235,255)]/50",
    icon: HERMES_ICON_BG_CLASS,
    ring: "group-hover:shadow-[0_0_0_1px_rgba(99,102,241,0.15),0_16px_40px_-12px_rgba(99,102,241,0.12)]",
  },
};

function svgSrc(mod: string | { src: string }) {
  return typeof mod === "string" ? mod : mod.src;
}

type Agent = (typeof MARKETING_AGENTS)[number];

function LiveStatus({ label }: { label: string }) {
  return (
    <span className="inline-flex shrink-0 items-center gap-1.5 rounded-full border border-emerald-500/20 bg-emerald-500/[0.08] px-2 py-0.5 text-[10px] font-semibold text-emerald-700 sm:text-[11px] dark:text-emerald-400">
      <span className="relative flex size-1.5" aria-hidden>
        <span className="absolute inline-flex size-full animate-ping rounded-full bg-emerald-500/50 opacity-60" />
        <span className="relative inline-flex size-1.5 rounded-full bg-emerald-500" />
      </span>
      {label}
    </span>
  );
}

function AgentCard({
  agent,
  index,
  t,
  onSelect,
}: {
  agent: Agent;
  index: number;
  t: ReturnType<typeof useTranslations<"home">>;
  onSelect: (id: HeroAgentId) => void;
}) {
  const accent = AGENT_ACCENT[agent.id];
  const agentName = t(agent.nameKey);

  const onCardActivate = () => onSelect(agent.id);

  const onCardKeyDown = (event: React.KeyboardEvent<HTMLDivElement>) => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      onCardActivate();
    }
  };

  return (
    <div
      data-dock-item
      role="button"
      tabIndex={0}
      onClick={onCardActivate}
      onKeyDown={onCardKeyDown}
      className={cn(
        "group relative flex min-w-0 cursor-pointer flex-col overflow-hidden rounded-2xl border border-border/60 bg-gradient-to-br p-4 text-left sm:p-5",
        accent.card,
        accent.ring,
        "transition-[transform,box-shadow,border-color] duration-300 ease-out",
        "hover:-translate-y-0.5 hover:border-[var(--brand-border)]",
        "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand)] focus-visible:ring-offset-2 focus-visible:ring-offset-background",
      )}
      aria-label={`${agentName} — ${t("heroAgentStatusLive")}`}
    >
      <div
        className="pointer-events-none absolute -right-6 -top-6 size-24 rounded-full bg-[var(--brand)]/[0.04] blur-2xl transition-opacity duration-300 group-hover:opacity-100 opacity-0"
        aria-hidden
      />

      <div className="relative flex items-start justify-between gap-3">
        <div
          className={cn(
            "flex size-11 shrink-0 items-center justify-center rounded-xl sm:size-12",
            agent.id === "hermes" ? "ring-0" : "ring-1",
            accent.icon,
            "motion-safe:animate-hero-agent-float",
          )}
          style={{ animationDelay: `${index * 0.12}s` }}
        >
          <img
            src={svgSrc(agent.icon)}
            alt=""
            className={cn("size-6 object-contain sm:size-7", agent.iconImageClass)}
            loading="lazy"
            decoding="async"
          />
        </div>

        <span
          className="flex size-8 shrink-0 items-center justify-center rounded-full border border-border/70 bg-background/80 text-muted-foreground opacity-0 transition-[opacity,transform,border-color,color] duration-300 group-hover:opacity-100 group-hover:border-[var(--brand-border)] group-hover:text-[var(--brand)] group-focus-visible:opacity-100"
          aria-hidden
        >
          <ArrowUpRight className="size-3.5" strokeWidth={2.25} />
        </span>
      </div>

      <div className="relative mt-4 min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1.5">
          <h3 className="text-[15px] font-semibold tracking-tight text-foreground sm:text-base">
            {agentName}
          </h3>
          <LiveStatus label={t("heroAgentStatusLive")} />
        </div>
        <p className="mt-2 text-xs leading-relaxed text-muted-foreground sm:text-[13px] sm:leading-relaxed">
          {t(agent.descKey)}
        </p>
        <a
          href={agent.mainSiteUrl}
          target="_blank"
          rel="noopener noreferrer"
          aria-label={t("heroAgentMainSiteAria", { name: agentName })}
          className="relative z-10 mt-3 inline-flex w-fit items-center gap-1 rounded-md text-xs font-medium text-[var(--brand)] underline-offset-4 transition-colors hover:text-[var(--brand)]/80 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand)] focus-visible:ring-offset-2 focus-visible:ring-offset-background"
          onClick={(event) => event.stopPropagation()}
          onKeyDown={(event) => event.stopPropagation()}
        >
          {t("heroAgentMainSite")}
          <ArrowUpRight className="size-3" strokeWidth={2.25} aria-hidden />
        </a>
      </div>
    </div>
  );
}

function CommunityPanel() {
  const tHome = useTranslations("home");
  const tNav = useTranslations("nav");

  return (
    <div
      data-dock-item
      className="relative flex h-full flex-col justify-between overflow-hidden px-5 py-6 sm:px-6 sm:py-7"
    >
      <div
        className="pointer-events-none absolute -right-10 -top-10 size-36 rounded-full bg-[var(--brand)]/25 blur-3xl"
        aria-hidden
      />
      <div
        className="pointer-events-none absolute -bottom-12 -left-8 size-32 rounded-full bg-[#4f86f7]/20 blur-3xl"
        aria-hidden
      />

      <div className="relative">
        <div className="inline-flex items-center gap-2 rounded-full border border-white/10 bg-white/[0.06] px-2.5 py-1 text-[10px] font-semibold uppercase tracking-[0.12em] text-white/70">
          <Users className="size-3" strokeWidth={2.25} aria-hidden />
          {tHome("communityCardEyebrow")}
        </div>
        <h3 className="mt-4 text-balance text-base font-semibold tracking-tight text-white sm:text-lg">
          {tHome("communityCardTitle")}
        </h3>
        <p className="mt-2 text-xs leading-relaxed text-white/60 sm:text-[13px]">{tHome("communityCardSub")}</p>
      </div>

      <div
        className="relative mt-6 flex items-stretch justify-center gap-3 sm:gap-4"
        role="group"
        aria-label={tNav("communityQrAria")}
      >
        {COMMUNITY_QR_ITEMS.map(({ src, labelKey }) => (
          <div
            key={labelKey}
            className="flex min-w-0 flex-1 flex-col items-center gap-2 rounded-xl border border-white/[0.08] bg-white/[0.04] p-2.5 backdrop-blur-sm transition-colors duration-300 hover:bg-white/[0.07]"
          >
            <div className="aspect-square w-full max-w-[5.5rem] overflow-hidden rounded-lg bg-white p-1.5 shadow-[0_8px_24px_-8px_rgba(0,0,0,0.35)] sm:max-w-[6rem]">
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src={src.src} alt={tNav(labelKey)} className="size-full object-contain" />
            </div>
            <span className="text-[11px] font-medium text-white/75">{tNav(labelKey)}</span>
          </div>
        ))}
      </div>

      <p className="relative mt-4 flex items-center justify-center gap-1.5 text-center text-[10px] text-white/45 sm:text-[11px]">
        <Check className="size-3 shrink-0 text-emerald-400/80" strokeWidth={2.5} aria-hidden />
        {tHome("communityCardScanHint")}
      </p>
    </div>
  );
}

/** Hero 底部 Dock：Agent 支持 + 社区 */
export function MarketingHeroAgentStrip() {
  const t = useTranslations("home");
  const rootRef = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    const root = rootRef.current;
    if (!root) return;

    const items = gsap.utils.toArray<HTMLElement>(root.querySelectorAll("[data-dock-item]"));
    if (!items.length) return;

    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduced) {
      gsap.set(items, { clearProps: "opacity,transform" });
      return;
    }

    gsap.set(items, { opacity: 0, y: 14 });
    const tl = gsap.timeline({ defaults: { ease: "power3.out" }, delay: 0.12 });
    tl.to(items, { opacity: 1, y: 0, duration: 0.5, stagger: 0.07 });

    return () => {
      tl.kill();
    };
  }, []);

  return (
    <section aria-label={t("heroAgentsStripAria")} className="mx-auto mt-10 w-full md:mt-12">
      <div
        ref={rootRef}
        className={cn(MARKETING_GRADIENT_CARD, "relative overflow-hidden backdrop-blur-sm")}
      >
        <div
          className="pointer-events-none absolute inset-x-0 top-0 h-px bg-gradient-to-r from-transparent via-[var(--brand)]/30 to-transparent"
          aria-hidden
        />

        <div className="grid lg:grid-cols-[minmax(0,1fr)_17.5rem] xl:grid-cols-[minmax(0,1fr)_19rem]">
          <div
            data-dock-item
            className="border-b border-[var(--brand-border)]/50 p-5 sm:p-6 lg:border-b-0 lg:border-r lg:p-7"
          >
            <div>
              <span className="inline-flex items-center gap-2 rounded-full border border-[var(--brand-border)] bg-[var(--brand-muted)] px-3 py-1 text-[11px] font-semibold text-[var(--brand)] sm:text-xs">
                <span className="size-1.5 rounded-full bg-[var(--brand)]" aria-hidden />
                {t("heroAgentsStripEyebrow")}
              </span>
              <h2 className="mt-3 text-balance text-base font-semibold tracking-tight text-foreground sm:text-lg">
                {t("heroAgentsStripHeading")}
              </h2>
            </div>

            <div className="mt-5 grid gap-3 sm:grid-cols-2 sm:gap-4">
              {MARKETING_AGENTS.map((agent, index) => (
                <AgentCard
                  key={agent.id}
                  agent={agent}
                  index={index}
                  t={t}
                  onSelect={(id) => focusCodeIntegrationFromHero(id, true)}
                />
              ))}
            </div>
          </div>

          <div
            data-dock-item
            className="relative bg-gradient-to-br from-[#1a1035] via-[#241452] to-[#1e2d6e]"
          >
            <CommunityPanel />
          </div>
        </div>
      </div>
    </section>
  );
}
