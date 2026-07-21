import { HootrixLogoMark } from "@/components/brand/hootrix-logo-mark";
import { cn } from "@/lib/utils";

const badgeBase =
  "flex shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-indigo-50 to-violet-50 ring-1 ring-indigo-100/80 shadow-sm transition-all duration-200 ease-out";

const badgeHover =
  "group-hover:from-indigo-100/95 group-hover:to-violet-100/90 group-hover:ring-indigo-200/90 group-hover:shadow-[0_4px_16px_-4px_rgba(79,70,229,0.38)] dark:group-hover:from-indigo-950/75 dark:group-hover:to-violet-950/55 dark:group-hover:ring-indigo-400/30 dark:group-hover:shadow-[0_4px_16px_-4px_rgba(99,102,241,0.32)]";

const sizeMap = {
  sm: { badge: "size-8", logo: "size-5" },
  md: { badge: "size-9 sm:size-10", logo: "size-5 sm:size-6" },
  lg: { badge: "size-12 sm:size-14", logo: "size-7 sm:size-8" },
} as const;

type LogoBadgeSize = keyof typeof sizeMap;

/** 淡靛紫渐变圆形容器包裹 Hootrix Logo；父级需带 `group` 以启用悬停样式。 */
export function HootrixLogoBadge({
  size = "md",
  className,
}: {
  size?: LogoBadgeSize;
  className?: string;
}) {
  const s = sizeMap[size];
  return (
    <span className={cn(badgeBase, badgeHover, s.badge, className)} aria-hidden>
      <HootrixLogoMark className={s.logo} />
    </span>
  );
}
