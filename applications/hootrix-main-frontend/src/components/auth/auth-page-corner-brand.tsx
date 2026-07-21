"use client";

import { ArrowLeft } from "lucide-react";
import { useTranslations } from "next-intl";

import { HootrixLogoBadge } from "@/components/brand/hootrix-logo-badge";
import { Link } from "@/i18n/navigation";
import { cn } from "@/lib/utils";

/**
 * 登录 / 注册页左上角：返回首页 + 品牌（均指向主站 `/`）。
 */
export function AuthPageCornerBrand({ className }: { className?: string }) {
  const t = useTranslations("auth");

  const chromeClass =
    "inline-flex items-center rounded-2xl border border-black/[0.07] bg-white/85 shadow-[0_4px_24px_-8px_rgba(0,0,0,0.12)] backdrop-blur-md transition-shadow duration-200 dark:border-white/[0.1] dark:bg-card/90";

  const segmentHover =
    "transition-[background-color,color,transform] duration-200 ease-out focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-indigo-400/45";

  return (
    <div
      className={cn(
        "pointer-events-none fixed inset-x-0 top-0 z-30 flex justify-start px-4 pt-4 sm:px-6 sm:pt-6",
        className,
      )}
    >
      <div
        className={cn(
          chromeClass,
          "pointer-events-auto overflow-hidden",
          "hover:shadow-[0_8px_28px_-10px_rgba(79,70,229,0.18)] dark:hover:shadow-[0_8px_28px_-10px_rgba(99,102,241,0.22)]",
        )}
      >
        <Link
          href="/"
          className={cn(
            "group/back flex h-11 w-12 shrink-0 items-center justify-center rounded-l-2xl text-muted-foreground",
            segmentHover,
            "hover:bg-indigo-500/[0.08] hover:text-indigo-700 active:scale-[0.97] active:bg-indigo-500/[0.12]",
            "dark:hover:bg-indigo-400/10 dark:hover:text-indigo-200",
          )}
          aria-label={t("backNavAria")}
        >
          <span
            className="flex size-9 items-center justify-center rounded-full transition-[background-color,transform] duration-200 group-hover/back:bg-indigo-500/10 group-hover/back:-translate-x-px group-active/back:translate-x-0 dark:group-hover/back:bg-indigo-400/15"
            aria-hidden
          >
            <ArrowLeft className="size-5" strokeWidth={2} />
          </span>
        </Link>

        <span className="h-7 w-px shrink-0 bg-black/[0.08] dark:bg-white/[0.1]" aria-hidden />

        <Link
          href="/"
          className={cn(
            "group flex items-center gap-2.5 py-2 pl-2.5 pr-4 transition",
            "hover:bg-indigo-50/60 dark:hover:bg-indigo-950/35",
            "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-indigo-400/45",
          )}
          aria-label="Hootrix"
        >
          <HootrixLogoBadge size="sm" />
          <span className="text-sm font-semibold tracking-tight text-foreground sm:text-[0.9375rem]">Hootrix</span>
        </Link>
      </div>
    </div>
  );
}
