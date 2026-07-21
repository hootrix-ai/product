"use client";

import gsap from "gsap";
import { useLayoutEffect, useRef } from "react";

/** Hero 背景：保持白底，局部光晕 + 可感知的漂移/扫光动画 */
export function MarketingHeroAmbient() {
  const tealRef = useRef<HTMLDivElement>(null);
  const warmRef = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const teal = tealRef.current;
    const warm = warmRef.current;
    if (reduced || !teal || !warm) return;

    const tl = gsap.timeline({ repeat: -1, defaults: { ease: "sine.inOut" } });

    tl.to(teal, { x: 40, y: -32, opacity: 1, scale: 1.08, duration: 4.2 }, 0).to(
      teal,
      { x: 0, y: 0, opacity: 0.55, scale: 1, duration: 4.2 },
      4.2,
    );

    tl.to(warm, { x: -36, y: 28, opacity: 1, scale: 1.06, duration: 4.8 }, 0).to(
      warm,
      { x: 0, y: 0, opacity: 0.5, scale: 1, duration: 4.8 },
      4.8,
    );

    return () => {
      tl.kill();
    };
  }, []);

  return (
    <div
      className="pointer-events-none absolute inset-0 overflow-hidden"
      aria-hidden
    >
      <div
        className="absolute inset-0 opacity-[0.14] [background-image:radial-gradient(circle_at_center,rgba(9,9,11,0.07)_1px,transparent_1px)] [background-size:28px_28px] [mask-image:radial-gradient(ellipse_70%_55%_at_50%_30%,black,transparent_78%)]"
      />

      <div className="absolute left-1/2 top-[48px] -translate-x-1/2">
        <div
          className="size-[min(380px,68vw)] rounded-full opacity-70 blur-2xl motion-safe:animate-hero-aurora-orbit"
          style={{
            background:
              "conic-gradient(from 0deg, transparent 0deg, var(--marketing-arc-teal) 48deg, transparent 96deg, var(--marketing-arc-emerald) 148deg, transparent 200deg, var(--marketing-arc-warm) 252deg, transparent 300deg)",
          }}
        />
      </div>

      <div className="absolute inset-0 [mask-image:radial-gradient(ellipse_75%_50%_at_50%_11rem,black,transparent_70%)]">
        <div className="absolute top-[7.75rem] h-[100px] w-[36%] -skew-x-12 bg-gradient-to-r from-transparent via-[var(--marketing-sheen)] to-transparent motion-safe:animate-hero-aurora-sheen" />
      </div>

      <div
        ref={tealRef}
        className="absolute -left-20 top-6 h-64 w-64 rounded-full opacity-[0.55] blur-3xl will-change-transform sm:h-72 sm:w-72"
        style={{ background: "var(--marketing-glow-teal)" }}
      />
      <div
        ref={warmRef}
        className="absolute -right-16 top-28 h-56 w-56 rounded-full opacity-50 blur-3xl will-change-transform sm:h-64 sm:w-64"
        style={{ background: "var(--marketing-glow-warm)" }}
      />

      <div className="absolute inset-x-0 bottom-0 h-16 bg-gradient-to-t from-background to-transparent" />
    </div>
  );
}
