"use client";

import gsap from "gsap";
import { BarChart3, Check, MapPin } from "lucide-react";
import { useTranslations } from "next-intl";
import { useId, useLayoutEffect, useRef } from "react";

import { HootrixLogoMark } from "@/components/brand/hootrix-logo-mark";
import { cn } from "@/lib/utils";
import audienceOwl from "@/public/marketing/audience/owl-h.png";

export const AUDIENCE_HERO_ASPECT = 548 / 348;

const HERO_STATUS_TAGS = [
  { key: "audienceHeroTagTrace", icon: Check },
  { key: "audienceHeroTagToken", icon: BarChart3 },
  { key: "audienceHeroTagCost", icon: MapPin },
] as const;

export function AudienceHeroIllustration() {
  const t = useTranslations("home");
  const gradientId = useId().replace(/:/g, "");
  const linePathRef = useRef<SVGPathElement>(null);
  const lineFillRef = useRef<SVGPathElement>(null);
  const donutRef = useRef<SVGCircleElement>(null);

  useLayoutEffect(() => {
    const line = linePathRef.current;
    const fill = lineFillRef.current;
    const donut = donutRef.current;
    if (!line || !fill || !donut) return;

    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const lineLen = line.getTotalLength();

    if (reduced) {
      gsap.set(line, { strokeDasharray: lineLen, strokeDashoffset: 0, opacity: 1 });
      gsap.set(fill, { opacity: 1 });
      gsap.set(donut, { strokeDashoffset: 30 });
      return;
    }

    gsap.set(line, { strokeDasharray: lineLen, strokeDashoffset: lineLen, opacity: 1 });
    gsap.set(fill, { opacity: 0 });
    gsap.set(donut, { strokeDashoffset: 82 });

    const tl = gsap.timeline({ delay: 0.4, repeat: -1, repeatDelay: 2.8 });
    tl.to(line, { strokeDashoffset: 0, duration: 1.4, ease: "power2.out" })
      .to(fill, { opacity: 1, duration: 0.7, ease: "power1.out" }, "-=0.6")
      .to(donut, { strokeDashoffset: 30, duration: 1.1, ease: "power2.out" }, "-=0.9")
      .to({}, { duration: 0.6 });

    return () => {
      tl.kill();
    };
  }, []);

  return (
    <div
      className="relative mx-auto w-full max-w-xl lg:max-w-none"
      style={{ aspectRatio: AUDIENCE_HERO_ASPECT }}
      aria-hidden
    >
      <div className="pointer-events-none absolute inset-0 overflow-hidden rounded-[2rem]">
        <div
          className="absolute -right-6 -top-4 size-48 rounded-full opacity-80 blur-3xl md:size-56"
          style={{ background: "var(--marketing-glow-teal)" }}
        />
        <div
          className="absolute -bottom-6 left-1/4 size-36 rounded-full opacity-40 blur-3xl"
          style={{ background: "var(--marketing-glow-warm)" }}
        />
        <div className="absolute right-2 top-2 h-24 w-24 opacity-20 [background-image:radial-gradient(circle_at_center,rgba(9,9,11,0.12)_1px,transparent_1px)] [background-size:14px_14px] md:right-4 md:top-4 md:h-28 md:w-28" />
      </div>

      <div className="absolute left-[20%] top-[2%] z-[1] w-[min(66%,320px)] rounded-2xl border border-white/90 bg-white p-3 shadow-[0_16px_48px_rgba(111,76,255,0.16)] sm:p-4">
        <div className="flex items-center gap-2">
          <HootrixLogoMark className="size-5" />
          <span className="text-xs font-semibold tracking-tight text-foreground sm:text-sm">
            Hootrix
          </span>
        </div>

        <div className="mt-2.5 grid grid-cols-2 gap-2 sm:mt-3 sm:gap-2.5">
          <div className="overflow-hidden rounded-xl bg-[#f6f4ff] p-2 sm:p-2.5">
            <svg viewBox="0 0 80 36" className="h-10 w-full sm:h-12" aria-hidden>
              <defs>
                <linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor="rgba(111,76,255,0.22)" />
                  <stop offset="100%" stopColor="rgba(111,76,255,0)" />
                </linearGradient>
              </defs>
              <path
                ref={lineFillRef}
                d="M2 28 L18 22 L34 24 L50 14 L66 8 L78 6 L78 36 L2 36 Z"
                fill={`url(#${gradientId})`}
              />
              <path
                ref={linePathRef}
                d="M2 28 L18 22 L34 24 L50 14 L66 8 L78 6"
                fill="none"
                stroke="var(--brand)"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </div>

          <div className="flex items-center justify-center rounded-xl bg-[#f6f4ff] p-2 sm:p-2.5">
            <svg viewBox="0 0 40 40" className="size-10 sm:size-12" aria-hidden>
              <circle cx="20" cy="20" r="13" fill="none" stroke="#e8e4ff" strokeWidth="5" />
              <circle
                ref={donutRef}
                cx="20"
                cy="20"
                r="13"
                fill="none"
                stroke="var(--brand)"
                strokeWidth="5"
                strokeDasharray="52 82"
                strokeLinecap="round"
                transform="rotate(-90 20 20)"
              />
            </svg>
          </div>
        </div>

        <div className="mt-2 space-y-2 rounded-xl bg-[#f6f4ff] p-2 sm:mt-2.5 sm:space-y-2.5 sm:p-2.5">
          {[
            "from-[#c4b5fd] to-[#8b6fff]",
            "from-[#a5b4fc] to-[#6366f1]",
          ].map((gradient) => (
            <div key={gradient} className="flex items-center gap-2.5">
              <div
                className={cn("size-5 shrink-0 rounded-full bg-gradient-to-br sm:size-6", gradient)}
              />
              <div className="min-w-0 flex-1 space-y-1.5">
                <div className="h-1.5 w-full rounded-full bg-[#ddd6fe]/80" />
                <div className="h-1.5 w-2/3 rounded-full bg-[#ede9fe]" />
              </div>
            </div>
          ))}
        </div>
      </div>

      <div className="absolute right-0 top-[10%] z-[3] flex flex-col items-end gap-1.5 sm:gap-2">
        {HERO_STATUS_TAGS.map(({ key, icon: Icon }, index) => (
          <div
            key={key}
            className={cn(
              "flex items-center gap-1.5 rounded-full bg-gradient-to-r from-[#7c5cff] to-[#6f4cff] py-1 pl-2.5 pr-1 text-[10px] font-medium text-white shadow-[0_6px_20px_rgba(111,76,255,0.28)] sm:gap-2 sm:py-1.5 sm:pl-3 sm:text-[11px]",
              index === 1 && "translate-x-1 sm:translate-x-2",
              index === 2 && "translate-x-0.5 sm:translate-x-1",
            )}
          >
            <span className="whitespace-nowrap">{t(key)}</span>
            <span className="flex size-4 shrink-0 items-center justify-center rounded-full bg-white/20 sm:size-5">
              <Icon className="size-2.5 sm:size-3" strokeWidth={2.5} aria-hidden />
            </span>
          </div>
        ))}
      </div>

      {/* eslint-disable-next-line @next/next/no-img-element -- PNG 在 src/public，须走 bundler 而非 /public URL */}
      <img
        src={audienceOwl.src}
        alt=""
        width={audienceOwl.width}
        height={audienceOwl.height}
        className="absolute bottom-0 left-0 z-[2] w-[min(30%,140px)] object-contain drop-shadow-[0_16px_32px_rgba(111,76,255,0.18)] sm:w-[min(28%,150px)]"
        loading="eager"
        decoding="async"
      />
    </div>
  );
}
