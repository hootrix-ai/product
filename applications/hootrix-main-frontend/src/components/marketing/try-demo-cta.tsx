"use client";

import { Play } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useCallback, useMemo } from "react";

import type { AppLocale } from "@/i18n/routing";
import { getAccessToken } from "@/lib/auth-session";
import { persistAuthReturnTo } from "@/lib/safe-return-to";
import { siteBtnBrandOutline } from "@/lib/site-button-styles";
import { getTraceAppUrlForLocale } from "@/lib/trace-app-url";
import { cn } from "@/lib/utils";

type Props = {
  className?: string;
};

/** 首页「免费使用」：已登录直达 Trace；未登录跳转登录页并携带 return_to。 */
export function TryDemoCta({ className }: Props) {
  const t = useTranslations("home");
  const locale = useLocale() as AppLocale;
  const traceAppUrl = useMemo(() => getTraceAppUrlForLocale(locale), [locale]);

  const onClick = useCallback(() => {
    if (getAccessToken()) {
      window.location.assign(traceAppUrl);
      return;
    }
    persistAuthReturnTo(traceAppUrl);
    window.location.assign(`/login?return_to=${encodeURIComponent(traceAppUrl)}`);
  }, [traceAppUrl]);

  return (
    <button type="button" onClick={onClick} className={cn("gap-2", className ?? siteBtnBrandOutline())}>
      <Play className="size-4 shrink-0 text-muted-foreground" strokeWidth={2} aria-hidden />
      {t("ctaTryDemo")}
    </button>
  );
}
