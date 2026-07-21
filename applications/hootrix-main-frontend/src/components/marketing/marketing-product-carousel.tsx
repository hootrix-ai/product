"use client";

import gsap from "gsap";
import { ChevronLeft, ChevronRight } from "lucide-react";
import type { StaticImageData } from "next/image";
import { useTranslations } from "next-intl";
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";

import productAlert from "@/public/product/alter.png";
import productMessage from "@/public/product/message.png";
import productOverview from "@/public/product/overview.png";
import productSage from "@/public/product/sage.png";
import productSecurity from "@/public/product/security.png";
import { cn } from "@/lib/utils";

const AUTOPLAY_MS = 5500;
const SLIDE_MS = 0.52;

const SLIDES = [
  { id: "overview", src: productOverview },
  { id: "trace", src: productMessage },
  { id: "sage", src: productSage },
  { id: "alert", src: productAlert },
  { id: "security", src: productSecurity },
] as const satisfies { id: string; src: StaticImageData }[];

/** 取最「高」的一张比例，固定视口高度，切换时不再随图片抖动 */
const CAROUSEL_ASPECT_RATIO = Math.min(
  ...SLIDES.map((slide) => slide.src.width / slide.src.height),
);

type SlideId = (typeof SLIDES)[number]["id"];

function slideTitleKey(id: SlideId) {
  return `productCarousel${id.charAt(0).toUpperCase()}${id.slice(1)}Title` as
    | "productCarouselOverviewTitle"
    | "productCarouselTraceTitle"
    | "productCarouselSageTitle"
    | "productCarouselAlertTitle"
    | "productCarouselSecurityTitle";
}

function slideDescKey(id: SlideId) {
  return `productCarousel${id.charAt(0).toUpperCase()}${id.slice(1)}Desc` as
    | "productCarouselOverviewDesc"
    | "productCarouselTraceDesc"
    | "productCarouselSageDesc"
    | "productCarouselAlertDesc"
    | "productCarouselSecurityDesc";
}

function slideDirection(from: number, to: number): 1 | -1 {
  if (from === to) return 1;
  const forward = (to - from + SLIDES.length) % SLIDES.length;
  const backward = (from - to + SLIDES.length) % SLIDES.length;
  return forward <= backward ? 1 : -1;
}

const NAV_BTN =
  "flex shrink-0 items-center justify-center rounded-full border border-border bg-background p-2 text-foreground shadow-sm transition-[background-color,box-shadow] duration-200 hover:bg-muted hover:shadow-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent focus-visible:ring-offset-2 focus-visible:ring-offset-background md:p-2.5";

