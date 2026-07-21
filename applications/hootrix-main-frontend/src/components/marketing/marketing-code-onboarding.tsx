"use client";

import { Check, Copy, Zap } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useCallback, useEffect, useRef, useState } from "react";

import type { AppLocale } from "@/i18n/routing";
import {
  CODE_ONBOARDING_SECTION_ID,
  DEFAULT_SUPPORTED_AGENT_ID,
  isSupportedAgentId,
  MARKETING_AGENTS,
  type HeroAgentId,
} from "@/lib/marketing-agents";
import { INTEGRATION_FOCUS_EVENT, isIntegrationFocusEvent } from "@/lib/marketing-integration-focus";
import {
  getAgentIntegrationMethods,
  getDefaultIntegrationMethod,
  getMarketingIntegrationCode,
  type IntegrationMethodId,
} from "@/lib/marketing-integration-snippets";
import { MARKETING_GRADIENT_CARD } from "@/components/marketing/marketing-section-eyebrow";
import { AudienceHeroIllustration } from "@/components/marketing/audience-hero-illustration";
import { MarketingShellHighlight } from "@/components/marketing/marketing-shell-highlight";
import { cn } from "@/lib/utils";

const DEV_QUICK_SETUP_ID = "dev-quick-setup";

const DEV_STEPS = [
  { num: 1, titleKey: "devStep1Title", linkKey: "devStep1Link" },
  { num: 2, titleKey: "devStep2Title", linkKey: "devStep2Link" },
  { num: 3, titleKey: "devStep3Title", linkKey: "devStep3Link" },
] as const;

function svgSrc(mod: string | { src: string }) {
  return typeof mod === "string" ? mod : mod.src;
}

