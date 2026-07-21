"use client";

import { useTranslations } from "next-intl";

import { siteBtnCompact } from "@/lib/site-button-styles";
import { useEffect, useState } from "react";

const STORAGE_KEY = "hootrix_cookie_consent_v1";

export function CookieConsent() {
  const t = useTranslations("cookie");
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    try {
      if (localStorage.getItem(STORAGE_KEY) === "1") return;
    } catch {
      return;
    }
    const id = window.setTimeout(() => setVisible(true), 600);
    return () => window.clearTimeout(id);
  }, []);

  function accept() {
    try {
      localStorage.setItem(STORAGE_KEY, "1");
    } catch {
      /* ignore */
    }
    setVisible(false);
  }

  if (!visible) return null;

  return (
    <div
      className="fixed bottom-4 left-4 right-4 z-[150] mx-auto max-w-sm animate-cookie-in rounded-2xl border border-black/[0.08] bg-white p-4 shadow-[0_12px_48px_-12px_rgba(0,0,0,0.2)] sm:bottom-6 sm:left-auto sm:right-6 sm:p-5"
      role="dialog"
      aria-label={t("ariaLabel")}
    >
      <p className="text-sm leading-relaxed text-muted-foreground">{t("message")}</p>
      <div className="mt-4 flex justify-end">
        <button
          type="button"
          onClick={accept}
          className={siteBtnCompact()}
        >
          {t("accept")}
        </button>
      </div>
    </div>
  );
}
