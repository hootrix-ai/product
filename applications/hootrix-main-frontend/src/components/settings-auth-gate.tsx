"use client";

import { useTranslations } from "next-intl";
import { usePathname, useRouter } from "@/i18n/navigation";
import { useEffect, useState } from "react";

import { getAccessToken, subscribeMainSiteAuthChanges } from "@/lib/auth-session";

/**
 * 设置区需登录：无 access token 时跳转登录并带上 return_to（与登录成功回跳配对）。
 * 监听跨标签 localStorage 变更，便于在另一标签登录后本页自动放行。
 */
export function SettingsAuthGate({ children }: { children: React.ReactNode }) {
  const t = useTranslations("settings");
  const router = useRouter();
  const pathname = usePathname();
  const [allowed, setAllowed] = useState(false);

  useEffect(() => {
    const returnTo = pathname && pathname.startsWith("/settings") ? pathname : "/settings/profile";
    const loginUrl = `/login?return_to=${encodeURIComponent(returnTo)}`;

    const unsub = subscribeMainSiteAuthChanges(() => {
      if (getAccessToken()) {
        setAllowed(true);
      } else {
        setAllowed(false);
        router.replace(loginUrl);
      }
    });

    if (getAccessToken()) {
      setAllowed(true);
      return unsub;
    }

    setAllowed(false);
    router.replace(loginUrl);
    return unsub;
  }, [pathname, router]);

  if (!allowed) {
    return <p className="text-sm text-muted-foreground">{t("loading")}</p>;
  }

  return <>{children}</>;
}