export function MarketingProductCarousel() {
  const t = useTranslations("home");
  const [active, setActive] = useState(0);
  const [paused, setPaused] = useState(false);

  const viewportRef = useRef<HTMLDivElement>(null);
  const captionRef = useRef<HTMLDivElement>(null);
  const slideRefs = useRef<(HTMLDivElement | null)[]>([]);
  const prevActiveRef = useRef(0);
  const directionRef = useRef<1 | -1>(1);
  const tweenRef = useRef<gsap.core.Timeline | null>(null);
  const mountedRef = useRef(false);

  const goTo = useCallback((index: number) => {
    setActive((current) => {
      const next = (index + SLIDES.length) % SLIDES.length;
      if (next === current) return current;
      directionRef.current = slideDirection(current, next);
      prevActiveRef.current = current;
      return next;
    });
  }, []);

  const goPrev = useCallback(() => goTo(active - 1), [active, goTo]);
  const goNext = useCallback(() => goTo(active + 1), [active, goTo]);

  useLayoutEffect(() => {
    const viewport = viewportRef.current;
    const incoming = slideRefs.current[active];
    if (!viewport || !incoming) return;

    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const from = prevActiveRef.current;
    const direction = directionRef.current;
    const outgoing = slideRefs.current[from];

    tweenRef.current?.kill();

    slideRefs.current.forEach((el, index) => {
      if (!el) return;
      if (index !== active && index !== from) {
        gsap.set(el, { x: 0, opacity: 0, zIndex: 0, pointerEvents: "none" });
      }
    });

    if (!mountedRef.current || reduced || from === active) {
      slideRefs.current.forEach((el, index) => {
        if (!el) return;
        gsap.set(el, {
          x: 0,
          opacity: index === active ? 1 : 0,
          zIndex: index === active ? 2 : 0,
          pointerEvents: index === active ? "auto" : "none",
        });
      });
      mountedRef.current = true;
      return;
    }

    gsap.set(incoming, {
      x: `${direction * 100}%`,
      opacity: 1,
      zIndex: 2,
      pointerEvents: "auto",
    });

    const tl = gsap.timeline({
      defaults: { ease: "power2.inOut", duration: SLIDE_MS },
      onComplete: () => {
        slideRefs.current.forEach((el, index) => {
          if (!el) return;
          gsap.set(el, {
            x: 0,
            opacity: index === active ? 1 : 0,
            zIndex: index === active ? 2 : 0,
            pointerEvents: index === active ? "auto" : "none",
          });
        });
      },
    });

    if (outgoing && outgoing !== incoming) {
      gsap.set(outgoing, { x: 0, opacity: 1, zIndex: 1, pointerEvents: "none" });
      tl.to(outgoing, { x: `${-direction * 100}%`, opacity: 0.6 }, 0);
    }

    tl.to(incoming, { x: 0 }, 0);
    tweenRef.current = tl;

    return () => {
      tl.kill();
    };
  }, [active]);

  useLayoutEffect(() => {
    const caption = captionRef.current;
    if (!caption || !mountedRef.current) return;

    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduced) return;

    gsap.fromTo(
      caption,
      { opacity: 0, y: 10 },
      { opacity: 1, y: 0, duration: 0.38, ease: "power2.out", delay: 0.06 },
    );
  }, [active]);

  useEffect(() => {
    if (paused) return;
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const timer = window.setInterval(() => {
      setActive((current) => {
        const next = (current + 1) % SLIDES.length;
        directionRef.current = slideDirection(current, next);
        prevActiveRef.current = current;
        return next;
      });
    }, AUTOPLAY_MS);
    return () => window.clearInterval(timer);
  }, [paused, active]);

  const onKeyDown = useCallback(
    (e: React.KeyboardEvent) => {
      if (e.key === "ArrowLeft") {
        e.preventDefault();
        goPrev();
      } else if (e.key === "ArrowRight") {
        e.preventDefault();
        goNext();
      }
    },
    [goPrev, goNext],
  );

  const slide = SLIDES[active]!;

  return (
    <div
      className="overflow-visible outline-none"
      aria-roledescription="carousel"
      aria-label={t("productCarouselAria")}
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocusCapture={() => setPaused(true)}
      onBlurCapture={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget)) setPaused(false);
      }}
    >
      <div
        className="relative w-full outline-none"
        tabIndex={0}
        onKeyDown={onKeyDown}
      >
        <div className="w-full rounded-2xl border border-border bg-card shadow-[0_1px_3px_rgba(0,0,0,0.04),0_20px_56px_-24px_rgba(0,0,0,0.12)]">
          <div className="relative bg-muted/20 p-1 sm:p-1.5">
            <div
              ref={viewportRef}
              className="relative w-full overflow-hidden rounded-xl motion-reduce:transition-none"
              style={{ aspectRatio: CAROUSEL_ASPECT_RATIO }}
            >
              {SLIDES.map((item, index) => (
                <div
                  key={item.id}
                  ref={(el) => {
                    slideRefs.current[index] = el;
                  }}
                  aria-hidden={index !== active}
                  className="absolute inset-0 flex items-center justify-center will-change-transform"
                >
                  {/* eslint-disable-next-line @next/next/no-img-element -- PNG 在 src/public，须走 bundler 而非 /public URL */}
                  <img
                    src={item.src.src}
                    alt={t(slideTitleKey(item.id))}
                    width={item.src.width}
                    height={item.src.height}
                    className="block h-full w-full rounded-xl object-contain"
                    loading={index === 0 ? "eager" : "lazy"}
                    decoding="async"
                  />
                </div>
              ))}
            </div>

            <button
              type="button"
              onClick={goPrev}
              aria-label={t("productCarouselPrev")}
              className={cn(
                NAV_BTN,
                "absolute left-0 top-1/2 z-10 hidden -translate-x-[calc(100%+0.625rem)] -translate-y-1/2 lg:flex",
              )}
            >
              <ChevronLeft className="size-5" aria-hidden />
            </button>

            <button
              type="button"
              onClick={goNext}
              aria-label={t("productCarouselNext")}
              className={cn(
                NAV_BTN,
                "absolute right-0 top-1/2 z-10 hidden translate-x-[calc(100%+0.625rem)] -translate-y-1/2 lg:flex",
              )}
            >
              <ChevronRight className="size-5" aria-hidden />
            </button>
          </div>

          <div
            ref={captionRef}
            className="border-t border-border px-5 py-4 md:px-6 md:py-5"
          >
            <p className="text-sm font-semibold text-foreground md:text-base">
              {t(slideTitleKey(slide.id))}
            </p>
            <p className="mt-1 text-sm leading-relaxed text-muted-foreground">
              {t(slideDescKey(slide.id))}
            </p>
          </div>
        </div>

        <div className="mt-5 flex items-center justify-center gap-3 md:gap-4">
          <button
            type="button"
            onClick={goPrev}
            aria-label={t("productCarouselPrev")}
            className={cn(NAV_BTN, "lg:hidden")}
          >
            <ChevronLeft className="size-5" aria-hidden />
          </button>

          <div
            className="flex items-center justify-center gap-2"
            role="tablist"
            aria-label={t("productCarouselDotsAria")}
          >
            {SLIDES.map((item, index) => {
              const selected = index === active;
              return (
                <button
                  key={item.id}
                  type="button"
                  role="tab"
                  aria-selected={selected}
                  aria-label={t("productCarouselGoTo", { n: index + 1 })}
                  onClick={() => goTo(index)}
                  className={cn(
                    "h-2 rounded-full transition-[width,background-color] duration-300 motion-reduce:transition-none",
                    selected
                      ? "w-6 bg-accent"
                      : "w-2 bg-border hover:bg-muted-foreground/40",
                  )}
                />
              );
            })}
          </div>

          <button
            type="button"
            onClick={goNext}
            aria-label={t("productCarouselNext")}
            className={cn(NAV_BTN, "lg:hidden")}
          >
            <ChevronRight className="size-5" aria-hidden />
          </button>
        </div>
      </div>
    </div>
  );
}
