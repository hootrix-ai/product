"use client";

import gsap from "gsap";
import { ScrollTrigger } from "gsap/ScrollTrigger";
import { useLayoutEffect, useRef } from "react";

import { cn } from "@/lib/utils";

gsap.registerPlugin(ScrollTrigger);

type Props = {
  children: React.ReactNode;
  className?: string;
  /** 子树内带该选择器的元素依次显现 */
  itemSelector?: string;
  stagger?: number;
};

/**
 * 滚动进入视口时，对子元素做错开上浮（需在子节点上加 `data-stagger-item` 或自定义 selector）
 */
export function MarketingScrollStagger({
  children,
  className,
  itemSelector = "[data-stagger-item]",
  stagger = 0.1,
}: Props) {
  const ref = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    const root = ref.current;
    if (!root) return;

    const ctx = gsap.context(() => {
      const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
      const items = gsap.utils.toArray<HTMLElement>(root.querySelectorAll(itemSelector));
      if (!items.length) return;

      if (reduced) {
        gsap.set(items, { clearProps: "opacity,transform" });
        return;
      }

      gsap.set(items, { opacity: 0, y: 22 });
      gsap.to(items, {
        opacity: 1,
        y: 0,
        duration: 0.55,
        stagger,
        ease: "power2.out",
        scrollTrigger: {
          trigger: root,
          start: "top 86%",
          toggleActions: "play none none none",
        },
        onComplete: () => {
          gsap.set(items, { clearProps: "transform" });
        },
      });
    }, root);

    return () => ctx.revert();
  }, [itemSelector, stagger]);

  return (
    <div ref={ref} className={cn(className)}>
      {children}
    </div>
  );
}