export function MarketingCodeOnboarding() {
  const t = useTranslations("home");
  const locale = useLocale() as AppLocale;

  const [active, setActive] = useState<HeroAgentId>(DEFAULT_SUPPORTED_AGENT_ID);
  const [activeMethod, setActiveMethod] = useState<IntegrationMethodId>(() =>
    getDefaultIntegrationMethod(DEFAULT_SUPPORTED_AGENT_ID),
  );
  const [copied, setCopied] = useState(false);
  const codeRef = useRef<HTMLPreElement>(null);
  const copyResetRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const integrationMethods = getAgentIntegrationMethods(active);
  const code = getMarketingIntegrationCode(active, locale, activeMethod);

  useEffect(() => {
    setActiveMethod(getDefaultIntegrationMethod(active));
  }, [active]);

  useEffect(() => {
    setCopied(false);
  }, [active, activeMethod]);

  const switchAgent = useCallback((id: HeroAgentId) => {
    if (!isSupportedAgentId(id)) return;
    setActive(id);
  }, []);

  const copyCode = useCallback(async () => {
    const text = codeRef.current?.textContent?.trim() ?? code;
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
      if (copyResetRef.current) clearTimeout(copyResetRef.current);
      copyResetRef.current = setTimeout(() => setCopied(false), 2000);
    } catch {
      /* clipboard unavailable */
    }
  }, [code]);

  useEffect(() => {
    return () => {
      if (copyResetRef.current) clearTimeout(copyResetRef.current);
    };
  }, []);

  useEffect(() => {
    const onFocusIntegration = (event: Event) => {
      if (!isIntegrationFocusEvent(event)) return;
      const { id } = event.detail;
      if (!isSupportedAgentId(id)) return;
      setActive(id);
      requestAnimationFrame(() => document.getElementById(`dev-tab-${id}`)?.focus());
    };

    window.addEventListener(INTEGRATION_FOCUS_EVENT, onFocusIntegration);
    return () => window.removeEventListener(INTEGRATION_FOCUS_EVENT, onFocusIntegration);
  }, []);

  const focusableTabIndices = MARKETING_AGENTS.map((agent, index) =>
    agent.supported ? index : -1,
  ).filter((index) => index >= 0);

  const onTabKeyDown = useCallback(
    (e: React.KeyboardEvent<HTMLButtonElement>, index: number) => {
      const pos = focusableTabIndices.indexOf(index);
      if (pos < 0) return;

      let nextPos = pos;
      if (e.key === "ArrowRight") {
        nextPos = (pos + 1) % focusableTabIndices.length;
      } else if (e.key === "ArrowLeft") {
        nextPos = (pos - 1 + focusableTabIndices.length) % focusableTabIndices.length;
      } else if (e.key === "Home") {
        nextPos = 0;
      } else if (e.key === "End") {
        nextPos = focusableTabIndices.length - 1;
      } else {
        return;
      }

      e.preventDefault();
      const nextIndex = focusableTabIndices[nextPos]!;
      const id = MARKETING_AGENTS[nextIndex]!.id;
      setActive(id);
      document.getElementById(`dev-tab-${id}`)?.focus();
    },
    [focusableTabIndices],
  );

  const onMethodKeyDown = useCallback(
    (e: React.KeyboardEvent<HTMLButtonElement>, index: number) => {
      if (!integrationMethods.length) return;

      let nextIndex = index;
      if (e.key === "ArrowRight") {
        nextIndex = (index + 1) % integrationMethods.length;
      } else if (e.key === "ArrowLeft") {
        nextIndex = (index - 1 + integrationMethods.length) % integrationMethods.length;
      } else if (e.key === "Home") {
        nextIndex = 0;
      } else if (e.key === "End") {
        nextIndex = integrationMethods.length - 1;
      } else {
        return;
      }

      e.preventDefault();
      const method = integrationMethods[nextIndex]!;
      setActiveMethod(method.id);
      document.getElementById(`dev-method-${method.id}`)?.focus();
    },
    [integrationMethods],
  );

  return (
    <section
      id={CODE_ONBOARDING_SECTION_ID}
      className="scroll-mt-24 border-b border-border md:scroll-mt-28"
    >
      <div className="mx-auto w-full max-w-6xl px-4 py-16 md:py-24">
      <div className={cn("relative overflow-hidden px-5 py-10 sm:px-8 sm:py-12 md:px-10 md:py-14", MARKETING_GRADIENT_CARD)}>
        <div
          aria-hidden
          className="pointer-events-none absolute -right-16 top-0 size-64 rounded-full bg-[#7a5af8]/10 blur-3xl"
        />
        <div
          aria-hidden
          className="pointer-events-none absolute -left-10 bottom-0 size-48 rounded-full bg-[#4f86f7]/10 blur-3xl"
        />

        <div className="relative grid items-center gap-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.05fr)] lg:gap-10">
          <div className="max-w-xl">
            <span className="inline-flex items-center gap-1.5 rounded-full border border-[var(--brand-border)] bg-background/85 px-3.5 py-1 text-sm font-medium text-[var(--brand)] shadow-sm backdrop-blur-sm">
              <Zap className="size-3.5 shrink-0" strokeWidth={2.25} aria-hidden />
              {t("devEyebrow")}
            </span>

            <h2 className="mt-5 text-balance text-[1.75rem] font-semibold leading-snug tracking-tight text-foreground md:text-4xl lg:text-[2.625rem] lg:leading-[1.2]">
              {t.rich("devHeadline", {
                highlight: (chunks) => (
                  <span className="text-[var(--brand)]">{chunks}</span>
                ),
              })}
            </h2>

            <p className="mt-3 text-pretty text-sm leading-relaxed text-muted-foreground md:mt-4 md:text-base">
              {t("devHeadlineSub")}
            </p>

            <div className="mt-6 grid gap-3 sm:grid-cols-3 md:mt-7">
              {DEV_STEPS.map(({ num, titleKey, linkKey }) => (
                <div
                  key={num}
                  className="flex items-center gap-3 rounded-xl border border-border/80 bg-white px-3.5 py-3 shadow-sm sm:px-4 sm:py-3.5"
                >
                  <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-[var(--brand)] text-sm font-semibold text-white">
                    {num}
                  </span>
                  <div className="min-w-0 text-left">
                    <p className="text-sm font-semibold text-foreground">{t(titleKey)}</p>
                    <p className="text-xs text-muted-foreground">{t(linkKey)}</p>
                  </div>
                </div>
              ))}
            </div>
          </div>

          <div className="flex items-center justify-center lg:justify-end">
            <AudienceHeroIllustration />
          </div>
        </div>

        <div id={DEV_QUICK_SETUP_ID} className="relative mt-8 scroll-mt-28 md:mt-10 md:scroll-mt-32">
          <div
            className="mb-4 overflow-x-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
            role="tablist"
            aria-label={t("devTabsAria")}
          >
            <div className="inline-flex w-max min-w-full gap-2 rounded-xl bg-white/80 p-1 shadow-sm backdrop-blur-sm">
              {MARKETING_AGENTS.map((agent, index) => {
                const selected = active === agent.id;
                const tabClassName = cn(
                  "flex shrink-0 items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium transition-all duration-200",
                  agent.supported
                    ? cn(
                        "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand)]/40 focus-visible:ring-offset-2 focus-visible:ring-offset-background",
                        selected
                          ? "bg-[#0c1017] text-zinc-100 shadow-md"
                          : "text-muted-foreground hover:bg-white hover:text-foreground",
                      )
                    : "cursor-not-allowed text-muted-foreground/50 opacity-50",
                );

                const tabInner = (
                  <>
                    <span
                      className={cn(
                        "flex size-7 shrink-0 items-center justify-center rounded-md",
                        agent.iconContainerClass ?? "bg-zinc-100",
                        selected && "ring-1 ring-white/10",
                      )}
                    >
                      <img
                        src={svgSrc(agent.icon)}
                        alt=""
                        className={cn("size-4 object-contain", agent.iconImageClass)}
                      />
                    </span>
                    <span className="whitespace-nowrap">{t(agent.nameKey)}</span>
                    {agent.supported ? (
                      <span
                        className={cn(
                          "rounded-md px-1.5 py-0.5 text-[10px] font-medium",
                          selected
                            ? "bg-emerald-500/15 text-emerald-400"
                            : "bg-emerald-500/10 text-emerald-700",
                        )}
                      >
                        {t("heroAgentStatusLive")}
                      </span>
                    ) : (
                      <span className="rounded-md bg-zinc-100 px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground">
                        {t("heroAgentStatusSoon")}
                      </span>
                    )}
                  </>
                );

                if (!agent.supported) {
                  return (
                    <span
                      key={agent.id}
                      id={`dev-tab-${agent.id}`}
                      role="tab"
                      aria-selected={false}
                      aria-disabled
                      className={tabClassName}
                    >
                      {tabInner}
                    </span>
                  );
                }

                return (
                  <button
                    key={agent.id}
                    id={`dev-tab-${agent.id}`}
                    type="button"
                    role="tab"
                    aria-selected={selected}
                    aria-controls="dev-code-panel"
                    tabIndex={selected ? 0 : -1}
                    onClick={() => switchAgent(agent.id)}
                    onKeyDown={(e) => onTabKeyDown(e, index)}
                    className={tabClassName}
                  >
                    {tabInner}
                  </button>
                );
              })}
            </div>
          </div>

          <div className="w-full">
            <div className="group/code overflow-hidden rounded-2xl border border-white/[0.08] bg-[#0c1017] shadow-[0_16px_48px_-16px_rgba(0,0,0,0.45),0_0_0_1px_rgba(255,255,255,0.04)_inset] transition-[box-shadow,border-color] duration-300 hover:border-white/[0.12] hover:shadow-[0_20px_56px_-16px_rgba(0,0,0,0.5),0_0_0_1px_rgba(255,255,255,0.06)_inset]">
            <div
              className="flex items-center gap-3 border-b border-white/[0.06] bg-white/[0.02] px-4 py-2.5"
              aria-hidden
            >
              <div className="flex items-center gap-1.5">
                <span className="size-2.5 rounded-full bg-[#ff5f57]/90" />
                <span className="size-2.5 rounded-full bg-[#febc2e]/90" />
                <span className="size-2.5 rounded-full bg-[#28c840]/90" />
              </div>
              <span className="text-[11px] font-medium tracking-wide text-zinc-500">{t("devQuickSetup")}</span>
            </div>

            {integrationMethods.length > 0 ? (
              <div
                className="overflow-x-auto border-b border-white/[0.06] px-3 py-2 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
                role="tablist"
                aria-label={t("devMethodTabsAria")}
              >
                <div className="flex w-max min-w-full gap-1 rounded-lg bg-white/[0.03] p-1">
                  {integrationMethods.map((method, index) => {
                    const selected = activeMethod === method.id;
                    return (
                      <button
                        key={method.id}
                        id={`dev-method-${method.id}`}
                        type="button"
                        role="tab"
                        aria-selected={selected}
                        aria-controls="dev-code-panel"
                        tabIndex={selected ? 0 : -1}
                        onClick={() => setActiveMethod(method.id)}
                        onKeyDown={(e) => onMethodKeyDown(e, index)}
                        className={cn(
                          "shrink-0 rounded-md px-3 py-1.5 text-xs font-medium transition-[background-color,color,transform,box-shadow] duration-200",
                          "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-500/50 focus-visible:ring-offset-2 focus-visible:ring-offset-[#0c1017]",
                          selected
                            ? "bg-emerald-500/20 text-emerald-300 shadow-[0_0_0_1px_rgba(16,185,129,0.15)]"
                            : "text-zinc-400 hover:bg-white/[0.05] hover:text-zinc-200 active:scale-[0.97]",
                        )}
                      >
                        {t(method.labelKey)}
                      </button>
                    );
                  })}
                </div>
              </div>
            ) : null}

            <div
              id="dev-code-panel"
              role="tabpanel"
              aria-labelledby={`dev-tab-${active}${integrationMethods.length > 0 ? ` dev-method-${activeMethod}` : ""}`}
              className="relative bg-gradient-to-b from-white/[0.02] to-transparent px-4 pb-5 pt-12 text-left sm:px-5 sm:py-6"
            >
              <button
                type="button"
                onClick={() => void copyCode()}
                className={cn(
                  "absolute right-3 top-3 z-10 inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-xs font-medium transition-[background-color,border-color,color,transform] duration-200 sm:right-4 sm:top-4",
                  copied
                    ? "border-emerald-500/30 bg-emerald-500/15 text-emerald-300"
                    : "border-white/[0.08] bg-white/[0.04] text-zinc-400 hover:border-white/[0.12] hover:bg-white/[0.08] hover:text-zinc-100 active:scale-[0.97]",
                  "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-500/50",
                )}
                aria-label={copied ? t("devCopyCodeSuccess") : t("devCopyCode")}
              >
                {copied ? (
                  <Check className="size-3.5 shrink-0 text-emerald-400" aria-hidden />
                ) : (
                  <Copy className="size-3.5 shrink-0" aria-hidden />
                )}
                <span className="hidden sm:inline">{copied ? t("devCopyCodeSuccess") : t("devCopyCode")}</span>
              </button>

              <pre
                ref={codeRef}
                className="overflow-x-auto pr-2 font-mono text-[12.5px] leading-[1.75] text-zinc-100 sm:pr-28 sm:text-[13px]"
              >
                <MarketingShellHighlight
                  key={`${active}-${activeMethod}`}
                  code={code}
                  className="block motion-safe:animate-code-content-in"
                />
              </pre>
            </div>
          </div>
          </div>
        </div>
      </div>
      </div>
    </section>
  );
}
