"use client";

import gsap from "gsap";
import { useTranslations } from "next-intl";
import { useId, useLayoutEffect, useRef } from "react";

import heroOwl from "@/public/marketing/onboarding/onboarding-hero-owl.png";

export const ONBOARDING_HERO_ASPECT = 548 / 348;

const DONUT_SEGMENTS = [
  { color: "#7a5af8", label: "40%" },
  { color: "#f670c7", label: "35%" },
  { color: "#fdb022", label: "25%" },
] as const;

export function OnboardingHeroIllustration() {
  const t = useTranslations("home");
  const gradientId = useId().replace(/:/g, "");
  const linePathRef = useRef<SVGPathElement>(null);
  const lineFillRef = useRef<SVGPathElement>(null);

  useLayoutEffect(() => {
    const line = linePathRef.current;
    const fill = lineFillRef.current;
    if (!line || !fill) return;

    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const lineLen = line.getTotalLength();

    if (reduced) {
      gsap.set(line, { strokeDasharray: lineLen, strokeDashoffset: 0, opacity: 1 });
      gsap.set(fill, { opacity: 1 });
      return;
    }

    gsap.set(line, { strokeDasharray: lineLen, strokeDashoffset: lineLen, opacity: 1 });
    gsap.set(fill, { opacity: 0 });

    const tl = gsap.timeline({ delay: 0.5, repeat: -1, repeatDelay: 2.8 });
    tl.to(line, { strokeDashoffset: 0, duration: 1.4, ease: "power2.out" })
      .to(fill, { opacity: 1, duration: 0.7, ease: "power1.out" }, "-=0.6")
      .to({}, { duration: 0.6 });

    return () => {
      tl.kill();
    };
  }, []);

  return (
    <div
      className="relative mx-auto w-full max-w-xl lg:max-w-none"
      style={{ aspectRatio: ONBOARDING_HERO_ASPECT }}
      aria-hidden
    >
      <div className="pointer-events-none absolute inset-0 overflow-hidden">
        <div className="absolute -right-4 top-6 size-28 rounded-full bg-[#7a5af8]/20 blur-2xl md:size-36" />
        <div className="absolute bottom-8 left-6 size-24 rounded-full bg-[#4f86f7]/15 blur-2xl md:size-32" />
        <div className="absolute right-6 top-2 h-20 w-20 opacity-25 [background-image:radial-gradient(circle_at_center,rgba(111,76,255,0.18)_1px,transparent_1px)] [background-size:12px_12px] md:h-24 md:w-24" />
        <div className="absolute bottom-16 left-[18%] size-3 rounded-full bg-[#c4b5fd]/70 blur-[1px]" />
        <div className="absolute right-[28%] top-[18%] size-2 rounded-full bg-[#93c5fd]/80" />
      </div>

      <div className="absolute left-[0%] top-[4%] z-[1] w-[min(46%,210px)] overflow-hidden rounded-xl border border-white/10 bg-[#151b28] p-2.5 shadow-[0_18px_40px_rgba(15,23,42,0.28)] sm:w-[min(44%,220px)] sm:p-3">
        <div className="flex items-center gap-1.5">
          <span className="size-2 rounded-full bg-[#ff5f57]" />
          <span className="size-2 rounded-full bg-[#febc2e]" />
          <span className="size-2 rounded-full bg-[#28c840]" />
        </div>
        <div className="mt-2.5 space-y-1.5 font-mono text-[9px] leading-relaxed sm:text-[10px]">
          <p>
            <span className="text-[#c792ea]">import</span>{" "}
            <span className="text-[#82aaff]">trace</span>{" "}
            <span className="text-[#c792ea]">from</span>{" "}
            <span className="text-[#c3e88d]">&apos;@hootrix/trace&apos;</span>
          </p>
          <p>
            <span className="text-[#c792ea]">await</span>{" "}
            <span className="text-[#82aaff]">trace</span>
            <span className="text-[#e2e8f0]">.</span>
            <span className="text-[#82aaff]">init</span>
            <span className="text-[#e2e8f0]">({"{"}</span>
          </p>
          <p className="pl-2 text-[#e2e8f0]">
            key: <span className="text-[#c3e88d]">&apos;obs_···&apos;</span>,
          </p>
          <p className="text-[#e2e8f0]">{"})"}</p>
        </div>
        <div className="mt-2.5 flex justify-end">
          <span className="rounded-md bg-[#12b76a]/20 px-2 py-0.5 text-[9px] font-semibold text-[#6ce9a6] sm:text-[10px]">
            {t("devHeroTraceBtn")}
          </span>
        </div>
      </div>

      <div className="absolute left-[-2%] top-[36%] z-[2] w-[min(38%,170px)] rounded-2xl border border-white/80 bg-white/95 p-2.5 shadow-[0_12px_32px_rgba(111,76,255,0.14)] backdrop-blur-sm sm:p-3">
        <p className="text-[10px] font-semibold text-foreground sm:text-[11px]">
          {t("devHeroErrorDistribution")}
        </p>
        <div className="mt-2 flex items-center gap-2.5">
          <svg viewBox="0 0 40 40" className="size-10 shrink-0 sm:size-11" aria-hidden>
            <circle cx="20" cy="20" r="13" fill="none" stroke="#ede9fe" strokeWidth="6" />
            <circle
              cx="20"
              cy="20"
              r="13"
              fill="none"
              stroke={DONUT_SEGMENTS[0].color}
              strokeWidth="6"
              strokeDasharray="33 82"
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
              strokeDasharray="29 82"
              strokeDashoffset="-33"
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
              strokeDasharray="20 82"
              strokeDashoffset="-62"
              strokeLinecap="round"
              transform="rotate(-90 20 20)"
            />
          </svg>
          <div className="min-w-0 space-y-1.5">
            {DONUT_SEGMENTS.map(({ color, label }) => (
              <div key={color} className="flex items-center gap-1.5">
                <span className="size-2 shrink-0 rounded-full" style={{ backgroundColor: color }} />
                <span className="text-[9px] text-muted-foreground sm:text-[10px]">{label}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      <div className="absolute right-[-1%] top-[18%] z-[3] w-[min(42%,188px)] rounded-2xl border border-white/90 bg-white p-2.5 shadow-[0_14px_36px_rgba(15,23,42,0.12)] sm:p-3">
        <svg viewBox="0 0 120 48" className="h-12 w-full sm:h-14" aria-hidden>
          <defs>
            <linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="rgba(18,183,106,0.24)" />
              <stop offset="100%" stopColor="rgba(18,183,106,0)" />
            </linearGradient>
          </defs>
          <path
            ref={lineFillRef}
            d="M4 38 L24 32 L44 34 L64 22 L84 16 L104 10 L116 8 L116 48 L4 48 Z"
            fill={`url(#${gradientId})`}
          />
          <path
            ref={linePathRef}
            d="M4 38 L24 32 L44 34 L64 22 L84 16 L104 10 L116 8"
            fill="none"
            stroke="#12b76a"
            strokeWidth="2.5"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
        <p className="mt-1 text-[10px] font-semibold text-[#027a48] sm:text-[11px]">
          {t("devHeroSuccessRate")}
        </p>
      </div>

      {/* eslint-disable-next-line @next/next/no-img-element -- PNG 在 src/public，须走 bundler */}
      <img
        src={heroOwl.src}
        alt=""
        width={heroOwl.width}
        height={heroOwl.height}
        className="absolute bottom-[-28%] left-1/2 z-[4] w-[min(82%,340px)] max-w-none -translate-x-1/2 object-contain drop-shadow-[0_16px_32px_rgba(111,76,255,0.18)] sm:bottom-[-30%] sm:w-[min(78%,380px)] lg:bottom-[-32%] lg:w-[min(76%,420px)]"
        loading="eager"
        decoding="async"
      />
    </div>
  );
}
