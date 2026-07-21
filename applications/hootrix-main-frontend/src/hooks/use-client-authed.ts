"use client";

import { usePathname } from "@/i18n/navigation";
import {
  getAccessToken,
  subscribeMainSiteAuthChanges,
  syncCrossSubdomainSession,
  usesCrossSubdomainAuthSync,
} from "@/lib/auth-session";
import { useLayoutEffect, useState } from "react";

/**
 * null：尚未读浏览器存储（SSR 首帧或与服务器 HTML 对齐的客户端首帧）。
 * 调用方应把 null 当作「加载中」，勿当作未登录。
 */
export function useClientAuthed() {
  const pathname = usePathname();
  const [authed, setAuthed] = useState<boolean | null>(null);

  useLayoutEffect(() => {
    function sync() {
      syncCrossSubdomainSession();
      setAuthed(!!getAccessToken());
    }
    sync();
    const onVisible = () => {
      if (document.visibilityState === "visible") sync();
    };
    const onFocus = () => sync();
    document.addEventListener("visibilitychange", onVisible);
    window.addEventListener("focus", onFocus);
    const pollMs = usesCrossSubdomainAuthSync() ? 3000 : 0;
    const pollId =
      pollMs > 0
        ? window.setInterval(() => {
            if (document.visibilityState === "visible") sync();
          }, pollMs)
        : undefined;
    const unsub = subscribeMainSiteAuthChanges(sync);
    return () => {
      document.removeEventListener("visibilitychange", onVisible);
      window.removeEventListener("focus", onFocus);
      if (pollId != null) window.clearInterval(pollId);
      unsub();
    };
  }, [pathname]);

  return authed;
}
