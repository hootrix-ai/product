"use client";

import { useTranslations } from "next-intl";
import { useRouter } from "@/i18n/navigation";
import { useLayoutEffect, useState } from "react";

import { redirectIfAlreadyAuthenticated, resetPostLoginNavigationGuard } from "@/lib/auth-redirect";
import {
  getAccessToken,
  subscribeMainSiteAuthChanges,
  syncCrossSubdomainSession,
} from "@/lib/auth-session";
import { hasOAuthCompleteInUrl } from "@/lib/oauth-login-params";

/**
 * 登录/注册等访客页：已登录且非 OAuth complete 中时，由 auth-redirect 单次跳转离开。
 * OAuth complete 由 AuthLoginForm 调用 finishLoginAfterAuth，避免与 Gate 竞态双跳。
 */
export function GuestAuthGate({ children }: { children: React.ReactNode }) {
  const t = useTranslations("settings");
  const router = useRouter();
  const [allowed, setAllowed] = useState(false);

  useLayoutEffect(() => {
    function sync() {
      syncCrossSubdomainSession();
      if (getAccessToken()) {
        if (hasOAuthCompleteInUrl()) {
          setAllowed(true);
          return;
        }
        setAllowed(!redirectIfAlreadyAuthenticated(router));
        return;
      }
      resetPostLoginNavigationGuard();
      setAllowed(true);
    }

    sync();
    return subscribeMainSiteAuthChanges(sync);
  }, [router]);

  if (!allowed) {
    return <p className="text-sm text-muted-foreground">{t("loading")}</p>;
  }

  return <>{children}</>;
}
