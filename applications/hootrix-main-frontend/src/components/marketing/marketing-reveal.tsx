"use client";

import gsap from "gsap";
import { ScrollTrigger } from "gsap/ScrollTrigger";
import { useLayoutEffect, useRef } from "react";

import { cn } from "@/lib/utils";

gsap.registerPlugin(ScrollTrigger);

type Props = {
  children: React.ReactNode;
  className?: string;
  /** 与滚动触发动画叠加的轻微延迟（0–5 → 0–0.3s） */
  delayIndex?: number;
};

export function MarketingReveal({ children, className, delayIndex = 0 }: Props) {
  const ref = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;

    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduced) {
      gsap.set(el, { clearProps: "opacity,transform" });
      return;
    }

    const delay = Math.min(delayIndex, 5) * 0.06;
    gsap.set(el, { opacity: 0, y: 28 });

    const tween = gsap.to(el, {
      opacity: 1,
      y: 0,
      duration: 0.75,
      ease: "power2.out",
      delay,
      scrollTrigger: {
        trigger: el,
        start: "top 88%",
        toggleActions: "play none none none",
      },
    });

    return () => {
      tween.scrollTrigger?.kill();
      tween.kill();
    };
  }, [delayIndex]);

  return (
    <div ref={ref} className={cn(className)}>
      {children}
    </div>
  );
}
