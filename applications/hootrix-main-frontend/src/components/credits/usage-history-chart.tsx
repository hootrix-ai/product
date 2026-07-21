"use client";

import { useRef, useState } from "react";
import { useTranslations } from "next-intl";

import type { AppLocale } from "@/i18n/routing";
import { cn } from "@/lib/utils";

export type UsageDay = {
  date: string;
  by_meter: Record<string, number>;
  total: number;
};

function formatCredits(n: number, locale: AppLocale) {
  return new Intl.NumberFormat(locale === "zh-CN" ? "zh-CN" : "en-US", {
    maximumFractionDigits: 2,
  }).format(n);
}

type UsageHistoryChartProps = {
  days: UsageDay[];
  locale: AppLocale;
};

export function UsageHistoryChart({ days, locale }: UsageHistoryChartProps) {
  const t = useTranslations("settings");
  const chartRef = useRef<HTMLDivElement>(null);
  const [hovered, setHovered] = useState<{ day: UsageDay; x: number; y: number } | null>(null);

  const maxTotal = Math.max(...days.map((d) => d.total), 0.0001);
  const chartHeight = 128;

  function showTooltip(day: UsageDay, el: HTMLElement) {
    const chart = chartRef.current;
    if (!chart) return;
    const chartRect = chart.getBoundingClientRect();
    const barRect = el.getBoundingClientRect();
    setHovered({
      day,
      x: barRect.left - chartRect.left + barRect.width / 2,
      y: barRect.top - chartRect.top,
    });
  }

  return (
    <div className="rounded-lg border border-border bg-background p-4">
      <div className="mb-4 flex flex-wrap gap-4 text-xs text-muted-foreground">
        <span className="inline-flex items-center gap-1.5">
          <span className="size-2 rounded-sm bg-indigo-500" aria-hidden />
          {t("billingUsageLegendSpan")}
        </span>
        <span className="inline-flex items-center gap-1.5">
          <span className="size-2 rounded-sm bg-emerald-500" aria-hidden />
          {t("billingUsageLegendAttachment")}
        </span>
        <span className="inline-flex items-center gap-1.5">
          <span className="size-2 rounded-sm bg-amber-500" aria-hidden />
          {t("billingUsageLegendSage")}
        </span>
      </div>

      <div ref={chartRef} className="relative">
        <div className="flex items-end gap-1 overflow-x-auto" style={{ height: chartHeight }}>
          {days.map((day) => {
            const span = day.by_meter["storage.spans_per_100"] ?? 0;
            const attach = day.by_meter["storage.attachment_gb"] ?? 0;
            const sage = day.by_meter["ai_agent.tokens"] ?? 0;
            const barHeight = Math.max((day.total / maxTotal) * chartHeight, day.total > 0 ? 2 : 0);

            return (
              <div
                key={day.date}
                className="flex min-w-[10px] flex-1 flex-col items-center justify-end"
                onMouseEnter={(e) => showTooltip(day, e.currentTarget)}
                onMouseLeave={() => setHovered(null)}
              >
                <div
                  className="flex w-full cursor-default flex-col justify-end rounded-t-sm"
                  style={{ height: barHeight }}
                >
                  {sage > 0 ? (
                    <div
                      className="w-full rounded-t-sm bg-amber-500"
                      style={{ height: `${(sage / day.total) * 100}%` }}
                    />
                  ) : null}
                  {attach > 0 ? (
                    <div className="w-full bg-emerald-500" style={{ height: `${(attach / day.total) * 100}%` }} />
                  ) : null}
                  {span > 0 ? (
                    <div className="w-full bg-indigo-500" style={{ height: `${(span / day.total) * 100}%` }} />
                  ) : null}
                </div>
              </div>
            );
          })}
        </div>

        <div className="mt-2 flex gap-1 overflow-x-auto">
          {days.map((day) => (
            <div key={day.date} className="min-w-[10px] flex-1 text-center">
              <span className="text-[10px] text-muted-foreground">{day.date.slice(5)}</span>
            </div>
          ))}
        </div>

        {hovered ? (
          <div
            className={cn(
              "pointer-events-none absolute z-10 min-w-[10rem] -translate-x-1/2 rounded-lg border border-border bg-popover px-3 py-2 text-xs shadow-md",
            )}
            style={{ left: hovered.x, top: hovered.y - 8, transform: "translate(-50%, -100%)" }}
          >
            <p className="font-medium text-foreground">{hovered.day.date}</p>
            <p className="mt-1 tabular-nums text-foreground">
              {t("billingUsageTooltipTotal")}: {formatCredits(hovered.day.total, locale)}
            </p>
            <ul className="mt-2 space-y-1 text-muted-foreground">
              <li className="flex items-center justify-between gap-3">
                <span className="inline-flex items-center gap-1.5">
                  <span className="size-1.5 rounded-sm bg-indigo-500" aria-hidden />
                  {t("billingUsageLegendSpan")}
                </span>
                <span className="tabular-nums">
                  {formatCredits(hovered.day.by_meter["storage.spans_per_100"] ?? 0, locale)}
                </span>
              </li>
              <li className="flex items-center justify-between gap-3">
                <span className="inline-flex items-center gap-1.5">
                  <span className="size-1.5 rounded-sm bg-emerald-500" aria-hidden />
                  {t("billingUsageLegendAttachment")}
                </span>
                <span className="tabular-nums">
                  {formatCredits(hovered.day.by_meter["storage.attachment_gb"] ?? 0, locale)}
                </span>
              </li>
              <li className="flex items-center justify-between gap-3">
                <span className="inline-flex items-center gap-1.5">
                  <span className="size-1.5 rounded-sm bg-amber-500" aria-hidden />
                  {t("billingUsageLegendSage")}
                </span>
                <span className="tabular-nums">
                  {formatCredits(hovered.day.by_meter["ai_agent.tokens"] ?? 0, locale)}
                </span>
              </li>
            </ul>
          </div>
        ) : null}
      </div>
    </div>
  );
}
