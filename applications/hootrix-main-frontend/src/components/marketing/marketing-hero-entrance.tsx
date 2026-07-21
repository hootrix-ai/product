"use client";

import gsap from "gsap";
import { useLayoutEffect, useRef } from "react";

import { cn } from "@/lib/utils";

type Props = {
  children: React.ReactNode;
  className?: string;
};

/** 首屏区块：子元素依次上浮显现（不依赖滚动） */
export function MarketingHeroEntrance({ children, className }: Props) {
  const ref = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    const root = ref.current;
    if (!root) return;

    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const kids = gsap.utils.toArray<HTMLElement>(root.children);
    if (!kids.length) return;

    if (reduced) {
      gsap.set(kids, { clearProps: "opacity,transform" });
      return;
    }

    gsap.set(kids, { opacity: 0, y: 22 });
    const tl = gsap.timeline({ defaults: { ease: "power2.out" } });
    tl.to(kids, { opacity: 1, y: 0, duration: 0.58, stagger: 0.09 }, 0.06);

    return () => {
      tl.kill();
    };
  }, []);

  return (
    <div ref={ref} className={cn(className)}>
      {children}
    </div>
  );
}
