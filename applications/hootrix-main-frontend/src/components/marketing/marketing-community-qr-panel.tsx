"use client";

import { useTranslations } from "next-intl";

import { COMMUNITY_QR_ITEMS } from "@/lib/community-qr-assets";
import { cn } from "@/lib/utils";

export function MarketingCommunityQrPanel({
  className,
  compact = false,
}: {
  className?: string;
  compact?: boolean;
}) {
  const t = useTranslations("nav");
  const qrSize = compact ? 80 : 128;

  return (
    <div className={cn("flex gap-6", compact && "gap-4", className)} role="group" aria-label={t("communityQrAria")}>
      {COMMUNITY_QR_ITEMS.map(({ src, labelKey }) => (
        <div key={labelKey} className="flex flex-col items-center gap-2">
          <div
            className={cn(
              "overflow-hidden rounded-lg border border-border/60 bg-white p-1.5",
              compact ? "size-20" : "size-[7.5rem] sm:size-32",
            )}
          >
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src={src.src}
              alt={t(labelKey)}
              className="size-full object-contain"
              width={qrSize}
              height={qrSize}
            />
          </div>
          <span className={cn("font-medium text-foreground", compact ? "text-[11px]" : "text-xs")}>{t(labelKey)}</span>
        </div>
      ))}
    </div>
  );
}
