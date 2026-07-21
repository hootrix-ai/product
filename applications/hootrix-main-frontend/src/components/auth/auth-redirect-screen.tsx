"use client";

import { useTranslations } from "next-intl";

import { HootrixLogoMark } from "@/components/brand/hootrix-logo-mark";
import { isSatelliteAppRedirect } from "@/lib/safe-return-to";
import { cn } from "@/lib/utils";

function RedirectDots({ className }: { className?: string }) {
  const delays = ["0ms", "160ms", "320ms"];
  return (
    <div className={cn("flex items-center justify-center gap-1.5", className)} aria-hidden>
      {delays.map((delay) => (
        <span
          key={delay}
          className="size-1.5 animate-bounce rounded-full bg-indigo-500/90 dark:bg-indigo-400"
          style={{ animationDelay: delay, animationDuration: "1.1s" }}
        />
      ))}
    </div>
  );
}

export function AuthRedirectScreen({ destination }: { destination?: string | null }) {
  const t = useTranslations("auth");
  const toSatellite = destination ? isSatelliteAppRedirect(destination) : false;
  const hint = toSatellite ? t("redirectingHintSatellite") : t("redirectingHintMain");

  return (
    <div
      className="relative flex min-h-dvh flex-col items-center justify-center overflow-hidden px-6 py-16"
      role="status"
      aria-live="polite"
      aria-busy="true"
    >
      <div
        className="pointer-events-none absolute inset-0 bg-gradient-to-b from-indigo-50/80 via-background to-violet-50/50 dark:from-indigo-950/30 dark:via-background dark:to-violet-950/20"
        aria-hidden
      />
      <div
        className="pointer-events-none absolute left-1/2 top-[18%] h-64 w-64 -translate-x-1/2 rounded-full bg-indigo-400/15 blur-3xl dark:bg-indigo-500/10"
        aria-hidden
      />
      <div
        className="pointer-events-none absolute bottom-[12%] right-[8%] h-48 w-48 rounded-full bg-violet-400/12 blur-3xl dark:bg-violet-500/8"
        aria-hidden
      />

      <div className="relative w-full max-w-sm text-center">
        <div className="mx-auto flex size-[5.5rem] items-center justify-center">
          <div className="relative flex size-full items-center justify-center">
            <div
              className="absolute inset-0 animate-spin rounded-full bg-[conic-gradient(from_90deg,transparent_0deg,rgba(99,102,241,0.55)_120deg,transparent_240deg)] dark:bg-[conic-gradient(from_90deg,transparent_0deg,rgba(129,140,248,0.5)_120deg,transparent_240deg)]"
              style={{ animationDuration: "1.35s" }}
              aria-hidden
            />
            <div
              className="absolute inset-[3px] rounded-full bg-white shadow-[inset_0_1px_0_rgba(255,255,255,0.9)] dark:bg-card dark:shadow-none"
              aria-hidden
            />
            <HootrixLogoMark className="relative z-10 size-14 drop-shadow-sm" />
          </div>
        </div>

        <p className="mt-8 text-lg font-semibold tracking-tight text-foreground">{t("redirecting")}</p>
        <p className="mt-2 text-sm leading-relaxed text-muted-foreground">{hint}</p>
        <RedirectDots className="mt-6" />
      </div>
    </div>
  );
}
