"use client";

import { Check, ChevronUp } from "lucide-react";
import { useLocale } from "next-intl";
import { useTransition } from "react";
import { useCallback, useEffect, useRef, useState } from "react";

import type { AppLocale } from "@/i18n/routing";
import { routing } from "@/i18n/routing";
import { usePathname, useRouter } from "@/i18n/navigation";
import { persistLocaleCookie } from "@/lib/locale-cookie";
import { cn } from "@/lib/utils";

const localeNames: Record<AppLocale, { name: string; flag: string; shortName: string }> = {
  en: { name: "English", flag: "🇺🇸", shortName: "EN" },
  "zh-CN": { name: "简体中文", flag: "🇨🇳", shortName: "简体" },
};

export function LocaleSwitcher({
  className,
  variant = "default",
}: {
  className?: string;
  /** 登录后顶栏：国旗 + 短文案，无下拉箭头 */
  variant?: "default" | "headerCompact";
}) {
  const locale = useLocale() as AppLocale;
  const pathname = usePathname();
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [open, setOpen] = useState(false);
  const dropdownRef = useRef<HTMLDivElement>(null);

  function switchTo(next: AppLocale) {
    if (next === locale) return;
    persistLocaleCookie(next);
    startTransition(() => {
      router.replace(pathname, { locale: next });
    });
    setOpen(false);
  }

  const handleClickOutside = useCallback((event: MouseEvent) => {
    if (dropdownRef.current && !dropdownRef.current.contains(event.target as Node)) {
      setOpen(false);
    }
  }, []);

  useEffect(() => {
    if (open) {
      document.addEventListener("mousedown", handleClickOutside);
      return () => document.removeEventListener("mousedown", handleClickOutside);
    }
  }, [open, handleClickOutside]);

  const currentLocale = localeNames[locale];
  const compact = variant === "headerCompact";

  return (
    <div ref={dropdownRef} className={cn("relative", className)}>
      <button
        type="button"
        onClick={() => setOpen(!open)}
        className={cn(
          "flex items-center text-sm text-muted-foreground transition hover:text-foreground",
          compact
            ? "gap-1.5 rounded-md px-0 py-1.5"
            : "gap-2 rounded-md px-3 py-2 font-medium",
        )}
        disabled={pending}
      >
        <span className={cn("leading-none", compact ? "text-[15px]" : "text-base")}>{currentLocale.flag}</span>
        <span className={cn(compact ? "inline" : "hidden sm:inline")}>
          {compact ? currentLocale.shortName : currentLocale.name}
        </span>
        {compact ? null : (
          <ChevronUp className={cn("size-3.5 opacity-60 transition-transform duration-200", open && "rotate-180")} />
        )}
      </button>

      <div
        className={cn(
          "absolute right-0 top-full z-50 w-40 rounded-xl border border-border bg-background p-2 shadow-[0_16px_48px_-12px_rgba(0,0,0,0.18)] transition-[opacity,visibility,transform] duration-200",
          open
            ? "pointer-events-auto visible translate-y-0 opacity-100"
            : "pointer-events-none invisible -translate-y-1 opacity-0",
        )}
      >
        {routing.locales.map((l) => {
          const localeInfo = localeNames[l];
          return (
            <button
              key={l}
              type="button"
              disabled={pending}
              onClick={() => switchTo(l)}
              className="flex w-full items-center justify-between rounded-lg px-3 py-2 text-sm transition-colors duration-150 hover:bg-muted focus-visible:bg-muted focus-visible:outline-none"
            >
              <div className="flex items-center gap-2">
                <span className="text-base">{localeInfo.flag}</span>
                <span className="font-medium text-foreground">{localeInfo.name}</span>
              </div>
              {l === locale && <Check className="size-4 text-foreground" />}
            </button>
          );
        })}
      </div>
    </div>
  );
}
